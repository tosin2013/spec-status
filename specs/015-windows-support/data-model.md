# Data model: Windows support

| Platform | Archive | Runner | Platform assert |
|---|---|---|---|
| windows/amd64 | spec_<v>_windows_amd64.zip (spec.exe) | windows-latest | go env `windows amd64`; OSArchitecture `X64` |
| windows/arm64 | spec_<v>_windows_arm64.zip (spec.exe) | windows-11-arm | go env `windows arm64`; OSArchitecture `Arm64` |

Path hazard (refused on every platform, `CodeUnsafe`):

| Form | Example |
|---|---|
| ADS or drive colon | `tasks.md:hidden`, `c:x` |
| Reserved device name | `CON`, `nul.md`, `com1.txt`, `LPT¹` |
| Trailing dot or space | `specs.`, `tasks.md ` |
| 8.3 alias | `SPECS~1`, `SECRET~1.JSO` |
| Reparse point (Windows) | symlink, junction, mount point, at any component |

File identity on Windows: `volumeSerial:fileIndexHigh:fileIndexLow` from `GetFileInformationByHandle`. The device is `volumeSerial`.
