# Tasks: Windows support (amd64, arm64)

**Input**: Design documents from `specs/015-windows-support/`

**Prerequisites**: plan.md, spec.md, research.md (R1–R7), data-model.md, contracts/windows.md, quickstart.md

**Tests**: Requested by the spec (SC-001, SC-002, FR-006). The evidence for Windows behavior is native: the PR CI legs on `windows-latest` and `windows-11-arm`, then the v0.5.0 smoke jobs. Locally: `go test ./...` on darwin/arm64, Windows cross-compiles and `go vet`, and a byte comparison against v0.4.1 on every fixture root.

**Organization**: Tasks are grouped by user story. US1 and US2 share the Windows open layer built in Phase 2. US2's hazard rules apply on every platform (owner choice of 2026-11-24).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story the task belongs to (US1–US4)

## Phase 1: Setup

- [X] T001 Record the baseline:
  - build the v0.4.1 tag (`git worktree add` of `v0.4.1` in the scratchpad, `CGO_ENABLED=0 go build -o <scratch>/spec-v041 ./cmd/spec`);
  - save `--json` and `--color=never` text output plus exit codes for every fixture root (each directory under `testdata/` holding a non-symlink `.specify`, plus the repository root) into `<scratch>/baseline/`.

  This baseline is used by T030 (SC-005).
- [X] T002 [P] Add `.gitattributes` at the repository root with `* text=auto eol=lf` (research R6). Then run `git add --renormalize . && git status --short` and confirm no committed file changes (everything is already LF).
- [X] T003 [P] Confirm the Windows starting point:
  - `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...` and the same for `GOARCH=arm64`. Both are expected to pass with the `open_other.go` stubs.
  - Check that `go test -c` builds each test package for both, with `GOOS=windows go test -c -o /dev/null ./internal/...`. Note which test files fail to compile on Windows: these need build tags or helpers in T024.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: A platform hook for "is this a link-like entry", and a Windows open layer. Every read on Windows depends on these.

- [X] T004 In `internal/safeio`, add a per-platform `isLink(fi os.FileInfo) bool`:
  - `open_unix.go` returns `fi.Mode()&os.ModeSymlink != 0`, so behavior is unchanged.
  - `open_windows.go` returns true when `fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0`, or when `fi.Sys()` is `*syscall.Win32FileAttributeData` with `FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0` (research R3; Go 1.23+ reports junctions as `ModeIrregular`).
  - `open_other.go` returns `ModeSymlink`.

  Export `IsLink(fi os.FileInfo) bool` from `internal/safeio/fs.go` as a thin wrapper, for root discovery.
- [X] T005 In `internal/safeio/fs.go`, replace every `info.Mode()&os.ModeSymlink != 0` test with `isLink(info)`: in `StatRel` (~l.224), `ReadRel` (~l.246), `ListDir` (~l.317 and the entry switch at ~l.358) and `rejectSymlinkParents` (~l.413). Rename `rejectSymlinkParents` to `rejectLinkParents` and update its callers and comments. No behavior change on Linux and macOS.
- [X] T006 In `internal/status/run.go` (~l.151, root discovery), use `safeio.IsLink(info)` instead of `info.Mode()&os.ModeSymlink == 0`, so a `.specify` junction is treated like a `.specify` symlink. Keep the `SS_ROOT_UNAVAILABLE` message. Check `internal/status/imports_test.go` and the dependency closure tests still pass.
- [X] T007 Narrow the `internal/safeio/open_other.go` build tag to `//go:build !linux && !darwin && !windows`.
- [X] T008 Create `internal/safeio/open_windows.go` (`//go:build windows`), standard library `syscall` only, with no `x/sys/windows` and no `NewLazyDLL` (plan Technical Context). Add a helper `openHandle(path string, access uint32) (syscall.Handle, *syscall.ByHandleFileInformation, error)`:
  - `syscall.CreateFile(UTF16PtrFromString(path), access, FILE_SHARE_READ|FILE_SHARE_WRITE, nil, OPEN_EXISTING, FILE_FLAG_OPEN_REPARSE_POINT|FILE_FLAG_BACKUP_SEMANTICS, 0)`. Share mode **without** `FILE_SHARE_DELETE` (research R4).
  - Then `syscall.GetFileInformationByHandle`.
  - Map `ERROR_FILE_NOT_FOUND`/`ERROR_PATH_NOT_FOUND` to `CodeNotFound`, `ERROR_SHARING_VIOLATION`/`ERROR_ACCESS_DENIED` to `CodeUnavailable`, and anything else to `CodeUnavailable`, mirroring `mapOpenErr` in `open_unix.go`.
