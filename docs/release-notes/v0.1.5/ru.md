## Hex Loader v0.1.5

Патч-релиз: внутренний рефакторинг и юнит-тесты. **Функциональность приложения не менялась.**

### 🛠️ Внутренние изменения

- **Рефакторинг парсера плат.** `getAvailableBoards` разделена на `parseBoardListJSON` (чистый парсер, без `exec`) и тонкую обёртку, которая запускает `arduino-cli`. Поведение идентично `v0.1.4`.
- **12 юнит-тестов для парсера.** Покрыты все три формата ответа `arduino-cli board list --json`: `{"detected_ports": [...]}`, `{"boards": [...]}` и массив `[...]`. Отдельно проверены пустой вывод, невалидный JSON, пустой `address`, реальный вывод CH340 и приоритет `detected_ports` над `boards`.

### ⚙️ CI/CD

- В job `test` добавлен шаг `go test -v ./...`.
- `overwrite: true` для артефактов — перезапуск workflow больше не падает с `already_exists`.
- `timeout-minutes` для всех job'ов — защита от зависания.
- `CGO_ENABLED: 1` явно в `build-appimage` и `build-packages`.
- `-trimpath` в сборках — воспроизводимость.
- Закреплён `nfpm@v2.38.0` + кэш.

### 📦 Артефакты

| Платформа | Файл |
|-----------|------|
| Debian / Ubuntu / Mint | `hex-loader_0.1.5_amd64.deb` |
| Fedora / RHEL / openSUSE / ALT | `hex-loader-0.1.5.x86_64.rpm` |
| Любой Linux (без установки) | `Hex_Loader-v0.1.5-x86_64.AppImage` |
| Linux x86_64 | `hex-loader-linux-x64` |
| Windows x86_64 | `hex-loader-windows-x64.exe` |

### ⚙️ Требования

- `arduino-cli` в `PATH` (для `.deb`/`.rpm` — автоматически).
- Linux: пользователь в группе `dialout`.