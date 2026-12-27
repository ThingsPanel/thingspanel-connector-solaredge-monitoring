package main

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func Schema() map[string]any {
	return map[string]any{"type": "object", "required": []string{"site_id", "api_key"}, "properties": map[string]any{
		"site_id": map[string]any{"type": "string", "title": "已授权站点 ID"},
		"api_key": map[string]any{"type": "string", "format": "password", "title": "SolarEdge API Key"},
		"name":    map[string]any{"type": "string", "title": "站点名称"},
	}}
}

const officialBase = "https://monitoringapi.solaredge.com"

type element struct {
	Status       string
	CurrentPower *float64
	ChargeLevel  *float64
	Critical     *bool
}
type flowResponse struct {
	Flow *struct {
		Unit                    string
		GRID, LOAD, PV, STORAGE *element
		Connections             []struct{ From, To string }
	} `json:"siteCurrentPowerFlow"`
}

func config(cfg map[string]any) (string, string, error) {
	id := value(cfg, "site_id")
	if _, e := strconv.ParseUint(id, 10, 63); e != nil || id == "0" || strings.TrimLeft(id, "0") == "" {
		return "", "", fmt.Errorf("positive decimal site_id required")
	}
	key := value(cfg, "api_key")
	if key == "" {
		return "", "", fmt.Errorf("api_key required")
	}
	return id, key, nil
}

var apiBase = officialBase // compile-time defaults to vendor; tests use local fixture only
func readSite(ctx context.Context, cfg map[string]any) (string, map[string]any, error) {
	id, key, e := config(cfg)
	if e != nil {
		return "", nil, e
	}
	u, e := url.Parse(apiBase)
	if e != nil {
		return "", nil, fmt.Errorf("invalid API endpoint")
	}
	u = withPath(u, "/site/"+id+"/currentPowerFlow")
	q := url.Values{}
	q.Set("api_key", key)
	u.RawQuery = q.Encode()
	var res flowResponse
	if e = getJSON(ctx, u, "", &res); e != nil {
		return "", nil, e
	}
	f := res.Flow
	if f == nil {
		return "", nil, fmt.Errorf("site does not expose currentPowerFlow")
	}
	factor := 1.0
	switch f.Unit {
	case "W":
	case "kW":
		factor = 1000
	default:
		return "", nil, fmt.Errorf("unknown currentPowerFlow unit")
	}
	m := map[string]any{}
	for k, v := range map[string]*element{"grid": f.GRID, "load": f.LOAD, "pv": f.PV, "storage": f.STORAGE} {
		if v == nil {
			continue
		}
		if v.CurrentPower != nil {
			if *v.CurrentPower < 0 {
				return "", nil, fmt.Errorf("negative power magnitude")
			}
			m[k+"_power_w"] = *v.CurrentPower * factor
		}
		if v.Status != "" {
			m[k+"_status"] = v.Status
		}
	}
	if f.STORAGE != nil {
		if c := f.STORAGE.ChargeLevel; c != nil && *c >= 0 && *c <= 100 {
			m["storage_charge_pct"] = *c
		}
		if f.STORAGE.Critical != nil {
			m["storage_critical"] = *f.STORAGE.Critical
		}
	}
	for _, k := range []string{"grid", "storage"} {
		in, out := false, false
		for _, c := range f.Connections {
			if strings.EqualFold(c.To, k) {
				in = true
			}
			if strings.EqualFold(c.From, k) {
				out = true
			}
		}
		if in != out {
			if k == "grid" {
				if out {
					m["grid_direction"] = "import"
				} else {
					m["grid_direction"] = "export"
				}
			} else {
				if in {
					m["storage_direction"] = "charge"
				} else {
					m["storage_direction"] = "discharge"
				}
			}
		}
	}
	if len(m) == 0 {
		return "", nil, fmt.Errorf("no measurements")
	}
	m["observed_at"] = time.Now().UTC().Format(time.RFC3339)
	return id, m, nil
}
func Discover(ctx context.Context, cfg map[string]any) ([]Device, error) {
	id, _, e := readSite(ctx, cfg)
	if e != nil {
		return nil, e
	}
	n := value(cfg, "name")
	if n == "" {
		n = "SolarEdge site " + id
	}
	return []Device{{ID: id, Name: n, Description: "SolarEdge site power flow (read-only)"}}, nil
}
func Collect(ctx context.Context, cfg map[string]any) (map[string]map[string]any, error) {
	id, m, e := readSite(ctx, cfg)
	if e != nil {
		return nil, e
	}
	return map[string]map[string]any{id: m}, nil
}