- [X] T009 In `internal/safeio/open_windows.go`, implement identity (research R2):
  - `deviceOf(fi)` and `fileID(fi)` cannot use `FileInfo.Sys()` on Windows. Add a Windows-only `identityOf(path string) (dev uint64, id string, err error)` that uses `openHandle(path, FILE_READ_ATTRIBUTES)` and returns `VolumeSerialNumber` and `fmt.Sprintf("%d:%d:%d", VolumeSerialNumber, FileIndexHigh, FileIndexLow)`, then closes the handle. Use `strconv` rather than `fmt` if the file already avoids `fmt`.
  - Find every `deviceOf`/`fileID` call site in `fs.go`, and route them through a per-platform `pathIdentity(full string, fi os.FileInfo) (dev uint64, id string, ok bool)`. On Unix it wraps the existing `deviceOf`/`fileID`, so Unix is unchanged; on Windows it calls `identityOf(full)`.
- [X] T010 In `internal/safeio/open_windows.go`, implement the handle chain (research R4) as `openChain(root, full string) (chain []syscall.Handle, err error)`:
  - open `root` and each directory component between `root` and `filepath.Dir(full)`, in order, with `openHandle(…, FILE_READ_ATTRIBUTES|FILE_LIST_DIRECTORY)`;
  - for each one, require `FileAttributes&FILE_ATTRIBUTE_DIRECTORY != 0`, `FileAttributes&FILE_ATTRIBUTE_REPARSE_POINT == 0` (else `CodeUnsafe`) and `VolumeSerialNumber` equal to the root's (else `CodeUnsafe`);
  - on any failure, close every handle already opened.

  Add `closeChain(chain)`.
- [X] T011 In `internal/safeio/open_windows.go`, implement the open functions so `fs.go`'s callers keep their current signatures:
  - `openNoFollow(path)`: `openChain`, then `openHandle(path, GENERIC_READ)`. Require a non-directory, non-reparse file (else `CodeUnsafe`), and wrap it with `os.NewFile(uintptr(h), path)`.
  - `openDirNoFollow(path)`: the same for a directory.

  Keep the chain alive until the returned `*os.File` is closed. Use a small `chainFile` registry keyed by the `*os.File`, or change the call sites in `fs.go` to `defer release()`; pick one, and use it for both functions.
  - `confirmOpened(f, root)` on Windows checks that the handle's `VolumeSerialNumber` equals the root's and that the file is not a reparse point. The held chain is the race defense, so no path re-resolution is needed.
- [X] T012 Verify `ListDir` on Windows (research R4, "to verify"):
  - If `(*os.File).ReadDir` works on the `os.NewFile` directory handle from T011, use it.
  - Otherwise, in `open_windows.go`, add a `readDirHeld(path string) ([]os.DirEntry, error)` that calls `os.ReadDir(path)` while the chain is held and compares `identityOf(path)` before and after (mismatch → `CodeChanged`). Then have `ListDir` use it on Windows through a per-platform hook, with Unix keeping its current path.

  Record which branch was taken in the implementation record (T034).
