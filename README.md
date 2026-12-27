# SolarEdge Monitoring API (site power flow)

Apache-2.0 growth connector candidate. Read-only one authorized SolarEdge site per access point; no account enumeration, remote control, tariff or historical data.

- `site_id`: positive SolarEdge site decimal ID.
- `api_key`: site/account API key issued for the site (prefer the least-privileged site token).
- `source_id`: unique persistent site scope, `name`: optional label.
- Fixed HTTPS vendor URL: `GET /site/{siteId}/currentPowerFlow?api_key=...` at monitoringapi.solaredge.com. TLS validation enabled. No redirected requests. Error text intentionally excludes URL/body/key. Vendor access terms apply.
- The documented power-flow magnitudes are positive. `grid_power_w`, `load_power_w`, `pv_power_w`, `storage_power_w` normalize W/kW; `*_status`, `storage_charge_pct`, `storage_critical` follow returned values. `grid_direction` import/export and `storage_direction` charge/discharge derive from unambiguous connections; ambiguous flow direction is omitted. Optional entities/values are not fabricated. `observed_at` is local collection time.
- Poll every 15 minutes (96 scheduled calls/day/site in a single bound source), not real-time control. Official daily limits (300 account token / 300 site per IP) also include discovery, duplicate access points and independent clients; budget them before enabling multiple sites. HTTP 429 is a failure, not a zero reading. No automatic retry.
- Power-flow support depends on site/meter; unsupported empty response rejected.
- SolarEdge API terms include logo attribution when displaying its data; use an appropriate dashboard label/logo as required, verify applicable terms before distribution.

Official source: [Monitoring Server API, Usage Limitations and Current Power Flow](https://knowledge-center.solaredge.com/sites/kc/files/se_monitoring_api.pdf) pp. 8–9, 27–29.

## Test and deployment

`go test ./...` runs local fixture with vendor path/query verification, W conversion, flow direction and unsupported/invalid input checks. `go build .` builds SDK executable. Use Connector Kit SDK runtime environment and signed installation process with `CONNECTOR_SERVICE_IDENTIFIER=solaredge-monitoring`. Dockerfile/manifest/catalog are candidates; image digest placeholder must be replaced. Bind discovered site and configure telemetry mapping from the fields above. No vendor account, real network, image build or platform acceptance tested.
