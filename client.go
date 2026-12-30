package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Only exact unit-level errors before BEGIN LIST VAR preserve stream framing.
var errUPSUnavailable = errors.New("NUT UPS data unavailable")

var safeID = regexp.MustCompile("^[A-Za-z0-9_.-]{1,80}$")

type serviceClient struct{ host, port string }

func pluginForm() map[string]any {
	return map[string]any{"type": "object", "title": "NUT UPS/PDU", "required": []string{"source_id", "host"}, "properties": map[string]any{"source_id": map[string]any{"type": "string", "title": "Stable site source ID"}, "host": map[string]any{"type": "string", "title": "NUT server hostname"}, "port": map[string]any{"type": "string", "title": "TCP port", "default": "3493"}}}
}
func newServiceClient(cfg map[string]any) (*serviceClient, error) {
	host, port := value(cfg, "host"), value(cfg, "port")
	if port == "" {
		port = "3493"
	}
	n, e := strconv.Atoi(port)
	if host == "" || strings.ContainsAny(host, "/\r\n\t @") || e != nil || n < 1 || n > 65535 || !safeID.MatchString(value(cfg, "source_id")) {
		return nil, fmt.Errorf("invalid host, port or source_id")
	}
	return &serviceClient{host, port}, nil
}
func splitNUT(s string) ([]string, error) {
	var out []string
	for i := 0; i < len(s); {
		for i < len(s) && s[i] == ' ' {
			i++
		}
		if i == len(s) {
			break
		}
		var b strings.Builder
		if s[i] == '"' {
			i++
			closed := false
			for i < len(s) {
				c := s[i]
				i++
				if c == '"' {
					closed = true
					break
				}
				if c == '\\' {
					if i >= len(s) {
						break
					}
					c = s[i]
					i++
				}
				b.WriteByte(c)
			}
			if !closed || i < len(s) && s[i] != ' ' {
				return nil, fmt.Errorf("invalid quote")
			}
		} else {
			for i < len(s) && s[i] != ' ' {
				if s[i] == '"' || s[i] == '\\' {
					return nil, fmt.Errorf("invalid unquoted token")
				}
				b.WriteByte(s[i])
				i++
			}
		}
		out = append(out, b.String())
	}
	return out, nil
}
func readList(c net.Conn, r *bufio.Scanner, kind, id string) ([][]string, error) {
	cmd := "LIST " + kind
	if id != "" {
		cmd += " " + id
	}
	if _, e := io.WriteString(c, cmd+"\n"); e != nil {
		return nil, e
	}
	expected := "BEGIN " + cmd
	end := "END " + cmd
	if !r.Scan() {
		return nil, fmt.Errorf("missing NUT list response")
	}
	first := strings.TrimSpace(r.Text())
	if kind == "VAR" && id != "" && (first == "ERR DATA-STALE" || first == "ERR DRIVER-NOT-CONNECTED") {
		return nil, errUPSUnavailable
	}
	if first != expected {
		return nil, fmt.Errorf("unexpected NUT list response")
	}
	var rows [][]string
	for r.Scan() {
		line := strings.TrimSpace(r.Text())
		if line == end {
			return rows, nil
		}
		if len(rows) >= 512 {
			return nil, fmt.Errorf("NUT list limit")
		}
		t, e := splitNUT(line)
		if e != nil {
			return nil, e
		}
		rows = append(rows, t)
	}
	return nil, fmt.Errorf("incomplete NUT list")
}
func (c *serviceClient) devices(ctx context.Context) ([]remoteDevice, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	conn, e := allowedDial(ctx, c.host, c.port)
	if e != nil {
		return nil, e
	}
	defer conn.Close()
	d, _ := ctx.Deadline()
	conn.SetDeadline(d)
	r := bufio.NewScanner(conn)
	r.Buffer(make([]byte, 4096), 8192)
	rows, e := readList(conn, r, "UPS", "")
	if e != nil {
		return nil, e
	}
	if len(rows) > 32 {
		return nil, fmt.Errorf("UPS inventory limit")
	}
	var out []remoteDevice
	seen := map[string]bool{}
	for _, row := range rows {
		if len(row) != 3 || row[0] != "UPS" || !safeID.MatchString(row[1]) || seen[row[1]] {
			return nil, fmt.Errorf("invalid UPS inventory")
		}
		seen[row[1]] = true
		dev := remoteDevice{ID: row[1], Name: row[1], Metrics: map[string]any{}, UpdatedAt: time.Now()}
		vars, e := readList(conn, r, "VAR", row[1])
		if errors.Is(e, errUPSUnavailable) {
			continue
		}
		if e != nil {
			return nil, e
		}
		waiting := false
		seenVar := map[string]bool{}
		keys := map[string]string{"battery.charge": "battery_charge_pct", "battery.runtime": "battery_runtime_s", "battery.voltage": "battery_voltage_v", "input.voltage": "input_voltage_v", "output.voltage": "output_voltage_v", "ups.load": "load_pct", "ups.realpower": "real_power_w", "ups.power": "apparent_power_va", "ups.temperature": "temperature_c", "input.frequency": "frequency_hz", "output.current": "output_current_a"}
		for _, v := range vars {
			if len(v) != 4 || v[0] != "VAR" || v[1] != row[1] || seenVar[v[2]] {
				return nil, fmt.Errorf("invalid VAR record")
			}
			seenVar[v[2]] = true
			if v[2] == "ups.status" && v[3] != "" {
				for _, flag := range strings.Fields(v[3]) {
					if flag == "WAIT" {
						waiting = true
					}
				}
				dev.Metrics["ups_status"] = v[3]
			}
			if k := keys[v[2]]; k != "" {
				n, e := strconv.ParseFloat(v[3], 64)
				if e == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
					dev.Metrics[k] = n
				}
			}
		}
		if !waiting && len(dev.Metrics) > 0 {
			out = append(out, dev)
		}
	}
	return out, nil
}
