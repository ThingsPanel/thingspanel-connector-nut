package main

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestRealUPSD(t *testing.T) {
	port := os.Getenv("NUT_REVIEW_PORT")
	if port == "" {
		t.Skip("isolated real upsd not configured")
	}
	wantA := os.Getenv("NUT_REVIEW_A") == "ready"
	c, err := newServiceClient(map[string]any{"host": "127.0.0.1", "port": port, "source_id": "lab"})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(25 * time.Second)
	for {
		ds, e := c.devices(context.Background())
		if e == nil {
			got := map[string]remoteDevice{}
			for _, d := range ds {
				got[d.ID] = d
			}
			a, hasA := got["a"]
			b, hasB := got["b"]
			if hasA == wantA && hasB && len(ds) == 1+btoi(wantA) && b.Metrics["battery_charge_pct"] == 0.0 && b.Metrics["ups_status"] == "OL CHRG" {
				if !wantA || (a.Metrics["ups_status"] == "OB LB" && deviceNumber("lab|"+a.ID) == deviceNumber("lab|a")) {
					t.Logf("real upsd phase %s: devices=%v", os.Getenv("NUT_REVIEW_A"), got)
					return
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("real upsd state didn't converge: wantA=%v got=%#v err=%v", wantA, ds, e)
		}
		time.Sleep(250 * time.Millisecond)
	}
}
func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