- [X] T013 Cross-compile and vet: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./... && go build ./cmd/spec`, the same for `arm64`, and `go test ./...` on darwin/arm64, all passing. Then check `go list -deps ./pkg/status` with `GOOS=windows`: only the standard library and this module (`TestLibraryDependencyClosureIsStandardLibrary`, FR-010).

**Checkpoint**: Windows builds have a real read layer. Unix behavior and tests are unchanged.

---

## Phase 3: User Story 2 - Windows path tricks never lead outside the project (Priority: P1)

**Goal**: The hazard forms are refused on every platform (R1), and reparse points are refused on Windows (FR-002, FR-003).

**Independent Test**: `go test ./internal/safeio -run 'NormalizeRel|Hazard'` passes on every platform. On Windows CI, `fs_windows_test.go` refuses each hazard without opening anything outside the root.

### Tests for User Story 2

- [X] T014 [P] [US2] In `internal/safeio/fs_test.go`, add a table test `TestNormalizeRelWindowsHazards`. Each of these must be refused with `CodeUnsafe`, on every platform:
  - `specs/001/tasks.md:hidden`, `c:x`, `a/b:c/d`
  - `CON`, `con`, `nul.md`, `specs/AUX/tasks.md`, `com1.txt`, `COM0`, `LPT9.log`, `COM¹`, `lpt³.md`
  - `specs.`, `specs/001/tasks.md.`, `tasks.md `, `specs /x`
  - `SPECS~1`, `specs/SECRET~1.JSO`, `x~12`

  These must be accepted: `console.md`, `nullable/tasks.md`, `com10.md`, `lpt.md`, `a~b.md`, `notes~.md`, `CONTRIBUTING.md`, `specs/001-con/tasks.md`.

  (The `COM10`, `~` without a following digit, and `CON` prefix-in-a-longer-name cases pin the boundaries in research R1.)
- [X] T015 [P] [US2] Create `internal/safeio/fs_windows_test.go` (`//go:build windows`). Junctions are created with `exec.Command("cmd", "/c", "mklink", "/J", link, target)`; test code may use `os/exec`, because the imports guard covers non-test files only. Cases:
  - (a) a tasks file that is an `os.Symlink` (skip with a reason if creation returns a privilege error);
  - (b) a junction to a directory outside the root, as the target of `ListDir` → `CodeUnsafe`;
  - (c) a junction as a parent directory of a read file → `CodeUnsafe`, with the outside file never read (put a sentinel file outside the root and assert its content never appears);
  - (d) `.specify` as a junction → `New`/root discovery refuses;
  - (e) a hard link created with `os.Link`: two paths, same `pathIdentity`;
  - (f) a case variant, `TASKS.md` vs `tasks.md`: same `pathIdentity`;
  - (g) `.ENV` and `Secrets.JSON` → refused as sensitive without opening;
  - (h) a file grown between check and read through `SetAfterReadHook` → `CodeChanged`, as the Unix test does;
  - (i) while a read holds the chain, `os.Rename` of a parent directory fails (proves the no-`FILE_SHARE_DELETE` defense, R4).
- [X] T016 [P] [US2] In `internal/status`, add a Windows-only test (`internal/status/windows_safety_test.go`, `//go:build windows`) that builds a temp project whose linked tasks file sits under a junction pointing outside the root. `Evaluate` must report the same unsafe-path diagnostic code that `inventory_safety_test.go` and `review2_test.go` expect for a symlink on Unix, and the item's tasks state must be the same as the Unix symlink case.

### Implementation for User Story 2

- [X] T017 [US2] In `internal/safeio/fs.go`, extend `NormalizeRel` (~l.140–165) with the R1 component rules, applied to each `/`-separated component after the existing checks. Add a helper `windowsHazard(part string) bool`:
  - `strings.ContainsRune(part, ':')`;
  - a trailing `.` or ` `;
  - a reserved device name: the base is the part before the first `.`, compared case-insensitively against `CON`, `PRN`, `AUX`, `NUL`, `COM0`–`COM9`, `LPT0`–`LPT9`, and `COM`/`LPT` followed by `¹`, `²` or `³`;
  - an 8.3 alias: the base name contains `~` immediately followed by a digit.

  Return `CodeUnsafe`. Document the rules in the function comment, citing FR-003 and the owner choice of 2026-11-24.
- [X] T018 [US2] Scan every fixture for the new forms: run `go test ./...`, then `CGO_ENABLED=0 go run ./cmd/spec status --json --root <each fixture root>`, and grep the output for any new `SS_PATH_UNSAFE`. Expect none (research R1 scanned 2026-11-24). If any appears, stop and report it; do not change a hand-counted `expected.json`.

**Checkpoint**: All hazard forms are refused on every platform. Reparse-point refusals are ready for Windows CI.

---

## Phase 4: User Story 1 - A Windows user gets the same report (Priority: P1)

