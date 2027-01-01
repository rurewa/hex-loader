<!-- README-I18N:START -->
**English** | [Русский](./README.ru.md) | [中文](./README.zh.md)
<!-- README-I18N:END -->

# Hex Loader

[![CI](https://github.com/rurewa/hex-loader/actions/workflows/ci.yml/badge.svg)](https://github.com/rurewa/hex-loader/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Fyne](https://img.shields.io/badge/Fyne-2.8-blueviolet?logo=fyne&logoColor=white)](https://fyne.io/)

<p align="center">
  <img src="internal/assets/hex-loader.png" alt="Hex Loader" width="128">
</p>

**A GUI HEX file uploader** for Arduino boards built on top of **Arduino CLI**, written in **Go** with **Fyne**. Runs on **Linux** and **Windows**. macOS support is temporarily suspended in releases — see the [macOS section](#macos).

## 🚀 Features

- 📂 Select a HEX file through the standard file dialog (filtered to `.hex`).
- 💾 Remembers the last selected file between launches.
- 🔌 Detects connected boards (even those not recognized by `arduino-cli`).
- 🛠️ Manual `FQBN` selection for unrecognized boards — from a list (including `arduino:avr:nano:cpu=atmega328old` for old bootloaders) or by typing your own.
- 🔄 "Refresh ports" button — re-checks the port list without restarting the app.
- ⬆️ Uploads firmware via `arduino-cli` with progress indication.
- 🌐 **UI in English (default), Russian, and Chinese** — language is auto-selected from the system locale (`LANG`/`LC_ALL`).
- 📋 **"Copy" button in error dialogs** — copies the full text into the clipboard.
- 🌗 Adaptive light/dark theme — follows your OS appearance.
- 🛡️ Permission check: warns if the user is not in the `dialout`/`uucp` group (Linux only).
- 📴 Works offline — uses locally installed cores and tools.
- 🐧 Tested on ALT Linux 11 and Ubuntu 22.04/24.04.

## 📸 Screenshots

| Main window | Board selection | FQBN selection |
|:---:|:---:|:---:|
| ![Main window](screenshots/1.png) | ![Board selection](screenshots/2.png) | ![FQBN selection](screenshots/3.png) |

| Uploading | Success | Dark theme |
|:---:|:---:|:---:|
| ![Uploading](screenshots/4.png) | ![Success](screenshots/5.png) | ![Dark theme](screenshots/6.png) |

## 📦 Installation

Download the appropriate file from [Releases](https://github.com/rurewa/hex-loader/releases).

### Debian / Ubuntu / Mint
```bash
sudo apt install ./hex-loader_0.2.0_amd64.deb
```

### Fedora / RHEL / openSUSE
```bash
sudo dnf install ./hex-loader-0.2.0.x86_64.rpm
```
or
```bash
sudo rpm -i ./hex-loader-0.2.0.x86_64.rpm
```

### ALT Linux
```bash
su - -c "rpm -i ./hex-loader-0.2.0.x86_64.rpm"
```

### Standalone binaries

| Platform | File |
|----------|------|
| Linux x86_64 | `hex-loader-linux-x64` |
| Windows x86_64 | `hex-loader-windows-x64.exe` |

After downloading, make the file executable (`chmod +x`) and run it.

### Windows: SmartScreen warning

The application is distributed without a code signature. On first launch, Windows SmartScreen may show an "Unknown publisher" warning — this does not mean the file is unsafe, it simply lacks a trusted digital signature. Click **"More info"** → **"Run anyway"**.

**Important:** unlike `.deb`/`.rpm`, the Windows binary **does not install `arduino-cli` automatically**. Install it separately (see [Requirements](#-requirements)) and add it to `PATH`.

### macOS

**macOS builds are temporarily suspended in releases**, starting with `v0.1.4`. This is due to technical issues with packaging the `.app` bundle in CI. If you need Hex Loader on macOS:

**Option 1: use `v0.1.3`**
The [`v0.1.3`](https://github.com/rurewa/hex-loader/releases/tag/v0.1.3) release includes `hex-loader-macos-arm64` (a bare binary). However, **note:** on macOS 26 (Tahoe) and Apple Silicon M3, click handling issues have been observed — buttons may not respond. If this is your case, use Option 2.

**Option 2: build from source**
```bash
git clone https://github.com/rurewa/hex-loader.git
cd hex-loader
go build -buildvcs=false -ldflags="-s -w" -o hexloader .
chmod +x hexloader
./hexloader
```

Requirements are the same as in [Building from source](#building-from-source), plus `arduino-cli` via **Homebrew**:
```bash
# If Homebrew is not installed:
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Install arduino-cli:
brew update && brew install arduino-cli
```

### Building from source

```bash
git clone https://github.com/rurewa/hex-loader.git
cd hex-loader
go build -buildvcs=false -ldflags="-s -w" -o hexloader .
./hexloader
```

Requires **Go 1.23+** and GUI dependencies:

```bash
# ALT Linux
su - -c "apt-get update && apt-get install -y gcc-c++ golang libXcursor-devel libX11-devel libGL-devel \
  libXrender-devel libXfixes-devel libXi-devel libXinerama-devel \
  libXrandr-devel libwayland-egl-devel libXxf86vm-devel \
  libxkbcommon-devel libwayland-cursor-devel"

# Ubuntu / Debian
sudo apt install build-essential golang libgl1-mesa-dev libegl1-mesa-dev \
  xorg-dev libwayland-dev libxkbcommon-dev wayland-protocols
```

## ⚙️ Requirements

- **`arduino-cli`** installed and available in `PATH`.

**How `arduino-cli` is installed:**

| Hex Loader installation method | `arduino-cli` |
|--------------------------------|---------------|
| `.deb` (Debian/Ubuntu) | Installed automatically as a dependency |
| `.rpm` (Fedora/RHEL/openSUSE/ALT) | Installed automatically as a dependency |
| Binaries / build from source | Install manually |

Manual installation:
- **Linux:** from your distro repository or the [official instructions](https://arduino.github.io/arduino-cli/latest/installation/).
- **macOS:** `brew install arduino-cli`.
- **Windows:** download from [GitHub Releases](https://github.com/arduino/arduino-cli/releases) and add to `PATH`.

**Linux: `dialout` group.** The user must be in the `dialout` group (or `uucp`), otherwise ports may not be detected. Check:

```bash
groups | grep -E 'dialout|uucp'
```

If the group is missing:
```bash
sudo usermod -a -G dialout $USER
```
After that, you need to **log out and log back in**.

## 🧪 Verifying it works

### Quick test (Uno, Nano, Mega)

1. Create a test sketch `test.ino`:
   ```cpp
   void setup() {
     pinMode(LED_BUILTIN, OUTPUT);
   }

   void loop() {
     digitalWrite(LED_BUILTIN, HIGH);
     delay(500);
     digitalWrite(LED_BUILTIN, LOW);
     delay(500);
   }
   ```
2. In **Arduino IDE**: *Sketch → Export Compiled Binary* — you'll get a `.hex` (around 1 KB).
3. Launch **Hex Loader**, select the `.hex`, choose the port, click **Upload**. The onboard LED should start blinking.

### Testing the progress bar (large HEX)

To see the upload animation, you need a larger HEX. Options:

- **Ready-made firmware:** for example, [Grbl for Uno](https://github.com/gnea/grbl/releases) (~30 KB), or firmware for ESP32/ESP8266 (hundreds of KB).
- **Your own sketch for Mega:** Arduino Mega has 256 KB of Flash, so you can declare a large array in `PROGMEM`:
  ```cpp
  #include <avr/pgmspace.h>

  const unsigned char bigArray[100000] PROGMEM = {1};

  void setup() {}
  void loop() {}
  ```
  Build for Mega — you'll get a ~100 KB HEX, and the progress bar will be visible.

### Verify that `arduino-cli` sees the board

```bash
arduino-cli board list --json --discovery-timeout 5s
```

> **Note:** if you have a clone with a **CH340** chip (common for Nano), `arduino-cli` may report the board as "Unknown" without an FQBN. This is normal — Hex Loader will auto-detect the CH340 chip and suggest `arduino:avr:nano:cpu=atmega328old` (Old Bootloader) automatically. For **Nano with old bootloader (Old Bootloader)**, select `arduino:avr:nano:cpu=atmega328old` — it's already in the app's FQBN list (in Arduino IDE: *Tools → Processor → "ATmega328P (Old Bootloader)"*).

## 🌍 Arduino CLI index download issue in Russia

The official `downloads.arduino.cc` servers return **403 Forbidden** for requests from Russia. Workarounds:

1. **VPN** — the most reliable option: run `arduino-cli core update-index` over VPN, then work offline.
2. **Manual index download** — download over VPN and unpack into `~/.arduino15`:
   - [`package_index.tar.bz2`](https://downloads.arduino.cc/packages/package_index.tar.bz2)
   - [`library_index.tar.bz2`](https://downloads.arduino.cc/libraries/library_index.tar.bz2)
3. **Copy `~/.arduino15/packages/`** from a machine where the cores are already installed. After copying, restore permissions:
   ```bash
   chown -R $USER:$USER ~/.arduino15/
   find ~/.arduino15/packages/ -type f -exec chmod 644 {} \;
   find ~/.arduino15/packages/ -type d -exec chmod 755 {} \;
   find ~/.arduino15/packages/ -name "avrdude" -exec chmod +x {} \;
   find ~/.arduino15/packages/ -name "*.so*" -exec chmod +x {} \;
   find ~/.arduino15/packages/ -path "*/bin/*" -exec chmod +x {} \;
   ```

## 📄 License

This project is distributed under the **MIT** license. See [LICENSE](LICENSE).

## 🙏 Acknowledgments

- [Fyne](https://fyne.io/) — cross-platform GUI framework.
- [Arduino CLI](https://github.com/arduino/arduino-cli) — board communication and upload.
- [nFPM](https://nfpm.goreleaser.com/) — `.deb` and `.rpm` packaging.
- AI assistants **DeepSeek AI** and **Qwen3.8-Max** — development assistance.

Have an idea or found a bug? Open an [Issue](https://github.com/rurewa/hex-loader/issues) or submit a [Pull Request](https://github.com/rurewa/hex-loader/pulls).

## 🛠️ Roadmap

### Features
- [x] Remember the last selected FQBN
- [x] Embedded application icon
- [x] Enlarged FQBN selection field with a border
- [x] Adaptive light/dark theme
- [x] UI internationalization (en, ru, zh)
- [x] Old Bootloader for Nano (`arduino:avr:nano:cpu=atmega328old`)
- [x] "Copy" button in error dialogs
- [ ] Upload progress bar (optional)
- [ ] Detect CH340 clones by VID/PID (optional)

### Distribution
- [x] `.deb` packaging
- [x] `.rpm` packaging
- [x] Binaries for Linux and Windows
- [-] AppImage build (removed from CI in v0.2.0; pre-built v0.1.4 still available)
- [ ] Restore macOS bare binary in `release` (without `.app`)
- [ ] Restore `.app` bundle for macOS (after resolving packaging issues)
- [ ] Build a Stapler package for ALT Space

### Testing
- [ ] Verify RPM installation on ALT Linux 10/11
- [ ] Test the binary on various Windows versions
- [ ] Test on macOS 26 (Tahoe) and Apple Silicon M3
- [ ] Verify i18n in English and Chinese locales (on real systems)

### Documentation and CI
- [x] Unit tests for the `board list --json` parser
- [x] Unit tests for translation coverage (`TestTranslationsCoverage`, `TestTranslationsConsistency`, `TestTranslationsNoOrphans`)
- [ ] Unit tests for `resolveVersion`, `checkUserInGroup`
- [x] Multilingual release notes (`docs/release-notes/<tag>/{en,ru,zh}.md`)
- [x] `CHANGELOG.md` (English, Keep a Changelog)
- [ ] Automate release notes from `CHANGELOG.md`

---

Have an idea or found a bug? Send a Pull Request.
