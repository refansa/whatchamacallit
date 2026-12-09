# WMI-03: Decision record and final audit

**Section:** Windows WMI · **Milestone:** infrastructure · **Status:** done
**Depends on:** WMI-02 · **Index:** [11-internal-wmi.md](../plan/11-internal-wmi.md)

## What this is

The code change removes `github.com/yusufpapurcu/wmi` but keeps `github.com/go-ole/go-ole`. That split is a design decision, not an accident, and it needs a durable record next to the other decisions. This item adds the ADR, updates the plan status, and runs the final module and repository audit.

## How to do it

1. Add ADR-003 to `.omp/plan/10-decisions.md` with the same shape as the existing entries:
   - **Status:** accepted after WMI-01 lands.
   - **Context:** the WMI module is a generic WQL client; the tool uses one query and one field; `go-ole` owns the COM layer.
   - **Decision:** implement the query in `pkg/hwmon/wmi_windows.go`, remove `yusufpapurcu/wmi`, keep `go-ole`.
   - **Consequences:** the module graph keeps one Windows-only dependency; the query and its cleanup are now owned in this repository; a second WMI query should extract the session helper into `pkg/wmi`.
   - **Reopen when:** `go-ole` is abandoned, a security issue appears, or the module graph size becomes a requirement.
2. Change the status line in `.omp/plan/11-internal-wmi.md` from `proposed` to `accepted`.
3. Leave the parity count in `.omp/plan/09-work-breakdown.md` unchanged. The WMI items are infrastructure and are not parity work.
4. Confirm `.omp/work-items/README.md` lists the WMI prefix and the new file total.
5. Run the final audit and record the outputs in the item:
   - `go mod tidy` leaves no diff.
   - `go list -m all` contains `go-ole` and not `yusufpapurcu/wmi`.
   - `grep -rn 'yusufpapurcu' --include='*.go' --include='go.mod' --include='go.sum' .` returns nothing.
   - `GOOS=windows GOARCH=amd64 go build ./...` and `GOOS=windows GOARCH=amd64 go vet ./...` pass.
   - `golangci-lint run ./...`, `task addlicense-check`, and the composite-literal checker pass.

## Verification

- ADR-003 is present in `10-decisions.md` and names the reopen conditions.
- `11-internal-wmi.md` reads `accepted`.
- The module audit shows only `go-ole`.
- The Windows cross-build and vet pass.
- Lint, license, and literal checks pass.
- The work-items README count matches the files on disk.
