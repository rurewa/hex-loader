<!-- README-I18N:START -->
[English](./README.md) | [Русский](./README.ru.md) | **中文**
<!-- README-I18N:END -->

# Hex Loader

[![CI](https://github.com/rurewa/hex-loader/actions/workflows/ci.yml/badge.svg)](https://github.com/rurewa/hex-loader/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Fyne](https://img.shields.io/badge/Fyne-2.8-blueviolet?logo=fyne&logoColor=white)](https://fyne.io/)

<p align="center">
  <img src="internal/assets/hex-loader.png" alt="Hex Loader" width="128">
</p>

**基于 Arduino CLI 的 Arduino 开发板 HEX 文件图形化上传工具**，使用 **Go** 和 **Fyne** 编写。支持 **Linux** 和 **Windows**。macOS 版本暂时停止发布——详见 [macOS 章节](#macos)。

## 🚀 功能

- 📂 通过标准文件对话框选择 HEX 文件（仅显示 `.hex`）。
- 💾 记住上次选择的文件，下次启动自动恢复。
- 🔌 自动检测已连接的开发板（即使 `arduino-cli` 未能识别）。
- 🛠️ 对未识别的开发板手动选择 `FQBN`：从列表中选择（包括 `arduino:avr:nano:cpu=atmega328old`，用于旧引导程序）或手动输入。
- 🔄 "刷新端口"按钮——无需重启程序即可重新扫描端口。
- ⬆️ 通过 `arduino-cli` 上传固件，并显示上传进度。
- 🌐 **界面支持英语（默认）、俄语、中文**——根据系统区域设置（`LANG`/`LC_ALL`）自动选择语言。
- 📋 **错误对话框中的"复制"按钮**——将完整文本复制到剪贴板。
- 🌗 自适应明暗主题——跟随操作系统外观。
- 🛡️ 权限检查：若用户不在 `dialout`/`uucp` 组中会给出提示（仅 Linux）。
- 📴 支持离线工作——使用本地已安装的内核和工具。
- 🐧 已在 ALT Linux 11 和 Ubuntu 22.04/24.04 上测试。

## 📸 截图

| 主窗口 | 选择开发板 | 选择 FQBN |
|:---:|:---:|:---:|
| ![主窗口](screenshots/1.png) | ![选择开发板](screenshots/2.png) | ![选择 FQBN](screenshots/3.png) |

| 上传中 | 上传成功 | 深色主题 |
|:---:|:---:|:---:|
| ![上传中](screenshots/4.png) | ![上传成功](screenshots/5.png) | ![深色主题](screenshots/6.png) |

## 📦 安装

从 [Releases](https://github.com/rurewa/hex-loader/releases) 下载对应文件。

### Debian / Ubuntu / Mint
```bash
sudo apt install ./hex-loader_0.2.0_amd64.deb
```

### Fedora / RHEL / openSUSE
```bash
sudo dnf install ./hex-loader-0.2.0.x86_64.rpm
```
或
```bash
sudo rpm -i ./hex-loader-0.2.0.x86_64.rpm
```

### ALT Linux
```bash
su - -c "rpm -i ./hex-loader-0.2.0.x86_64.rpm"
```

### 独立二进制文件

| 平台 | 文件 |
|------|------|
| Linux x86_64 | `hex-loader-linux-x64` |
| Windows x86_64 | `hex-loader-windows-x64.exe` |

下载后赋予执行权限（`chmod +x`）并运行。

### Windows：SmartScreen 提示

本程序未进行代码签名。首次启动时，Windows SmartScreen 可能提示"未知发布者"——这并不代表文件不安全，只是缺少受信任的数字签名。点击 **"更多信息"** → **"仍要运行"**。

**注意：** 与 `.deb`/`.rpm` 不同，Windows 二进制文件**不会自动安装 `arduino-cli`**。请单独安装（见 [系统要求](#系统要求)）并添加到 `PATH`。

### macOS

**从 `v0.1.4` 起，macOS 版本暂时停止在 Releases 中发布。** 原因是 CI 中打包 `.app` 应用包时遇到技术问题。如果你需要在 macOS 上使用 Hex Loader：

**方案 1：使用 `v0.1.3`**
[`v0.1.3`](https://github.com/rurewa/hex-loader/releases/tag/v0.1.3) 发布中包含 `hex-loader-macos-arm64`（裸二进制）。但**请注意：** 在 macOS 26（Tahoe）和 Apple Silicon M3 上存在点击处理问题——按钮可能无响应。如果你遇到此问题，请使用方案 2。

**方案 2：从源码构建**
```bash
git clone https://github.com/rurewa/hex-loader.git
cd hex-loader
go build -buildvcs=false -ldflags="-s -w" -o hexloader .
chmod +x hexloader
./hexloader
```

依赖与 [从源码构建](#从源码构建) 相同，另需通过 **Homebrew** 安装 `arduino-cli`：
```bash
# 如果未安装 Homebrew：
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# 安装 arduino-cli：
brew update && brew install arduino-cli
```

### 从源码构建

```bash
git clone https://github.com/rurewa/hex-loader.git
cd hex-loader
go build -buildvcs=false -ldflags="-s -w" -o hexloader .
./hexloader
```

需要 **Go 1.23+** 及图形界面依赖：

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

## ⚙️ 系统要求

- 已安装 **`arduino-cli`** 并可在 `PATH` 中访问。

**`arduino-cli` 的安装方式：**

| Hex Loader 安装方式 | `arduino-cli` |
|---------------------|---------------|
| `.deb`（Debian/Ubuntu） | 作为依赖自动安装 |
| `.rpm`（Fedora/RHEL/openSUSE/ALT） | 作为依赖自动安装 |
| 二进制文件 / 源码构建 | 需手动安装 |

手动安装：
- **Linux：** 从发行版仓库或 [官方安装说明](https://arduino.github.io/arduino-cli/latest/installation/)。
- **macOS：** `brew install arduino-cli`。
- **Windows：** 从 [GitHub Releases](https://github.com/arduino/arduino-cli/releases) 下载并添加到 `PATH`。

**Linux：`dialout` 组。** 用户需在 `dialout` 组（或 `uucp`）中，否则可能无法检测端口。检查：

```bash
groups | grep -E 'dialout|uucp'
```

若不在组中：
```bash
sudo usermod -a -G dialout $USER
```
之后需**注销并重新登录**。

## 🧪 验证是否可用

### 快速测试（Uno、Nano、Mega）

1. 创建测试草图 `test.ino`：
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
2. 在 **Arduino IDE** 中：*项目 → 导出已编译的二进制文件*——得到 `.hex`（约 1 KB）。
3. 启动 **Hex Loader**，选择 `.hex`，选择端口，点击 **"上传"**。板载 LED 应开始闪烁。

### 测试进度条（较大的 HEX）

要观察上传动画，需要较大的 HEX 文件。可选方案：

- **现成固件：** 例如 [Grbl for Uno](https://github.com/gnea/grbl/releases)（约 30 KB），或 ESP32/ESP8266 固件（数百 KB）。
- **自写 Mega 草图：** Arduino Mega 有 256 KB Flash，可在 `PROGMEM` 中声明大数组：
  ```cpp
  #include <avr/pgmspace.h>

  const unsigned char bigArray[100000] PROGMEM = {1};

  void setup() {}
  void loop() {}
  ```
  为 Mega 编译——得到约 100 KB 的 HEX，进度条会明显可见。

### 验证 `arduino-cli` 能否识别开发板

```bash
arduino-cli board list --json --discovery-timeout 5s
```

> **提示：** 若使用 **CH340** 芯片的克隆板（Nano 常见），`arduino-cli` 可能显示为"未知"且无 FQBN。这是正常现象——Hex Loader 会自动检测 CH340 芯片并建议 `arduino:avr:nano:cpu=atmega328old`（旧引导程序）。对于**使用旧引导程序（Old Bootloader）的 Nano**，请选择 `arduino:avr:nano:cpu=atmega328old`——此选项已在本应用的 FQBN 列表中（Arduino IDE 中为 *工具 → 处理器 → "ATmega328P (Old Bootloader)"*）。

## 🌍 俄罗斯地区 Arduino CLI 索引下载问题

官方 `downloads.arduino.cc` 服务器对来自俄罗斯的请求返回 **403 Forbidden**。解决方法：

1. **使用 VPN**——最可靠：通过 VPN 运行 `arduino-cli core update-index`，之后可离线工作。
2. **手动下载索引**——通过 VPN 下载并解压到 `~/.arduino15`：
   - [`package_index.tar.bz2`](https://downloads.arduino.cc/packages/package_index.tar.bz2)
   - [`library_index.tar.bz2`](https://downloads.arduino.cc/libraries/library_index.tar.bz2)
3. **复制 `~/.arduino15/packages/`**——从已安装内核的机器复制。复制后恢复权限：
   ```bash
   chown -R $USER:$USER ~/.arduino15/
   find ~/.arduino15/packages/ -type f -exec chmod 644 {} \;
   find ~/.arduino15/packages/ -type d -exec chmod 755 {} \;
   find ~/.arduino15/packages/ -name "avrdude" -exec chmod +x {} \;
   find ~/.arduino15/packages/ -name "*.so*" -exec chmod +x {} \;
   find ~/.arduino15/packages/ -path "*/bin/*" -exec chmod +x {} \;
   ```

## 📄 许可证

本项目基于 **MIT** 许可证发布。详见 [LICENSE](LICENSE)。

## 🙏 致谢

- [Fyne](https://fyne.io/) — 跨平台 GUI 框架。
- [Arduino CLI](https://github.com/arduino/arduino-cli) — 开发板通信与上传。
- [nFPM](https://nfpm.goreleaser.com/) — `.deb` 和 `.rpm` 打包。
- AI 助手 **DeepSeek AI** 和 **Qwen3.8-Max** — 开发协助。

有想法或发现 bug？请提交 [Issue](https://github.com/rurewa/hex-loader/issues) 或 [Pull Request](https://github.com/rurewa/hex-loader/pulls)。

## 🛠️ 路线图

### 功能
- [x] 记住上次选择的 FQBN
- [x] 嵌入应用图标
- [x] 带边框的加高 FQBN 选择框
- [x] 自适应明暗主题
- [x] 界面国际化（en、ru、zh）
- [x] Nano 旧引导程序支持（`arduino:avr:nano:cpu=atmega328old`）
- [x] 错误对话框中的"复制"按钮
- [ ] 上传进度条（可选）
- [ ] 按 VID/PID 识别 CH340 克隆板（可选）

### 分发
- [x] `.deb` 打包
- [x] `.rpm` 打包
- [x] Linux 和 Windows 二进制文件
- [-] AppImage 构建（在 v0.2.0 中从 CI 移除；v0.1.4 的 AppImage 仍可用）
- [ ] 恢复 macOS 裸二进制文件到 `release`（不含 `.app`）
- [ ] 恢复 macOS `.app` 应用包（解决打包问题后）
- [ ] 为 ALT Space 构建 Stapler 包

### 测试
- [ ] 验证 ALT Linux 10/11 上的 RPM 安装
- [ ] 在不同 Windows 版本上测试二进制文件
- [ ] 在 macOS 26（Tahoe）和 Apple Silicon M3 上测试
- [ ] 验证英语和中文区域的 i18n（真实系统上）

### 文档与 CI
- [x] `board list --json` 解析器的单元测试
- [x] 翻译覆盖率单元测试（`TestTranslationsCoverage`、`TestTranslationsConsistency`、`TestTranslationsNoOrphans`）
- [ ] `resolveVersion`、`checkUserInGroup` 的单元测试
- [x] 多语言发布说明（`docs/release-notes/<tag>/{en,ru,zh}.md`）
- [x] `CHANGELOG.md`（英语，Keep a Changelog 格式）
- [ ] 从 `CHANGELOG.md` 自动生成发布说明

---

有想法或发现 bug？请提交 [Pull Request](https://github.com/rurewa/hex-loader/pulls)。
