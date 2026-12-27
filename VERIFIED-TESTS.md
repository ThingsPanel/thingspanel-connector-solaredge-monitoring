# Verification (2026-12-27)

Go 1.25.5, Linux amd64. Actual local test commands: `go test -p 1 -count=1 -v ./...` (PASS 3/3), `go build -p 1 -buildvcs=false .` (exit 0; binary emitted outside repository).

* TestSiteFixture: local HTTP fixture using test-only API URL override verifies vendor site route/API key, SDK device list, kW to W conversion, grid/storage direction and charge state; rejects unsupported data and invalid site ID.
* TestBindingLifecycle: mock ThingsPanel service access reconciliation, credential update and unbind.
* TestSDKEntryPoints: health, service/device config forms, read-only command unsupported.

No live SolarEdge account, vendor API, MQTT telemetry receiver, signed installer or UI tested. No Docker image built. Initial VCS status error from non-git workspace was resolved using -buildvcs=false and rerun. Apache-2.0 candidate is subject to maintainer verification of copied runtime/SDK license notices.
