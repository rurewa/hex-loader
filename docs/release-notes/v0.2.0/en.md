## Hex Loader v0.2.0

Minor release: UI internationalization, CH340 clone detection, CI hardening.

### ✨ Added

- **UI internationalization.** Interface available in English (default), Russian, and Chinese. Language is auto-selected from the system locale (`LANG`/`LC_ALL`). If the locale is not recognized, English is used.
- **CH340 clone detection.** Hex Loader now detects CH340/CH340G/CH340R USB-to-serial chips by VID/PID from `arduino-cli board list --json` output.
- **Auto-suggest FQBN for CH340 clones.** When a CH340 clone is detected without a recognized board type, Hex Loader automatically suggests `arduino:avr:nano:cpu=atmega328old` (Old Bootloader) — matching Arduino IDE's *Tools → Processor → "ATmega328P (Old Bootloader)"*.
- **Translation coverage tests.** 3 new tests: every `lang.L(...)` key in `main.go` must exist in all three JSON files; JSON key sets must match across languages; orphan keys (unused in code) are logged.
- **`CHANGELOG.md`** (English, Keep a Changelog format) and per-release notes in `docs/release-notes/<tag>/{en,ru,zh}.md`.
- **Multilingual README:** `README.md` (English, default), `README.ru.md`, `README.zh.md`.

### 🗑️ Removed

- **AppImage build removed from CI.** Pre-built AppImages from `v0.1.4` remain available on their release pages.

### 🔧 Changed

- **CI hardening:** `timeout-minutes` (20–30) for all jobs, `overwrite: true` for release artifacts, `-trimpath` in builds, pinned `nfpm@v2.38.0` with binary cache.
- **CI:** `test` job runs `go test -v ./...` for readable logs, auto-formats code on push.
- **CI:** `concurrency` no longer cancels tag-triggered runs.

### 📦 Artifacts

| Platform | File |
|----------|------|
| Debian / Ubuntu / Mint | `hex-loader_0.2.0_amd64.deb` |
| Fedora / RHEL / openSUSE / ALT | `hex-loader-0.2.0.x86_64.rpm` |
| Linux x86_64 | `hex-loader-linux-x64` |
| Windows x86_64 | `hex-loader-windows-x64.exe` |

### ⚙️ Requirements

- `arduino-cli` in `PATH` (auto-installed for `.deb`/`.rpm`).
- Linux: user in `dialout` group.

### 💡 Upgrade notes

- No breaking changes.
- If you used AppImage, either keep the `v0.1.4` AppImage, or switch to `.deb`/`.rpm`/binary.
- Existing `lastHexPath` in preferences is preserved.
