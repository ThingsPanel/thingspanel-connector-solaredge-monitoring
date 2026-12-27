package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSiteFixture(t *testing.T) {
	body := `{"siteCurrentPowerFlow":{"unit":"kW","connections":[{"from":"GRID","to":"Load"},{"from":"PV","to":"Storage"}],"GRID":{"currentPower":1.5,"status":"Active"},"LOAD":{"currentPower":2.5,"status":"Active"},"PV":{"currentPower":2,"status":"Active"},"STORAGE":{"currentPower":1,"status":"Active","chargeLevel":75}}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/site/12/currentPowerFlow" || r.URL.Query().Get("api_key") != "fixture-secret" {
			t.Error("wrong route/auth")
			w.WriteHeader(400)
			return
		}
		fmt.Fprint(w, body)
	}))
	defer srv.Close()
	prev := apiBase
	apiBase = srv.URL
	defer func() { apiBase = prev }()
	cfg := map[string]any{"site_id": "12", "api_key": "fixture-secret", "source_id": "site"}
	assertDiscoveryEntry(t, cfg, "12")
	d, e := Discover(context.Background(), cfg)
	if e != nil || len(d) != 1 || d[0].ID != "12" {
		t.Fatalf("discover %v %v", d, e)
	}
	m, e := Collect(context.Background(), cfg)
	if e != nil || m["12"]["grid_power_w"] != float64(1500) || m["12"]["grid_direction"] != "import" || m["12"]["storage_direction"] != "charge" || m["12"]["storage_charge_pct"] != float64(75) {
		t.Fatalf("%v %v", m, e)
	}
	body = `{}`
	if _, e := Collect(context.Background(), cfg); e == nil {
		t.Fatal("unsupported site accepted")
	}
	if _, _, e := config(map[string]any{"site_id": "../../devices", "api_key": "x"}); e == nil {
		t.Fatal("accepted unsafe site ID")
	}
}