**Goal**: The same JSON bytes, text facts and exit codes on Windows as on Linux (FR-005, SC-001); a release archive for each Windows architecture (FR-008).

**Independent Test**: On Windows CI, `TestMatchesCLI`, the conformance tests and `TestReadmeSamples` pass unchanged. The v0.5.0 smoke jobs run `spec.exe` and see `target: windows/<arch>`.

### Tests for User Story 1

- [X] T019 [P] [US1] Check the path separator in reports: `grep -rn 'filepath.Join\|filepath.Rel\|filepath.ToSlash' internal/status internal/safeio`. Every path that reaches a report field (sources, task files, spec dirs, diagnostic locations) must be root-relative and `/`-separated. Add `filepath.ToSlash` where a report path could carry `\` on Windows. Add one assertion in `internal/status` tests that no report JSON for `testdata/example-roadmap` contains a backslash (it runs on every platform, including Windows CI).

### Implementation for User Story 1

- [X] T020 [US1] In `.github/workflows/release.yml` "Build, package and checksum":
  - keep the four tar.gz targets;
  - add `windows/amd64` and `windows/arm64`, built with `GOOS=windows`, the same `-trimpath`/`-ldflags` and output `spec.exe`;
  - package each as `spec_${VERSION}_windows_<arch>.zip`, with top-level folder `spec_${VERSION}_windows_<arch>/` containing `spec.exe`, `LICENSE` and `README.md`, using `zip -r -X`;
  - extend the checksum command to include `spec_"${VERSION}"_*.zip` next to the tar.gz glob. The extension zip name `spec-status-extension_*` does not match `spec_*`, so confirm it is still listed by its own line.
- [X] T021 [US1] In `.github/workflows/release.yml`, add `windows-latest` and `windows-11-arm` to the smoke matrix, with a Windows-only step `Smoke-test this platform's archive (Windows)` (`if: runner.os == 'Windows'`, `shell: pwsh`; research R7). The existing Unix step gets `if: runner.os != 'Windows'`. The Windows step:
  - (1) maps `[Runtime.InteropServices.RuntimeInformation]::OSArchitecture` `X64`→`amd64`, `Arm64`→`arm64`, else fails;
  - (2) finds the checksums line for its zip and compares it with `(Get-FileHash -Algorithm SHA256 $zip).Hash.ToLower()`;
  - (3) `Expand-Archive` to a temp dir, asserting `spec.exe`, `LICENSE` and `README.md` are present;
  - (4) runs `spec.exe version` and asserts `version: $env:VERSION`, `target: windows/<arch>` and `release build`;
  - (5) runs the same help, `status`, `--json` and fatal-root checks the Unix step runs, with the same expected exit codes, using `$LASTEXITCODE`.

  Mirror each Unix check line by line, and keep the extension smoke on `ubuntu-latest` only.
- [X] T022 [US1] In `.github/workflows/release.yml`, change the draft job:
  - add rows `smoke (windows-latest)|windows/amd64` and `smoke (windows-11-arm)|windows/arm64` to the job→platform table;
  - make the notes line print the `.zip` name for Windows rows and `.tar.gz` for the others;
  - pass all six archives explicitly to `gh release create`, in table order;
  - fail with `::error::` if either Windows smoke URL or archive is missing (FR-008).
- [X] T023 [US1] Run `actionlint` on `.github/workflows/release.yml`. Dry-run the draft job's notes logic locally with a stub job list, as in feature 014: six notes lines, six assets, and a missing `windows-11-arm` job fails.

**Checkpoint**: The release workflow builds, smoke-tests and drafts both Windows archives.

---

## Phase 5: User Story 3 - Every change is tested on Windows (Priority: P2)

**Goal**: The full suite on native Windows amd64 and arm64 in PR CI, with Unix-only tests skipped with a reason (FR-006, FR-007).

**Independent Test**: The PR's CI shows passing `test (windows-latest, …)` and `test (windows-11-arm, …)` jobs. Their logs show the platform assert, the Windows safeio tests, and named skips.

