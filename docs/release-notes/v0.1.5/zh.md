## Hex Loader v0.1.5

补丁版本：内部重构与单元测试。**应用功能未发生变化。**

### 🛠️ 内部变更

- **开发板解析器重构。** `getAvailableBoards` 拆分为纯函数 `parseBoardListJSON`（不调用 `exec`）和运行 `arduino-cli` 的薄封装。行为与 `v0.1.4` 完全一致。
- **解析器的 12 个单元测试。** 覆盖 `arduino-cli board list --json` 的全部三种响应格式：`{"detected_ports": [...]}`、`{"boards": [...]}` 和数组 `[...]`。另外测试了空输出、无效 JSON、空 `address`、真实 CH340 输出，以及 `detected_ports` 优先于 `boards`。

### ⚙️ CI/CD

- `test` job 新增 `go test -v ./...` 步骤。
- 发布产物 `overwrite: true` — 重跑 workflow 不再因 `already_exists` 失败。
- 所有 job 加入 `timeout-minutes`。
- `build-appimage` 与 `build-packages` 显式设置 `CGO_ENABLED: 1`。
- 构建使用 `-trimpath`。
- 固定 `nfpm@v2.38.0` 并缓存二进制。

### 📦 产物

| 平台 | 文件 |
|------|------|
| Debian / Ubuntu / Mint | `hex-loader_0.1.5_amd64.deb` |
| Fedora / RHEL / openSUSE / ALT | `hex-loader-0.1.5.x86_64.rpm` |
| 任意 Linux（免安装） | `Hex_Loader-v0.1.5-x86_64.AppImage` |
| Linux x86_64 | `hex-loader-linux-x64` |
| Windows x86_64 | `hex-loader-windows-x64.exe` |

### ⚙️ 系统要求

- `arduino-cli` 位于 `PATH`（`.deb`/`.rpm` 自动安装）。
- Linux：用户在 `dialout` 组中。