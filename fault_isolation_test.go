package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
)

func samplePeer(t *testing.T, inventory string, responses map[string]string) ([]remoteDevice, error) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, e := l.Accept()
		if e != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewScanner(conn)
		for r.Scan() {
			cmd := r.Text()
			if cmd == "LIST UPS" {
				fmt.Fprint(conn, inventory)
				continue
			}
			if s, ok := responses[cmd]; ok {
				fmt.Fprint(conn, s)
				continue
			}
			return
		}
	}()
	host, port, _ := net.SplitHostPort(l.Addr().String())
	c, err := newServiceClient(map[string]any{"host": host, "port": port, "source_id": "site"})
	if err != nil {
		t.Fatal(err)
	}
	ds, err := c.devices(context.Background())
	<-done
	return ds, err
}
func listUPS(order ...string) string {
	s := "BEGIN LIST UPS\n"
	for _, id := range order {
		s += fmt.Sprintf("UPS %s \"Unit\"\n", id)
	}
	return s + "END LIST UPS\n"
}
func listVars(id, status string) string {
	return fmt.Sprintf("BEGIN LIST VAR %s\nVAR %s ups.status \"%s\"\nVAR %s battery.charge \"0\"\nEND LIST VAR %s\n", id, id, status, id, id)
}

func TestUnitFailureIsolationAndRecovery(t *testing.T) {
	for _, bad := range []string{"ERR DATA-STALE\n", "ERR DRIVER-NOT-CONNECTED\n", listVars("a", "WAIT"), "BEGIN LIST VAR a\nVAR a ups.status \"WAIT\"\nEND LIST VAR a\n"} {
		for _, order := range [][]string{{"a", "b"}, {"b", "a"}} {
			t.Run(strings.TrimSpace(strings.Split(bad, "\n")[0])+"/"+strings.Join(order, ""), func(t *testing.T) {
				ds, err := samplePeer(t, listUPS(order...), map[string]string{"LIST VAR a": bad, "LIST VAR b": listVars("b", "OL CHRG")})
				if err != nil || len(ds) != 1 || ds[0].ID != "b" || ds[0].Metrics["battery_charge_pct"] != 0.0 || ds[0].Metrics["ups_status"] != "OL CHRG" {
					t.Fatalf("healthy peer lost or stale peer published: %#v %v", ds, err)
				}
				ds, err = samplePeer(t, listUPS(order...), map[string]string{"LIST VAR a": listVars("a", "OB LB"), "LIST VAR b": listVars("b", "OL CHRG")})
				if err != nil || len(ds) != 2 {
					t.Fatalf("recovery: %#v %v", ds, err)
				}
				for _, d := range ds {
					if d.ID == "a" && (d.Metrics["ups_status"] != "OB LB" || deviceNumber("site|"+d.ID) != deviceNumber("site|a")) {
						t.Fatalf("wrong recovered identity or status: %#v", d)
					}
				}
			})
		}
	}
}

func TestMalformedStreamStillFailsClosed(t *testing.T) {
	cases := []string{
		"ERR ACCESS-DENIED\n",
		"BEGIN LIST VAR a\nERR DATA-STALE\nEND LIST VAR a\n",
		"BEGIN LIST VAR a\nVAR b ups.status \"OL\"\nEND LIST VAR a\n",
		"BEGIN LIST VAR a\nVAR a ups.status \"OL\"\nVAR a ups.status \"OB\"\nEND LIST VAR a\n",
		"BEGIN LIST VAR other\nEND LIST VAR other\n",
	}
	for _, response := range cases {
		ds, err := samplePeer(t, listUPS("b", "a"), map[string]string{"LIST VAR a": response, "LIST VAR b": listVars("b", "OL")})
		if err == nil || len(ds) != 0 {
			t.Fatalf("malformed stream published: %#v %v", ds, err)
		}
	}
	ds, err := samplePeer(t, listUPS("b", "b"), map[string]string{"LIST VAR b": listVars("b", "OL")})
	if err == nil || len(ds) != 0 {
		t.Fatalf("duplicate inventory accepted: %#v %v", ds, err)
	}
}
