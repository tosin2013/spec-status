# Feature Specification: Windows support (amd64, arm64)

**Feature Branch**: `015-windows-support`

**Created**: 2026-11-24

**Status**: Draft

**Input**: Roadmap item 020, decision D-2026-11-24-01 (2): "Windows support for amd64 and arm64, as its own feature: a Windows implementation of the root-confined, no-follow reads in `internal/safeio` (reparse points, junctions, alternate data streams, reserved names), the full test suite on `windows-latest` and `windows-11-arm`, and `.zip` archives with `spec.exe`, each smoke-tested natively." Pull-request CI runs the test suite on every supported platform (D-2026-11-24-01 (3)). Target v0.5.0.

## Context

`spec` and the `pkg/status` library read a project's files through one safety layer. That layer stays inside the project root and refuses to follow links out of it. It refuses device files, secrets and oversize files, and it notices files that change while being read (constitution Art. III). On Linux and macOS it relies on operating-system features for "open without following links" and "is this the file I checked".

A Windows build compiles today, but the safety layer has no Windows implementation, so every read is refused: `spec` cannot report on any project on Windows. Windows also has its own ways for a path to lead somewhere unexpected, and each must be refused rather than followed:

- symbolic links and directory junctions;
- alternate data streams (`file:stream`);
- reserved device names (`CON`, `NUL`, `COM1` …);
- trailing dots and spaces, which Windows strips;
- 8.3 short names;
- drive and UNC prefixes.

The goal is that a Windows user, whether a developer, a CI job or a Go program using `pkg/status`, gets the same report with the same safety guarantees as on Linux and macOS, with the evidence coming from native Windows machines.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A Windows user gets the same report (Priority: P1)

A developer on Windows (Intel/AMD or Arm) downloads the Windows archive, verifies its checksum, and runs `spec status` in a Spec Kit project. They get the same report (items, counts, phases, diagnostics, exit code) as a Linux or macOS user would get for the same files.

**Why this priority**: This is the outcome of roadmap item 020. Without it, Windows has no working `spec`.

**Independent Test**: On native Windows amd64 and arm64 machines, run `spec status --json` on every test fixture. The JSON equals the expected output used on Linux and macOS, and the hand-counted conformance fixtures pass unchanged.

**Acceptance Scenarios**:

1. **Given** a Spec Kit project on Windows, **When** the user runs `spec status`, **Then** the report lists the same items, statuses, task counts and diagnostics as on Linux for identical files, and the exit code is the same.
2. **Given** the release page, **When** a Windows user looks for their platform, **Then** there is a `.zip` archive for windows/amd64 and one for windows/arm64, each listed in the checksums file and each linked to a passing native smoke test.
3. **Given** `spec version` on Windows, **When** it runs, **Then** it shows the release version, the commit, `target: windows/<arch>` and `release build`.
4. **Given** paths in the report (sources, task files, spec dirs), **When** they are printed on Windows, **Then** they use `/` separators, exactly as on other platforms.

---

### User Story 2 - Windows path tricks never lead outside the project (Priority: P1)

A project may contain, by accident or on purpose, a symbolic link or directory junction pointing outside the root, a roadmap reference to an alternate data stream, a reserved device name, a name with a trailing dot or space, or a drive or UNC prefix. `spec` refuses each of these with the same kind of diagnostic it gives for symlinks on Linux. It never reads the target, never opens a device, and never leaves the root.

**Why this priority**: The safety guarantees are the reason the read layer exists (Art. III). Shipping Windows without them would be a regression in trust.

**Independent Test**: On native Windows CI, fixture projects containing each trick produce the expected refusal (unsafe path, or a fatal error for the roadmap itself), and no file outside the root is opened.

**Acceptance Scenarios**:

