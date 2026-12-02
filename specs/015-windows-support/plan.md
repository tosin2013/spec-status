# Implementation Plan: Windows support (amd64, arm64)

**Branch**: `015-windows-support` | **Date**: 2026-11-24 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/015-windows-support/spec.md` (roadmap 020, D-2026-11-24-01 (2), owner choices of 2026-11-24 on path rules and 8.3 names; target v0.5.0).

## Summary

**1. Portable path rules (all platforms, R1).** `safeio.NormalizeRel` refuses five component forms:
- `:` anywhere;
- Windows reserved device names (`CON`, `PRN`, `AUX`, `NUL`, `COM0`–`COM9`, `LPT0`–`LPT9`, including the superscript-digit variants, with or without an extension, any case);
- a trailing `.` or space;
- an 8.3-style `~` followed by digits in the base name.

A leading drive or UNC form is already refused, because of the backslash and absolute-path checks. No current fixture is affected.

**2. A Windows open layer, `internal/safeio/open_windows.go`, standard library `syscall` only (R2–R4).**
- **Identity:** the volume serial number plus the 64-bit file index, from `GetFileInformationByHandle` on a handle opened with `FILE_FLAG_OPEN_REPARSE_POINT|FILE_FLAG_BACKUP_SEMANTICS`. On Windows, `deviceOf` and `fileID` come from this handle-based identity, not from `FileInfo.Sys()`.
- **Reparse points:** any component whose attributes include `FILE_ATTRIBUTE_REPARSE_POINT` is refused. This covers symlinks, junctions and other reparse points. The symlink-parent check uses the attribute on Windows, because Go 1.23+ reports junctions as `ModeIrregular`, not `ModeSymlink`.
- **Race defense (`confirmOpened`):** a handle chain. Every directory from the root down to the target is opened in turn with `FILE_FLAG_OPEN_REPARSE_POINT` and a share mode **without** `FILE_SHARE_DELETE`. Each one is checked to be a non-reparse directory with the expected identity, and it is held open until the read finishes, so no component can be renamed or replaced in between. The final file is opened the same way and checked to be a regular, non-reparse file on the root's volume.
- This replaces Linux's `/proc/self/fd` check without `GetFinalPathNameByHandle`, which is not in `syscall`.

**3. Root discovery.** The `.specify` check in `internal/status/run.go` and `safeio.New` use the same reparse-attribute test, so a `.specify` junction is refused, as a `.specify` symlink is on Unix.

**4. CLI.** The existing `term_other.go` and `fifo_other.go` build tags already cover Windows: no automatic color, and width from `COLUMNS`. The spec now says automatic color stays off on Windows.

**5. Tests.**
- **New Windows tests** (`internal/safeio/fs_windows_test.go`): a symlink, a junction (created with `cmd /c mklink /J` in tests), a junction as a parent directory, ADS, reserved names, trailing dots and spaces, 8.3 names, a hard link counted once, a case variant counted once, a sensitive name in upper case, and a file changed during the read.
- **Cross-platform tests:** for the FR-003 rules, in the `NormalizeRel` tests.
- **Existing tests:** Unix-only cases (FIFOs, permission bits) get `runtime.GOOS` skips with a reason.
- **`.gitattributes`:** `* text=auto eol=lf`, so fixtures and samples keep LF on Windows checkouts.

**6. CI and release.**
- `ci.yml`: the test matrix adds `windows-latest` and `windows-11-arm`. The platform assert on Windows uses PowerShell's `RuntimeInformation.OSArchitecture` (X64, Arm64), because Git Bash may itself be x64 on Arm.
- `release.yml`: builds `spec_<v>_windows_<arch>.zip` (`spec.exe`, LICENSE, README.md). Smoke jobs on both Windows runners use pwsh: `Get-FileHash`, `Expand-Archive`, then the same checks. The draft job's platform table gains the two Windows rows.

**7. Docs.**
- the README PowerShell install block and platform table;
- the agent-prompt mapping (`windows_amd64`, `windows_arm64`, with a pwsh checksum line);
- getting started, architecture, limits (the 8.3 and reserved-name refusals; automatic color off on Windows);
- RELEASING.md (eight assets) and the 004 and 014 contracts.

Extension version 0.5.0.

## Technical Context

**Language/Version**: Go 1.26 (`CGO_ENABLED=0`), GitHub Actions, PowerShell in the Windows smoke jobs

**Primary Dependencies**: standard library only (`syscall` on Windows). No `golang.org/x/sys/windows`: the allowlist permits `x/sys/unix` only in `internal/cli`, and `pkg/status` must stay standard library only.

**Storage**: none

**Testing**:
- `go test ./...` on six native platforms;
- new Windows safeio tests;
- byte comparison on Linux and macOS against v0.4.1 for every fixture root;
- release smoke tests on both Windows runners.

**Target Platform**: adds windows/amd64 (`windows-latest`) and windows/arm64 (`windows-11-arm`)

**Project Type**: CLI and library

**Performance Goals**: a handle per path component per read is acceptable. The per-file and per-run limits are unchanged.

**Constraints**:
- Art. II: no side effects, and holding a handle is not a write.
- Art. III: refuse instead of resolve.
- Art. V: the report bytes are unchanged, apart from the FR-003 refusals listed in the notes.
- Art. VII: platforms are advertised only after native smoke tests.

**Scale/Scope**:
- about 250 lines in `open_windows.go`, plus about 40 lines of shared path rules;
- about 300 lines of Windows tests;
- skips in roughly 4 test files;
- workflow and doc edits.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Article | Check | Result |
|---|---|---|
| I Truthful evidence | Same report on every platform. Refusals are visible diagnostics. | Pass |
| II Standalone, no side effects | Standard library only. Read-only handles. No network or exec in product code (tests may run `mklink`). | Pass |
| III Narrow, safe input | New refusals for Windows hazards on every platform. Junctions and reparse points are refused. Races are blocked by held handles. | Pass |
| IV History | Unchanged | Pass |
| V Compatibility | FR-003 refusals are a listed pre-1.0 behavior change. Everything else is byte-identical (checked). | Pass, with notes |
| VI No quarters | Not affected | Pass |
| VII Evidence-gated distribution | Windows is advertised only after native smoke tests. No signing claims. | Pass |
| VIII Approval | The owner tags and publishes | Pass |

Post-design re-check: unchanged.

## Project Structure

```text
internal/safeio/fs.go            NormalizeRel hazard rules; parent check via isReparse() hook
internal/safeio/open_windows.go  new: handle-chain open, identity, reparse checks (//go:build windows)
internal/safeio/open_unix.go     adds isReparse/identity shims (unchanged behavior)
internal/safeio/open_other.go    build tag narrowed to !linux && !darwin && !windows
internal/safeio/fs_windows_test.go  new
internal/status/run.go           .specify check via safeio helper
internal/*/..._test.go           GOOS skips for Unix-only cases
.gitattributes                   new
.github/workflows/{ci,release}.yml
README.md, docs/*, RELEASING.md, specs/004…, specs/014…/contracts, extensions/spec-status (0.5.0)
```

## Complexity Tracking

| Addition | Why needed | Simpler alternative rejected because |
|---|---|---|
| Handle chain held without `FILE_SHARE_DELETE` | Windows has no `openat`/`O_NOFOLLOW` per component and no `/proc/self/fd`. Holding handles is the standard-library way to stop a parent from being swapped. | `GetFinalPathNameByHandleW` through `NewLazyDLL` loads a DLL by name: more surface, and still racy before the open. `x/sys/windows` breaks the dependency allowlist. |
