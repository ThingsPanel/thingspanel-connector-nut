package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
)

func TestNUT(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	go func() {
		c, e := l.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		s := bufio.NewScanner(c)
		for s.Scan() {
			switch s.Text() {
			case "LIST UPS":
				fmt.Fprint(c, "BEGIN LIST UPS\nUPS ups \"Test UPS\"\nEND LIST UPS\n")
			case "LIST VAR ups":
				fmt.Fprint(c, "BEGIN LIST VAR ups\nVAR ups battery.charge \"0\"\nVAR ups ups.status \"OL CHRG\"\nVAR ups input.voltage \"230.5\"\nEND LIST VAR ups\n")
			default:
				return
			}
		}
	}()
	host, p, _ := net.SplitHostPort(l.Addr().String())
	c, e := newServiceClient(map[string]any{"host": host, "port": p, "source_id": "test"})
	if e != nil {
		t.Fatal(e)
	}
	d, e := c.devices(context.Background())
	if e != nil || len(d) != 1 {
		t.Fatalf("%v %v", d, e)
	}
	if d[0].Metrics["battery_charge_pct"] != 0.0 || d[0].Metrics["ups_status"] != "OL CHRG" || d[0].Metrics["input_voltage_v"] != 230.5 {
		t.Fatal(d)
	}
}
func TestGuard(t *testing.T) {
	t.Setenv("DEVICE_ALLOWED_CIDRS", "0.0.0.0/0")
	if _, e := allowedDial(context.Background(), "127.0.0.1", "1"); e == nil || !strings.Contains(e.Error(), "CIDRS") {
		t.Fatal(e)
	}
}
func TestInvalidQuote(t *testing.T) {
	if _, e := splitNUT("VAR ups val \"not closed"); e == nil {
		t.Fatal("accepted invalid")
	}
}
