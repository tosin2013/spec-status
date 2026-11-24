# Quickstart: validating Windows support

**Local (any OS):**
- `GOOS=windows GOARCH=amd64|arm64 CGO_ENABLED=0 go vet ./... && go build ./cmd/spec` succeeds.
- `go test ./internal/safeio -run NormalizeRel` passes, with the new hazard cases refused.
- Linux and macOS output for every fixture root is byte-identical to v0.4.1 (snapshot comparison).

**PR CI:** `test (windows-latest, …)` and `test (windows-11-arm, …)` pass. Their logs show the platform assert and the Windows safeio tests: junction, symlink, parent junction, ADS, reserved, trailing dot, 8.3, hard link once, case variant once, `.ENV` refused, changed file.

**Release v0.5.0:** smoke jobs on both Windows runners pass, with `spec.exe version` showing `target: windows/<arch>`. The draft has two `.zip` archives with smoke links.

**Post-release:** follow the PowerShell README steps on a Windows machine, if one is available. Otherwise the native smoke jobs are the evidence.
