package main

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
)

func allowedDial(ctx context.Context, host, port string) (net.Conn, error) {
	raw := os.Getenv("DEVICE_ALLOWED_CIDRS")
	if raw == "" && os.Getenv("THINGSPANEL_BACKEND_URL") == "" {
		raw = "127.0.0.0/8,::1/128"
	}
	var prefixes []netip.Prefix
	for _, x := range strings.Split(raw, ",") {
		p, e := netip.ParsePrefix(strings.TrimSpace(x))
		if e != nil || p.Bits() == 0 {
			return nil, fmt.Errorf("invalid or missing DEVICE_ALLOWED_CIDRS")
		}
		prefixes = append(prefixes, p)
	}
	ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if e != nil || len(ips) == 0 {
		return nil, fmt.Errorf("device DNS resolution failed")
	}
	for _, ip := range ips {
		ip = ip.Unmap()
		ok := false
		for _, p := range prefixes {
			if p.Contains(ip) {
				ok = true
			}
		}
		if !ok || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() {
			return nil, fmt.Errorf("device address not allowed")
		}
	}
	d := net.Dialer{}
	return d.DialContext(ctx, "tcp", net.JoinHostPort(ips[0].Unmap().String(), port))
}