1. **Given** a linked tasks file that is a symbolic link or sits under a directory junction, **When** the report runs, **Then** the file is refused as unsafe and its content is not counted, matching the Linux behavior for symlinks.
2. **Given** a `Spec dir` or tasks reference that uses one of these forms, **When** the report runs, **Then** it is refused as an unsafe path:
   - an alternate data stream (`tasks.md:hidden`);
   - a reserved name (`CON`, `nul.md`, `COM1`);
   - a trailing dot or space;
   - an 8.3 short name (`SPECS~1`);
   - a drive letter (`C:`) or a UNC prefix (`\\server\share`).
3. **Given** a roadmap path that is itself a link or junction, **When** `spec status` runs, **Then** it stops with the same fatal code as on Linux.
4. **Given** a sensitive file name in any letter case (for example `.ENV`), **When** it is referenced, **Then** it is refused without being opened, as on other platforms.
5. **Given** a file replaced or changed between the safety check and the read, **When** the report runs, **Then** the change is detected and refused, as on other platforms.

---

### User Story 3 - Every change is tested on Windows (Priority: P2)

A maintainer's pull request runs the full test suite on native Windows amd64 and arm64 machines, next to the four existing platforms. A Windows-specific regression in reading, paths or output is caught before release.

**Why this priority**: D-2026-11-24-01 (3). The safety layer is new code, and only running it on Windows proves it works.

**Independent Test**: A pull request's CI shows passing test jobs on both Windows machines. Each job confirms the platform it ran on.

**Acceptance Scenarios**:

1. **Given** a pull request, **When** CI runs, **Then** the full test suite runs and passes on Windows amd64 and Windows arm64.
2. **Given** tests that exercise Unix-only facilities (named pipes, Unix permission bits, symlinks created without privileges), **When** they run on Windows, **Then** each is either replaced by a Windows equivalent or skipped with a stated reason. None is silently passing.
3. **Given** the hand-counted fixtures and documentation samples, **When** the repository is checked out on Windows, **Then** line endings stay as committed, so the counts and byte-for-byte samples still match.

---

### User Story 4 - Windows users can install it from the docs (Priority: P2)

A Windows user, or an AI agent following the published prompt, finds PowerShell instructions to download the archive, verify its checksum and put `spec.exe` on the path. The supported-platform list includes Windows with its smoke-test links.

**Why this priority**: Without install instructions, the archives are hard to use correctly, especially the checksum step.

**Independent Test**: The README and getting-started guide have a PowerShell install block. The agent prompt maps Windows x64 and Arm to the right archive names. The platform table lists both Windows archives.

**Acceptance Scenarios**:

1. **Given** the README, **When** a Windows user follows the PowerShell steps, **Then** they download the archive and checksums, verify the hash and run `spec version`.
2. **Given** the agent prompt, **When** an agent runs on Windows x64 or Windows Arm, **Then** it maps the machine to `windows_amd64` or `windows_arm64` and verifies the checksum before running the binary.

### Edge Cases

- **Case-insensitive file system:**
  - Two references that differ only in letter case name the same file. It is counted once, like a hard link today.
  - A sensitive name in another case is still refused.
- **Long paths:** paths longer than the classic 260-character limit inside the root are read or refused visibly, never truncated or redirected.
- **Hard links:** two paths to one file are counted once, as on Unix.
- **Root on a network share or a mapped drive:** the root is used as given. Links and junctions under it are still refused.
- **Text output in a Windows console:** colors are used only when explicitly requested (`--color=always`). Automatic color stays off on Windows in this release. Width comes from `COLUMNS`, otherwise 80, as on other platforms.
- **Line endings in project files:** roadmap and tasks files with CRLF endings are already read correctly on every platform. Report bytes are the same whichever line endings the input uses.
- **Windows Arm machines running x64 binaries under emulation:** the arm64 archive is the one smoke-tested on Arm. The test jobs check the real machine type, as the other platforms do.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: On Windows amd64 and arm64, `spec` and `pkg/status` MUST read project files through the safety layer with the same guarantees as on Linux and macOS:
  - confined to the root;
  - no following of links;
  - regular files only;
  - sensitive names refused without opening;
  - size and count limits;
  - detection of files that change during a read.
