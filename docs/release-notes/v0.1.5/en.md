## Hex Loader v0.1.5

Patch release: internal refactoring and unit tests. **No user-facing behavior changes.**

### 🛠️ Internal changes

- **Board parser refactoring.** `getAvailableBoards` split into `parseBoardListJSON` (pure parser, no `exec`) and a thin wrapper that runs `arduino-cli`. Behavior is identical to `v0.1.4`.
- **12 unit tests for the parser.** All three response formats of `arduino-cli board list --json` are covered: `{"detected_ports": [...]}`, `{"boards": [...]}`, and array `[...]`. Separately tested: empty output, invalid JSON, empty `address`, real CH340 output, and `detected_ports` precedence over `boards`. Protects against the regression fixed in `v0.1.2`.

### ⚙️ CI/CD

- `go test -v ./...` added to the `test` job.
- `overwrite: true` for release artifacts — workflow re-runs no longer fail with `already_exists`.
- `timeout-minutes` for all jobs — hang protection (runner freed in 20–30 min, not 6 hours).
- Explicit `CGO_ENABLED: 1` in `build-appimage` and `build-packages`.
- `-trimpath` in builds — reproducible binaries.
- Pinned `nfpm@v2.38.0` + binary cache.

### 📦 Artifacts

| Platform | File |
|----------|------|
| Debian / Ubuntu / Mint | `hex-loader_0.1.5_amd64.deb` |
| Fedora / RHEL / openSUSE / ALT | `hex-loader-0.1.5.x86_64.rpm` |
| Any Linux (no install) | `Hex_Loader-v0.1.5-x86_64.AppImage` |
| Linux x86_64 | `hex-loader-linux-x64` |
| Windows x86_64 | `hex-loader-windows-x64.exe` |

### ⚙️ Requirements

- `arduino-cli` in `PATH` (auto-installed for `.deb`/`.rpm`).
- Linux: user in `dialout` group.