- [X] T024 [US3] Make Unix-only tests Windows-aware (research R5), in `internal/safeio/fs_test.go`, `internal/status/inventory_safety_test.go`, `internal/status/review2_test.go` and `internal/cli/cli_test.go`:
  - FIFO cases (`syscallMkfifo`/`Mkfifo`): `if runtime.GOOS == "windows" { t.Skip("named pipes are not files on Windows; refusal of non-regular files is covered by fs_windows_test.go") }`.
  - `0o000`/`Chmod` permission cases: skip on Windows with "Unix permission bits do not deny reads on Windows".
  - `os.Symlink` cases: if `os.Symlink` returns an error on Windows, `t.Skip("symlink creation not permitted: " + err.Error())`. Junction coverage is in T015 and T016.
  - `/proc` cases: Linux-only skips, if not already guarded.

  Any file that fails to compile on Windows (from T003) moves its Unix-only helpers to a `_unix_test.go` file with `//go:build linux || darwin`. Each skip states its reason; no test passes silently.
- [X] T025 [US3] Check other test assumptions on Windows:
  - `t.TempDir()` paths with `\` passed as `--root`;
  - tests that compare paths as strings (use `filepath.ToSlash` or `filepath.Join`);
  - tests that run `go build` or shell scripts (`scripts/*.sh`), which are skipped on Windows with a reason if they need bash;
  - `TestReadmeSamples` and conformance golden files, which rely on T002's LF checkout.

  Fix whatever T003 and T013 flagged.
- [X] T026 [US3] In `.github/workflows/ci.yml`:
  - add `windows-latest` and `windows-11-arm` to `matrix.os`;
  - give the "Assert platform" step `if: runner.os != 'Windows'`, and add a Windows variant (`if: runner.os == 'Windows'`, `shell: pwsh`). It asserts `go env GOOS GOARCH` equals `windows amd64` / `windows arm64`, and that `[Runtime.InteropServices.RuntimeInformation]::OSArchitecture` is `X64` / `Arm64`, per the label (data-model.md);
  - set `shell: bash` on "Assert go.mod minimum" (Git Bash is present on both runners);
  - keep `CGO_ENABLED: '0'` for `go test`;
  - in the hygiene job, remove "build windows/amd64 (compile check only, not supported)" and the now-redundant "build linux/arm64 (compile check only, not supported)" (linux/arm64 is a native test leg since 014). Replace them with one `build windows/arm64` compile check, or drop both if every target is now a test leg (it is).

  Update the comment "Every supported release platform (D-2026-11-24-01)".
- [X] T027 [US3] Run `actionlint` on `.github/workflows/ci.yml`. Push the branch, open the implementation PR, and watch both Windows legs. For each failure:
  - diagnose it from the logs;
  - fix it in the matching task's files;
  - record which research "to verify" items (R4 `ReadDir` on a handle, R5 symlink privilege, R6 checkout line endings) were confirmed or needed the fallback.

**Checkpoint**: All 12 test jobs (6 platforms × 2 Go versions) pass.

---

## Phase 6: User Story 4 - Windows users can install it from the docs (Priority: P2)

**Goal**: PowerShell install steps, platform listings and agent-prompt mapping (FR-009).

**Independent Test**: The README and getting-started have a PowerShell block with checksum verification. The agent prompt maps Windows x64 and Arm. `TestReadmeSamples` and `TestDocsInstallCommandsAreNotPinned` pass.

- [X] T028 [P] [US4] In `README.md`:
  - add the platform table rows `windows/amd64` and `windows/arm64` "since v0.5.0" (smoke-test links come in the post-release record PR, as in 014);
  - add a PowerShell install block next to the existing shell block:
    - look up the latest version (`Invoke-RestMethod https://api.github.com/repos/tosin2013/spec-status/releases/latest`);
    - `Invoke-WebRequest` the zip and checksums;
    - compare `Get-FileHash` with the checksums line;
    - `Expand-Archive`, put `spec.exe` in a user directory on `PATH`, and run `spec version`.

  Keep it unpinned (`TestDocsInstallCommandsAreNotPinned`). Update the README limits line.
- [X] T029 [P] [US4] In `docs/agent-prompt.md`, add Windows x64 → `windows_amd64` and Windows Arm → `windows_arm64` (`.zip`, `spec.exe`) to the platform mapping, with the PowerShell checksum command. Also update:
  - `docs/getting-started.md`: Windows install steps;
  - `docs/architecture.md`: the CI line, release diagram and supported platforms;
  - `docs/development.md`: the CI matrix;
  - `docs/limits.md`:
    - remove "Windows builds compile but cannot read files";
    - add the every-platform refusals (`:`, reserved names, trailing dot or space, 8.3 `~digit`) as a pre-1.0 change;
    - automatic color off on Windows (`--color=always` works);
    - symlinks and junctions refused.
  - `docs/library.md`: list the tested platforms.

**Checkpoint**: The docs list six platforms, and the PowerShell steps match the smoke job checks.

---

## Phase 7: Polish & Cross-Cutting Concerns

- [X] T030 Byte comparison (SC-005, FR-011): build the branch and compare `--json`, `--color=never` text and exit codes for every fixture root against the T001 baseline. Expect byte-identical output. Any difference other than an FR-003 refusal blocks the PR. Record the count of roots compared.
- [X] T031 [P] Update `RELEASING.md`: the asset checklist becomes 6 binary archives (4 tar.gz, 2 zip), the checksums file and the extension zip, 8 assets in all. Add the Windows smoke-job names. Also update `specs/004-release-engineering/contracts/release-assets.md` and `release-workflow.md`, and add a superseding note to `specs/014-more-release-platforms/contracts/platforms.md`: six platforms as of 015.
- [X] T032 [P] Set the extension version to `0.5.0` in `extensions/spec-status/extension.yml` and its README heading (the release `verify` job requires it to equal the tag).
- [X] T033 Run `gofmt -l .`, `go vet ./...` (native and both Windows cross targets), `go mod tidy -diff`, `CGO_ENABLED=0 go test ./...`, `actionlint`, and `./spec status --color=never --fail-on error` on this repository. All must be clean.
- [X] T034 Add a "Windows support (feature 015, roadmap 020)" row to the Implementation record in `specs/001-spec-status/tasks.md`, with status "Implemented; not yet released or verified". Record:
  - which T012 branch was used;
  - the T030 comparison count;
  - the Windows CI run;
  - the FR-003 behavior change;
  - "Executed by the implementer, not independently verified".

  Draft the v0.5.0 release-notes section (new platforms; the FR-003 refusals as a compatibility note; no CLI or JSON schema change) in the PR description.
- [X] T035 Run the quickstart (`specs/015-windows-support/quickstart.md`) local checks and tick each one in the PR description. Release-time and post-release checks stay pending until v0.5.0 is tagged by the owner.

---

## Dependencies & Execution Order

- **Setup (Phase 1):** T001–T003. T002 and T003 can run in parallel with T001.
- **Foundational (Phase 2):** T004 → T005 → T006, and T007 → T008 → T009 → T010 → T011 → T012 → T013. Blocks all stories.
- **US2 (Phase 3):** T014–T016 are written first (T014 fails until T017). T017 → T018. Depends on Phase 2.
- **US1 (Phase 4):** T019 can run after Phase 2. T020 → T021 → T022 → T023 (same file). Independent of US2's code, but the Windows smoke tests only pass once Phase 2 works natively.
- **US3 (Phase 5):** T024–T025 after Phase 2 and T015/T016 exist. T026 → T027. T027 is the native proof for US1–US3.
- **US4 (Phase 6):** T028 and T029 can run in parallel with Phases 3–5.
- **Polish (Phase 7):** T030 after all code tasks. T031 and T032 in parallel. T033 → T034 → T035 last.

## Parallel Opportunities

- T002, T003 alongside T001.
- T014, T015 and T016 (three different test files).
- T019 alongside T020–T023.
- T028 and T029 (different docs) alongside Phases 3–5.
- T031 and T032.

## Implementation Strategy

1. **MVP (US2 + Phase 2):** the portable hazard rules and the Windows open layer, proven by T014–T016 on Windows CI. This is the security-critical core; nothing is advertised yet.
2. **US3:** Windows CI legs green (T024–T027). This is the evidence gate for everything else.
3. **US1:** release packaging and smoke tests (T019–T023). These are exercised for real only when the owner tags v0.5.0.
4. **US4 and Polish:** docs, byte comparison, record.

Then the PR, owner merge, owner tag v0.5.0, post-release checks, and roadmap 020 → verified with approval.
