## Hex Loader v0.2.0

次要版本：界面国际化、CH340 克隆板检测、CI 加固。

### ✨ 新功能

- **界面国际化。** 提供英语（默认）、俄语、中文三种语言。语言根据系统区域设置（`LANG`/`LC_ALL`）自动选择。若区域设置无法识别，则使用英语。
- **CH340 克隆板检测。** Hex Loader 现在可以通过 `arduino-cli board list --json` 输出中的 VID/PID 检测 CH340/CH340G/CH340R USB-to-serial 芯片。
- **CH340 克隆板自动建议 FQBN。** 当检测到未识别类型的 CH340 克隆板时，Hex Loader 会自动建议 `arduino:avr:nano:cpu=atmega328old`（旧引导程序）——对应 Arduino IDE 的 *Tools → Processor → "ATmega328P (Old Bootloader)"*。
- **翻译覆盖率测试。** 新增 3 个测试：`main.go` 中的每个 `lang.L(...)` 键都必须存在于三个 JSON 文件中；JSON 键集合在各语言间必须一致；代码中未使用的孤儿键会被记录。
- **`CHANGELOG.md`**（英语，Keep a Changelog 格式）和按版本发布的说明 `docs/release-notes/<tag>/{en,ru,zh}.md`。
- **多语言 README：** `README.md`（英语，默认）、`README.ru.md`、`README.zh.md`。

### 🗑️ 移除

- **从 CI 移除 AppImage 构建。** `v0.1.4` 预构建的 AppImage 仍可在其发布页面获取。

### 🔧 更改

- **CI 加固：** 所有 job 添加 `timeout-minutes`（20–30），发布制品添加 `overwrite: true`，构建添加 `-trimpath`，固定 `nfpm@v2.38.0` 并添加二进制缓存。
- **CI：** `test` job 运行 `go test -v ./...` 以获得可读日志，push 时自动格式化代码。
- **CI：** `concurrency` 不再取消 tag 触发的运行。

### 📦 产物

| 平台 | 文件 |
|------|------|
| Debian / Ubuntu / Mint | `hex-loader_0.2.0_amd64.deb` |
| Fedora / RHEL / openSUSE / ALT | `hex-loader-0.2.0.x86_64.rpm` |
| Linux x86_64 | `hex-loader-linux-x64` |
| Windows x86_64 | `hex-loader-windows-x64.exe` |

### ⚙️ 系统要求

- `arduino-cli` 位于 `PATH`（`.deb`/`.rpm` 自动安装）。
- Linux：用户在 `dialout` 组中。

### 💡 升级说明

- 无不兼容变更。
- 若您使用 AppImage——可以保留 `v0.1.4` 的 AppImage，或切换到 `.deb`/`.rpm`/二进制文件。
- preferences 中保存的 `lastHexPath` 会被保留。
