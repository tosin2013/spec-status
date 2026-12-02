# Research: Windows support

## R1 — Path hazard rules on every platform

- **Decision:** In `NormalizeRel`, refuse a component (as `CodeUnsafe`) that:
  - contains `:`;
  - has a base name (the part before the first `.`, case-insensitive) of `CON`, `PRN`, `AUX`, `NUL`, `COM0`–`COM9`, `LPT0`–`LPT9`, or `COM`/`LPT` followed by a superscript `¹`, `²` or `³`;
  - ends with `.` or a space;
  - contains `~` followed by at least one digit (an 8.3 alias).

  Already refused: backslash, absolute paths, `..`, NUL bytes and `%`.
- **Rationale:** the owner chose this on 2026-11-24: refuse everywhere, so a project gives one report on every operating system. No fixture uses these forms (scanned 2026-11-24).
- **Alternatives considered:**
  - Windows only: reports would differ between operating systems.
  - Resolving 8.3 names to long names: more security-sensitive code, rejected by the owner.

## R2 — Identity on Windows

- **Decision:**
  - `identity(path)`: open with `CreateFile(path, 0 or FILE_READ_ATTRIBUTES, FILE_SHARE_READ|FILE_SHARE_WRITE, nil, OPEN_EXISTING, FILE_FLAG_OPEN_REPARSE_POINT|FILE_FLAG_BACKUP_SEMANTICS, 0)`, then `GetFileInformationByHandle`, which gives the volume serial number, file index (high and low) and attributes.
  - Device = volume serial; file ID = `serial:indexHigh:indexLow`.
  - Size and mtime come from the same structure, for `sameIdentity`.
- **Rationale:** on Windows, `FileInfo.Sys()` from `os.Lstat` is `*Win32FileAttributeData`, which has no serial or index. The handle query is exact, and it also detects hard links and case variants of the same file (FR-004).
- **Alternatives considered:** `os.SameFile`, which compares two `FileInfo` values but gives no device number, and so cannot enforce the "same volume as the root" rule.

## R3 — Reparse points and junctions

- **Decision:** a component is refused when `FILE_ATTRIBUTE_REPARSE_POINT` (0x400) is set, read from the handle in R2 or from `Win32FileAttributeData.FileAttributes`.
- **Rationale:** Go 1.23+ reports mount points (junctions) as `ModeIrregular`, not `ModeSymlink`, so today's `ModeSymlink` test would let a junction through. The attribute covers symlinks, junctions, mount points and other reparse points.
- **Alternatives considered:** also rejecting `ModeIrregular`. It is kept as a second check on every platform, but the attribute is the primary test.

## R4 — Defending against races (in place of `confirmOpened`)

- **Decision:**
  - For each read or listing, open each directory from the root to the parent of the target in turn, with `FILE_FLAG_BACKUP_SEMANTICS|FILE_FLAG_OPEN_REPARSE_POINT` and share mode `FILE_SHARE_READ|FILE_SHARE_WRITE` (no `FILE_SHARE_DELETE`).
  - Check each one: a directory, not a reparse point, and on the root's volume.
  - Keep all of them open until the read finishes. Then open the target the same way: `GENERIC_READ` for files, listing access for directories.
  - Windows does not allow a directory with an open handle that lacks delete sharing to be renamed or deleted, so no component can be swapped between the check and the read.
  - A sharing violation is a visible `unavailable` error.
- **Rationale:** this gives the same guarantee as Linux's `/proc/self/fd` check, using only `syscall`.
- **Alternatives considered:**
  - `GetFinalPathNameByHandleW` through `syscall.NewLazyDLL`: it loads a DLL, is still racy, and needs path normalization of `\\?\`.
  - `x/sys/windows`: breaks the allowlist.
- **To verify on Windows CI:** `os.NewFile` on a directory handle can `ReadDir`. If it cannot, list with `os.ReadDir(path)` while holding the chain, then compare the identity before and after.

## R5 — Tests that cannot run on Windows

- **Decision:** FIFO tests already depend on `syscallMkfifo`, which returns an error off Linux and Darwin. They will `t.Skip("named pipes are not files on Windows")` when `runtime.GOOS == "windows"`. Tests using `0o000` permission bits are skipped the same way.
- Symlink tests: `os.Symlink` works on the GitHub Windows runners (admin). If symlink creation is not permitted, the test skips with a reason and the junction tests still run.
- Junctions are created in tests with `exec.Command("cmd", "/c", "mklink", "/J", link, target)`. This is allowed in tests, and the imports guard covers non-test code only.

## R6 — Line endings

- **Decision:** `.gitattributes` with `* text=auto eol=lf`, so a Windows checkout keeps LF in fixtures, golden JSON and README samples.
- **Rationale:** the byte-exact tests (TestReadmeSamples, conformance, `pkg/status` identity) would otherwise fail on Windows because of CRLF conversion.

## R7 — Windows release packaging and smoke tests

- **Decision:**
  - Archives are `.zip` files containing `spec_<v>_windows_<arch>/spec.exe`, LICENSE and README.md, built with `zip -r` on the Linux build job.
  - The checksums file lists all archives (the glob becomes `spec_${VERSION}_*.{tar.gz,zip}`, excluding the extension zip pattern, which is listed explicitly).
  - Smoke jobs on `windows-latest` and `windows-11-arm` run `shell: pwsh`. They:
    - check the platform with `[Runtime.InteropServices.RuntimeInformation]::OSArchitecture`;
    - compare `Get-FileHash -Algorithm SHA256` with the checksums line;
    - run `Expand-Archive` and check the listing;
    - then run the same `version`, help, status, JSON and fatal checks against `spec.exe`.
- **Rationale:** PowerShell is native on both runners and on users' machines, and its checks match what the README tells users to run.
