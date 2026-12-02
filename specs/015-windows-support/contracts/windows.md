# Contract: Windows support (v0.5.0)

- **Reads:** the same guarantees as on Linux and macOS:
  - root-confined;
  - no reparse point at any component;
  - regular files only;
  - sensitive names refused without opening (case-insensitive);
  - the existing limits;
  - files changed during a read are detected;
  - one file per identity (volume and index).
- **Path rules on every platform:** the hazards in data-model.md are refused as unsafe paths. This is a pre-1.0 behavior change, listed in the v0.5.0 notes.
- **Output:** report bytes are the same on every platform; paths use `/`. Automatic color is off on Windows (`--color=always` still works). Width comes from `COLUMNS`, else 80.
- **Assets added:** `spec_<v>_windows_amd64.zip`, `spec_<v>_windows_arm64.zip`, each in the checksums file and each smoke-tested natively. The release is not drafted unless both pass.
- **CI:** the full test suite on `windows-latest` and `windows-11-arm`. Unix-only tests skip with a stated reason.
- **Not provided:** an installer, package managers, code signing.
