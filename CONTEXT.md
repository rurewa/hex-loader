# Hex Loader — Project Context

## Quick Facts
- **Repo:** https://github.com/rurewa/hex-loader
- **Local path:** `hex-loader_github`
- **Latest release:** v0.2.0 (2027-01-01)
- **Branches:** `main` (v0.2.0), `dev` (merged into main)
- **Tech:** Go 1.23+, Fyne v2.8.2, arduino-cli, GitHub Actions CI/CD
- **Platforms:** Linux, Windows (macOS suspended since v0.1.4)
- **Packaging:** .deb, .rpm, bare binaries, AppImage removed from CI in v0.2.0

## What It Does
GUI HEX file uploader for Arduino boards. Select HEX file → select port → upload via arduino-cli.

## Key Files
| File | Purpose |
|------|---------|
| `main.go` | Application entry point, UI, board detection, upload logic |
| `main_test.go` | Unit tests: parser, i18n coverage, CH340 detection |
| `.github/workflows/ci.yml` | CI/CD: test → release (linux/win) → packages (deb/rpm) → publish-notes |
| `nfpm-deb.yaml` / `nfpm-rpm.yaml` | nFPM package specs |
| `internal/assets/translations/*.json` | i18n: en.json, ru.json, zh.json |
| `docs/release-notes/v0.2.0/*.md` | Release notes (en, ru, zh) |
| `CHANGELOG.md` | Keep a Changelog format |
| `README.md` / `README.ru.md` / `README.zh.md` | Multilingual READMEs |

## Current State (as of last session)
- **v0.2.0 released** with: i18n (en/ru/zh), CH340 clone detection, auto-suggest FQBN, CI hardening, translation coverage tests
- **All docs synced** with v0.2.0 (CHANGELOG, READMEs, roadmap)
- **CI automation** for multi-language release notes (publish-notes job)
- **Last commit:** `72cfcfa` — add /finish-session command for session cleanup
- **Branch:** `main` is up to date, `dev` merged
- **Session management:** /finish-session command in `.gigacode_vsc/command/`

## CH340 Detection (v0.2.0 feature)
- Detects CH340/CH340G/CH340R by VID/PID from `arduino-cli board list --json`
- VID/PID values: `0x1a86:0x7523` (CH340), `0x1a86:0x5523` (CH340G), `0x2341:0x0036` (CH340R)
- Auto-suggests `arduino:avr:nano:cpu=atmega328old` (Old Bootloader)
- `BoardInfo.IsCH340` field, `isCH340Port()` function, 9 unit tests

## CI/CD Pipeline
1. **test** — gofmt, go vet, go test -v, smoke build (ubuntu-latest)
2. **release** — linux-x64 + windows-x64 binaries, upload to Release (needs test)
3. **build-packages** — .deb + .rpm via nFPM (needs release)
4. **publish-notes** — reads docs/release-notes/<tag>/{en,ru,zh}.md, updates GH Release body (needs build-packages)

Tag triggers all 4 jobs. Branch pushes only `test`.

## i18n Architecture
- Translation JSONs embedded via `//go:embed` in `internal/assets/assets.go`
- Language auto-selected from system locale (`LANG`/`LC_ALL`)
- All UI strings use `lang.L("key")` in main.go
- 3 languages: en (default), ru, zh
- Tests: `TestTranslationsCoverage`, `TestTranslationsConsistency`, `TestTranslationsNoOrphans`

## Roadmap (remaining items)
- [ ] Upload progress bar
- [ ] CH340 clone detection by VID/PID (optional) — NOTE: actually already done, marked [x] in docs
- [ ] Restore macOS bare binary
- [ ] Restore macOS .app bundle
- [ ] Stapler package for ALT Space
- [ ] Unit tests for `resolveVersion`, `checkUserInGroup`
- [ ] Automate release notes from CHANGELOG.md

## Common Commands
```bash
# Build
go build -ldflags="-s -w -X main.version=0.2.0" -o hexloader .

# Test
go test -v ./...

# Run
./hexloader
```

## User Info
- GitHub user: `rurewa`
- Shell: bash
- Platform: Alt Linux 11, x86_64
- Go: 1.27.5 (non-standard build)
- SSH key: `~/.ssh/id_ed25519` (added to GitHub)