- **FR-002**: Symbolic links, directory junctions and other reparse points MUST be refused on every path component under the root, including the roadmap itself, with the same diagnostic kinds as Unix symlinks.
- **FR-003**: On every platform (owner choice 2026-11-24, so one project gives one report everywhere), root-relative paths MUST be refused as unsafe when:
  - a component contains an alternate data stream marker;
  - a component is a reserved device name (with or without an extension);
  - a component ends with a dot or space;
  - a component has the form of an 8.3 short name (a `~` followed by digits in the name part), because a short alias such as `SECRET~1.JSO` could get a sensitive file past the name filter;
  - the path has a drive or UNC prefix.
- **FR-004**: The same file reached by two paths (hard link, or a different letter case) MUST be counted once.
- **FR-005**: Report content (JSON bytes, text facts, exit codes) for a given set of files MUST be identical on Windows and on the other platforms. Paths in reports use `/`.
- **FR-006**: Pull-request CI MUST run the full test suite on native Windows amd64 and arm64 machines and check each job's actual platform. Unix-only tests MUST be skipped with a stated reason or have a Windows equivalent.
- **FR-007**: Test fixtures and documentation samples MUST keep their committed line endings on Windows checkouts.
- **FR-008**: Each release MUST include `spec_<v>_windows_amd64.zip` and `spec_<v>_windows_arm64.zip`. Each contains a top-level folder with `spec.exe`, LICENSE and README.md, appears in the checksums file, and is smoke-tested on a native Windows machine with the same checks as the other archives. The release MUST NOT be drafted unless both pass.
- **FR-009**: Documentation MUST include PowerShell install steps with checksum verification, list both Windows platforms, and map them in the agent prompt. The limits page MUST state any Windows-specific limit that remains.
- **FR-010**: The `pkg/status` library MUST work on Windows by the same code path and still link only the standard library and this module.
- **FR-011**: Behavior on Linux and macOS MUST be unchanged, byte for byte, on all existing fixtures. The only intended change there is FR-003: names in those forms are now refused, which is listed in the release notes as a pre-1.0 behavior change.

### Key Entities

- **Windows path hazard:** a path form that could lead outside the root or to something other than a regular file. The forms are reparse points (links and junctions), alternate data streams, reserved device names, trailing dots or spaces, drive or UNC prefixes and 8.3 short names.
- **Supported platform:** as in feature 014: an archive, a native smoke test and native CI test jobs. Two are added: windows/amd64 and windows/arm64.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On native Windows amd64 and arm64, 100% of the existing fixture roots produce the same `--json` bytes and exit codes as on Linux.
- **SC-002**: Each Windows path hazard in FR-002 and FR-003 has at least one test on native Windows. Every one is refused, and no file outside the root is opened.
- **SC-003**: The v0.5.0 release has 6 binary archives (2 of them Windows), each with a passing native smoke test linked from the notes.
- **SC-004**: A Windows user can install a checksum-verified `spec.exe` by following the README alone.
- **SC-005**: Linux and macOS output on all fixtures is byte-identical to v0.4.1.

## Assumptions

- **Runners:** GitHub-hosted `windows-latest` (Windows Server 2025, x64) and `windows-11-arm` (Arm64), available on 2026-11-24.
- **Dependencies:** the safety layer may use only the Go standard library; this keeps the existing dependency allowlist and the `pkg/status` standard-library-only rule. The standard library's Windows system-call support (file handles, reparse-point and file-identity queries) is assumed sufficient. If it is not, that is raised as an owner decision, not worked around silently.
- **Test links:** creating symbolic links on Windows can need Developer Mode or admin rights. CI runners allow it. Junctions can be created without privileges, so they are the primary test vehicle.
- **Packaging:** a Windows installer, package-manager publishing and code signing are out of scope (roadmap 006; Art. VII).
- **Version:** this is a minor release (v0.5.0): a new supported platform and new security-relevant I/O code. There are no CLI or JSON schema changes.
