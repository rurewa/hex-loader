Ниже — все файлы целиком: исправленный `README.ru.md`, полные `README.md` и `README.zh.md`, обновлённый `CHANGELOG.md` и три файла `docs/release-notes/v0.2.0/`.

## ✏️ Что изменилось в `README.ru.md`

1. Убрана секция **AppImage** (установка, `libfuse2`, `--appimage-integrate`) и упоминание в таблицах и Благодарностях.
2. Версии `0.1.4` → `0.2.0` везде.
3. В «Возможности» добавлены **i18n** и **кнопка «📋 Copy»**; в FQBN — упоминание **old bootloader**.
4. В «Как проверить работу» добавлено примечание про **Nano со старым загрузчиком**.
5. Таблица «Как ставится `arduino-cli`» — убрана строка AppImage.
6. Roadmap: i18n `[x]`, AppImage `[-]` (removed), убран `Publish to AppImageHub`.
7. Удалён дубль «У вас есть идея или вы нашли ошибку?» в конце.
8. `appimagetool` убран из Благодарностей.

---

## 📄 `README.ru.md`

```markdown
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

**GUI-загрузчик HEX-файлов** для плат Arduino на базе **Arduino CLI**, написанный на **Go** с использованием **Fyne**. Работает в **Linux** и **Windows**. Поддержка macOS временно приостановлена в релизах — см. [раздел про macOS](#macos).

## 🚀 Возможности

- 📂 Выбор HEX-файла через стандартный диалог (фильтр `.hex`).
- 💾 Сохранение последнего выбранного файла между запусками.
- 🔌 Обнаружение подключённых плат (даже не распознанных `arduino-cli`).
- 🛠️ Ручной выбор `FQBN` для нераспознанных плат: из списка (включая `arduino:avr:nano:cpu=atmega328old` — old bootloader) или вводом своего.
- 🔄 Кнопка «Обновить порты» — перепроверяет список без перезапуска приложения.
- ⬆️ Загрузка прошивки через `arduino-cli` с индикацией процесса.
- 🌐 **Интерфейс на английском (по умолчанию), русском и китайском** — язык выбирается автоматически по локали ОС (`LANG`/`LC_ALL`).
- 📋 **Кнопка «Копировать» в диалогах ошибок** — копирует полный текст в буфер обмена.
- 🌗 Адаптивная светлая/тёмная тема — подстраивается под оформление ОС.
- 🛡️ Проверка прав: предупреждает, если пользователь не в группе `dialout`/`uucp` (только Linux).
- 📴 Работает офлайн — использует локально установленные ядра и инструменты.
- 🐧 Проверено на ALT Linux 11 и Ubuntu 22.04/24.04.

## 📸 Скриншоты

| Главное окно | Выбор платы | Выбор FQBN |
|:---:|:---:|:---:|
| ![Главное окно](screenshots/1.png) | ![Выбор платы](screenshots/2.png) | ![Выбор FQBN](screenshots/3.png) |

| Загрузка | Успех | Тёмная тема |
|:---:|:---:|:---:|
| ![Загрузка](screenshots/4.png) | ![Успех](screenshots/5.png) | ![Тёмная тема](screenshots/6.png) |

## 📦 Установка

Скачайте нужный файл из [Releases](https://github.com/rurewa/hex-loader/releases).

### Debian / Ubuntu / Mint
```bash
sudo apt install ./hex-loader_0.2.0_amd64.deb
```

### Fedora / RHEL / openSUSE
```bash
sudo dnf install ./hex-loader-0.2.0.x86_64.rpm
```
или
```bash
sudo rpm -i ./hex-loader-0.2.0.x86_64.rpm
```

### ALT Linux
```bash
su - -c "rpm -i ./hex-loader-0.2.0.x86_64.rpm"
```

### Бинарники

| Платформа | Файл |
|-----------|------|
| Linux x86_64 | `hex-loader-linux-x64` |
| Windows x86_64 | `hex-loader-windows-x64.exe` |

После скачивания сделайте файл исполняемым (`chmod +x`) и запустите.

### Windows: предупреждение SmartScreen

Приложение распространяется без цифровой подписи. При первом запуске Windows SmartScreen может показать предупреждение «Неизвестный издатель» — это не означает, что файл опасен, просто у него нет доверенной цифровой подписи. Нажмите **«Подробнее»** → **«Выполнить в любом случае»**.

**Важно:** в отличие от `.deb`/`.rpm`, бинарник для Windows **не устанавливает `arduino-cli` автоматически**. Установите его отдельно (см. [Требования](#-требования)) и добавьте в `PATH`.

### macOS

**Сборка macOS временно приостановлена в релизах**, начиная с `v0.1.4`. Это связано с техническими проблемами при упаковке `.app`-бандла в CI. Если вам нужен Hex Loader на macOS:

**Вариант 1: использовать `v0.1.3`**
В релизе [`v0.1.3`](https://github.com/rurewa/hex-loader/releases/tag/v0.1.3) есть `hex-loader-macos-arm64` (bare-бинарник). Но **учтите:** на macOS 26 (Tahoe) и Apple Silicon M3 были замечены проблемы с обработкой кликов — кнопки могут не реагировать. Если это ваш случай, используйте вариант 2.

**Вариант 2: собрать из исходников**
```bash
git clone https://github.com/rurewa/hex-loader.git
cd hex-loader
go build -buildvcs=false -ldflags="-s -w" -o hexloader .
chmod +x hexloader
./hexloader
```

Требования те же, что в разделе [Сборка из исходников](#сборка-из-исходников), плюс `arduino-cli` через **Homebrew**:
```bash
# Если Homebrew не установлен:
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Установка arduino-cli:
brew update && brew install arduino-cli
```

### Сборка из исходников

```bash
git clone https://github.com/rurewa/hex-loader.git
cd hex-loader
go build -buildvcs=false -ldflags="-s -w" -o hexloader .
./hexloader
```

Требуются **Go 1.23+** и GUI-зависимости:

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

## ⚙️ Требования

- **`arduino-cli`** установлен и доступен в `PATH`.

**Как ставится `arduino-cli`:**

| Способ установки Hex Loader | `arduino-cli` |
|-----------------------------|---------------|
| `.deb` (Debian/Ubuntu) | Устанавливается автоматически как зависимость |
| `.rpm` (Fedora/RHEL/openSUSE/ALT) | Устанавливается автоматически как зависимость |
| Бинарники / сборка из исходников | Установить вручную |

Ручная установка:
- **Linux:** из репозитория дистрибутива или [официальной инструкции](https://arduino.github.io/arduino-cli/latest/installation/).
- **macOS:** `brew install arduino-cli`.
- **Windows:** скачать с [GitHub Releases](https://github.com/arduino/arduino-cli/releases) и добавить в `PATH`.

**Linux: группа `dialout`.** Пользователь должен быть в группе `dialout` (или `uucp`), иначе порты могут не определяться. Проверить:

```bash
groups | grep -E 'dialout|uucp'
```

Если группы нет:
```bash
sudo usermod -a -G dialout $USER
```
После этого нужно **выйти и зайти заново**.

## 🧪 Как проверить работу

### Быстрая проверка (Uno, Nano, Mega)

1. Создайте тестовый скетч `test.ino`:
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
2. В **Arduino IDE**: *Скетч → Экспортировать скомпилированный бинарный файл* — получите `.hex` (около 1 КБ).
3. Запустите **Hex Loader**, выберите `.hex`, выберите порт, нажмите «Загрузить». Светодиод на плате должен замигать.

### Проверка прогресс-бара (большой HEX)

Для проверки анимации загрузки нужен HEX побольше. Варианты:

- **Готовая прошивка:** например, [Grbl для Uno](https://github.com/gnea/grbl/releases) (~30 КБ) или прошивка для ESP32/ESP8266 (сотни КБ).
- **Свой скетч для Mega:** у Arduino Mega 256 КБ Flash, можно объявить большой массив в `PROGMEM`:
  ```cpp
  #include <avr/pgmspace.h>

  const unsigned char bigArray[100000] PROGMEM = {1};

  void setup() {}
  void loop() {}
  ```
  Соберите для Mega — получите HEX ~100 КБ, прогресс-бар будет заметен.

### Проверить, что `arduino-cli` видит плату

```bash
arduino-cli board list --json --discovery-timeout 5s
```

> **Примечание:** если у вас клон на чипе **CH340** (частый случай для Nano), `arduino-cli` может показать плату как «Неизвестный» без FQBN. Это нормально — Hex Loader предложит выбрать FQBN вручную. Для **Nano со старым загрузчиком (Old Bootloader)** выбирайте `arduino:avr:nano:cpu=atmega328old` — этот вариант уже есть в списке приложения (в Arduino IDE это *Tools → Processor → "ATmega328P (Old Bootloader)"*).

## 🌍 Проблема с загрузкой индексов Arduino CLI в РФ

Официальные серверы `downloads.arduino.cc` возвращают **403 Forbidden** для запросов из РФ. Варианты решения:

1. **VPN** — самый надёжный способ: запустите `arduino-cli core update-index` через VPN, затем работайте офлайн.
2. **Ручная загрузка индексов** — скачайте с VPN и распакуйте в `~/.arduino15`:
   - [`package_index.tar.bz2`](https://downloads.arduino.cc/packages/package_index.tar.bz2)
   - [`library_index.tar.bz2`](https://downloads.arduino.cc/libraries/library_index.tar.bz2)
3. **Перенос `~/.arduino15/packages/`** с машины, где ядра уже установлены. После переноса восстановите права:
   ```bash
   chown -R $USER:$USER ~/.arduino15/
   find ~/.arduino15/packages/ -type f -exec chmod 644 {} \;
   find ~/.arduino15/packages/ -type d -exec chmod 755 {} \;
   find ~/.arduino15/packages/ -name "avrdude" -exec chmod +x {} \;
   find ~/.arduino15/packages/ -name "*.so*" -exec chmod +x {} \;
   find ~/.arduino15/packages/ -path "*/bin/*" -exec chmod +x {} \;
   ```

## 📄 Лицензия

Проект распространяется под лицензией **MIT**. См. [LICENSE](LICENSE).

## 🙏 Благодарности

- [Fyne](https://fyne.io/) — кроссплатформенный GUI-фреймворк.
- [Arduino CLI](https://github.com/arduino/arduino-cli) — работа с платами и загрузка.
- [nFPM](https://nfpm.goreleaser.com/) — сборка `.deb` и `.rpm`.
- AI-ассистенты **DeepSeek AI** и **Qwen3.8-Max** — помощь в разработке.

Есть идеи или нашли баг? Создавайте [Issue](https://github.com/rurewa/hex-loader/issues) или присылайте [Pull Request](https://github.com/rurewa/hex-loader/pulls).

## 🛠️ Планы

### Функциональность
- [x] Сохранение последнего выбранного FQBN
- [x] Встроенная иконка в окне приложения
- [x] Расширенное поле выбора FQBN с контуром
- [x] Адаптивная светлая/тёмная тема
- [x] Интернационализация интерфейса (en, ru, zh)
- [x] Old Bootloader для Nano (`arduino:avr:nano:cpu=atmega328old`)
- [x] Кнопка «Копировать» в диалогах ошибок
- [ ] Прогресс-бар загрузки (опционально)
- [ ] Определение CH340-клонов по VID/PID (опционально)

### Дистрибуция
- [x] Упаковка в `.deb`
- [x] Упаковка в `.rpm`
- [x] Бинарники для Linux и Windows
- [-] Сборка AppImage (убрана из CI в v0.2.0; готовые v0.1.4 остаются доступны)
- [ ] Возврат bare-бинарника macOS в `release` (без `.app`)
- [ ] Возврат `.app` для macOS (после решения проблем с упаковкой)
- [ ] Сборка пакета Stapler для ALT Space

### Тестирование
- [ ] Проверка установки RPM в ALT Linux 10/11
- [ ] Тестирование бинарника на разных версиях Windows
- [ ] Тестирование на macOS 26 (Tahoe) и Apple Silicon M3
- [ ] Проверка i18n в английской и китайской локалях (на реальных системах)

### Документация и CI
- [x] Юнит-тесты для парсера `board list --json`
- [x] Юнит-тесты для покрытия переводов (`TestTranslationsCoverage`, `TestTranslationsConsistency`, `TestTranslationsNoOrphans`)
- [ ] Юнит-тесты для `resolveVersion`, `checkUserInGroup`
- [x] Многоязычные описания релизов (`docs/release-notes/<tag>/{en,ru,zh}.md`)
- [x] `CHANGELOG.md` (English, Keep a Changelog)
- [ ] Автоматизация описаний релизов из `CHANGELOG.md`
```

---

## 📄 `README.md` (English)

```markdown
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

> **Note:** if you have a clone with a **CH340** chip (common for Nano), `arduino-cli` may report the board as "Unknown" without an FQBN. This is normal — Hex Loader will prompt you to select the FQBN manually. For **Nano with old bootloader (Old Bootloader)**, select `arduino:avr:nano:cpu=atmega328old` — it's already in the app's FQBN list (in Arduino IDE: *Tools → Processor → "ATmega328P (Old Bootloader)"*).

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
```

---

## 📄 `README.zh.md` (简体中文)

```markdown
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

> **提示：** 若使用 **CH340** 芯片的克隆板（Nano 常见），`arduino-cli` 可能显示为"未知"且无 FQBN。这是正常现象——Hex Loader 会提示手动选择 FQBN。对于**使用旧引导程序（Old Bootloader）的 Nano**，请选择 `arduino:avr:nano:cpu=atmega328old`——此选项已在本应用的 FQBN 列表中（Arduino IDE 中为 *工具 → 处理器 → "ATmega328P (Old Bootloader)"*）。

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
```

---

## 📄 `CHANGELOG.md`

```markdown
# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.2.0] - 2026-12-17

Minor release: UI internationalization, Old Bootloader support for Nano, "Copy" button in error dialogs, AppImage removed from CI.

### Added
- **UI internationalization**: English (default), Russian, and Chinese. Language is auto-selected from the system locale (`LANG`/`LC_ALL`); unrecognized locales fall back to English. Translations live in `internal/assets/translations/{en,ru,zh}.json` and are embedded via `//go:embed`.
- **Old Bootloader option for Nano**: FQBN `arduino:avr:nano:cpu=atmega328old` is now in the FQBN selection list. Matches Arduino IDE's *Tools → Processor → "ATmega328P (Old Bootloader)"*.
- **"📋 Copy" button in all error and info dialogs**: copies the full message into the clipboard.
- **Translation coverage tests**: `TestTranslationsCoverage`, `TestTranslationsConsistency`, `TestTranslationsNoOrphans` — verify every `lang.L(...)` key exists in all three JSON files, that key sets are consistent across languages, and log orphan keys.
- **`CHANGELOG.md`** (English, Keep a Changelog format) and per-release notes in `docs/release-notes/<tag>/{en,ru,zh}.md`.
- **Multilingual README**: `README.md` (English, default), `README.ru.md`, `README.zh.md`.

### Changed
- **CI**: `test` job now runs `go test -v ./...` for readable logs.
- **CI**: added `timeout-minutes` (20–30) to all jobs.
- **CI**: added `overwrite: true` to `release` uploads (so re-runs don't fail with `already_exists`).
- **CI**: `CGO_ENABLED: 1` explicitly in `build-appimage` and `build-packages`.
- **CI**: `-trimpath` in builds.
- **CI**: pinned `nfpm@v2.38.0` + binary cache.
- **CI**: `concurrency` no longer cancels tag-triggered runs.
- **README**: updated for v0.2.0 (removed AppImage, added i18n, Old Bootloader, Copy button).

### Removed
- **AppImage build removed from CI**. Pre-built AppImages from `v0.1.4` remain available on their release pages.
- `appimagetool` dependency removed from the build pipeline.

## [0.1.5] - 2026-12-14

Patch release: internal refactoring and unit tests. No user-facing behavior changes.

### Added
- Unit tests for the `arduino-cli board list --json` parser (12 tests): all three response formats (`detected_ports`, `boards`, array), empty output, invalid JSON, empty `address`, real CH340 output, `detected_ports` precedence over `boards`.

### Changed
- `getAvailableBoards` split into pure `parseBoardListJSON` and a thin `exec` wrapper. Application behavior is unchanged.

## [0.1.4] - 2026-11-25

### Added
- AppImage in GitHub Releases.
- Multilingual README: English (`README.md`), Russian (`README.ru.md`), Chinese (`README.zh.md`).

### Changed
- CI: `concurrency` no longer cancels tag-triggered runs (`cancel-in-progress: ${{ !startsWith(github.ref, 'refs/tags/') }}`).

### Removed
- macOS build temporarily removed from CI (issues with `.app` packaging and click handling on macOS 26 / Apple Silicon M3).

## [0.1.3] - 2026-11-20

### Added
- `.deb` and `.rpm` packaging via [nFPM](https://nfpm.goreleaser.com/).

### Fixed
- CI: `nfpm package -t` paths now point to a file, not a directory (`Open dist/: is a directory` error).
- CI: `nfpm-deb.yaml` and `nfpm-rpm.yaml` added to the repository.

## [0.1.2] - 2026-11-17

### Fixed
- **Critical:** restored board detection. Parser supports `{"detected_ports": [...]}`, `{"boards": [...]}`, and array `[...]` formats. Boards were not detected in `v0.1.0`–`v0.1.1` due to incorrect JSON structure.
- macOS: removed false `dialout` group warning — permission check is now Linux-only.
- "Select FQBN" dialog: removed invisible clickable artifact under the "OK" button (`NewCustomWithoutButtons`), reduced height, Enter closes the dialog.
- Title and version centered and readable in light theme (`widget.RichText` instead of `canvas.Text`).

### Added
- "🔄 Refresh ports" button — re-checks the port list without restarting the app.

### Changed
- Timeouts for all `arduino-cli` calls: `board list`/`core list` — 15 s, `upload` — 120 s.
- Cancel upload on window close via `context`.
- Double-click protection for "Upload".
- HEX file existence check before upload.
- FQBN validation (`vendor:architecture:board`).
- Error handling for `arduino-cli core list` (was ignored before).

## [0.1.1] - 2026-11-10

### Fixed
- Added `arduino-cli` dependency to `.deb` and `.rpm` packages. Package manager now checks CLI presence during installation.

## [0.1.0] - 2026-11-04

### Added
- Adaptive light/dark theme (background, text, button borders).
- Embedded app icon via `//go:embed`.
- Version display under the title (`-X main.version=...`).
- Custom buttons with border and larger font.
- Enlarged FQBN selection field with a border.
- Last selected HEX file persistence.
- First AppImage build (manual, via `appimagetool`).

### Changed
- Fyne theme: removed dialog shadow.

## [0.0.2] - 2026-10-20

### Added
- AppImage build instructions in README.

### Fixed
- Minor README and CI fixes.

## [0.0.1] - 2026-10-15

### Added
- First working prototype: select HEX, select port, upload via `arduino-cli`.
- Fyne GUI, Linux build.
- GitHub Actions CI (gofmt, go vet, smoke-build).

[Unreleased]: https://github.com/rurewa/hex-loader/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/rurewa/hex-loader/compare/v0.1.5...v0.2.0
[0.1.5]: https://github.com/rurewa/hex-loader/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/rurewa/hex-loader/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/rurewa/hex-loader/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/rurewa/hex-loader/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/rurewa/hex-loader/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/rurewa/hex-loader/compare/v0.0.2...v0.1.0
[0.0.2]: https://github.com/rurewa/hex-loader/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/rurewa/hex-loader/releases/tag/v0.0.1
```

---

## 📄 `docs/release-notes/v0.2.0/en.md`

```markdown
## Hex Loader v0.2.0

Minor release: UI internationalization, Old Bootloader support for Nano, "Copy" button in error dialogs, AppImage removed from CI.

### ✨ New

- **UI internationalization.** Interface available in English (default), Russian, and Chinese. Language is auto-selected from the system locale (`LANG`/`LC_ALL`). If the locale is not recognized, English is used.
- **Old Bootloader option for Nano.** For noname Nano clones with CH340 (which use the old bootloader), select `arduino:avr:nano:cpu=atmega328old` in the FQBN dialog. This matches Arduino IDE's *Tools → Processor → "ATmega328P (Old Bootloader)"*. The plain `arduino:avr:nano` (new Optiboot) still works for genuine boards.
- **"📋 Copy" button in error dialogs.** Every error and info dialog now has a Copy button that puts the full message into the clipboard — useful for sharing logs.
- **Translation coverage tests.** 3 new tests: every `lang.L(...)` key in `main.go` must exist in all three JSON files; JSON key sets must match across languages; orphan keys (unused in code) are logged.

### 🗑️ Removed

- **AppImage build removed from CI.** Pre-built AppImages from `v0.1.4` remain available on their release pages.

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
```

## 📄 `docs/release-notes/v0.2.0/ru.md`

```markdown
## Hex Loader v0.2.0

Минорный релиз: интернационализация интерфейса, поддержка Old Bootloader для Nano, кнопка «Копировать» в диалогах ошибок, удаление AppImage из CI.

### ✨ Новое

- **Интернационализация интерфейса.** Доступны английский (по умолчанию), русский и китайский языки. Язык выбирается автоматически по локали ОС (`LANG`/`LC_ALL`). Если локаль не распознана — используется английский.
- **Old Bootloader для Nano.** Для noname-клонов Nano с CH340 (со старым загрузчиком) выбирайте `arduino:avr:nano:cpu=atmega328old` в диалоге FQBN. В Arduino IDE это *Tools → Processor → "ATmega328P (Old Bootloader)"*. Обычный `arduino:avr:nano` (новый Optiboot) продолжает работать для оригинальных плат.
- **Кнопка «📋 Copy» в диалогах ошибок.** В каждом диалоге ошибки и информации появилась кнопка «Копировать», которая помещает полный текст в буфер обмена — удобно для отчётов о багах.
- **Тесты покрытия переводов.** 3 новых теста: каждый ключ `lang.L(...)` из `main.go` должен быть во всех трёх JSON-файлах; наборы ключей в JSON должны совпадать между языками; ключи-сироты (не используемые в коде) логируются.

### 🗑️ Удалено

- **AppImage убран из CI.** Готовые AppImage из `v0.1.4` остаются доступны на своих страницах релизов.

### 📦 Артефакты

| Платформа | Файл |
|-----------|------|
| Debian / Ubuntu / Mint | `hex-loader_0.2.0_amd64.deb` |
| Fedora / RHEL / openSUSE / ALT | `hex-loader-0.2.0.x86_64.rpm` |
| Linux x86_64 | `hex-loader-linux-x64` |
| Windows x86_64 | `hex-loader-windows-x64.exe` |

### ⚙️ Требования

- `arduino-cli` в `PATH` (для `.deb`/`.rpm` — автоматически).
- Linux: пользователь в группе `dialout`.

### 💡 Заметки об обновлении

- Обратно несовместимых изменений нет.
- Если вы использовали AppImage — либо оставьте `v0.1.4`, либо переходите на `.deb`/`.rpm`/бинарник.
- Сохранённый `lastHexPath` в preferences сохраняется.
```

## 📄 `docs/release-notes/v0.2.0/zh.md`

```markdown
## Hex Loader v0.2.0

次要版本：界面国际化、Nano 旧引导程序支持、错误对话框"复制"按钮、从 CI 移除 AppImage。

### ✨ 新功能

- **界面国际化。** 提供英语（默认）、俄语、中文三种语言。语言根据系统区域设置（`LANG`/`LC_ALL`）自动选择。若区域设置无法识别，则使用英语。
- **Nano 旧引导程序支持。** 对于使用 CH340 的 noname Nano 克隆板（使用旧引导程序），请在 FQBN 对话框中选择 `arduino:avr:nano:cpu=atmega328old`。这对应 Arduino IDE 中的 *工具 → 处理器 → "ATmega328P (Old Bootloader)"*。原装板继续使用 `arduino:avr:nano`（新 Optiboot）即可。
- **错误对话框中的"📋 复制"按钮。** 每个错误和信息对话框都新增了"复制"按钮，可将完整文本复制到剪贴板——便于分享日志。
- **翻译覆盖率测试。** 新增 3 个测试：`main.go` 中的每个 `lang.L(...)` 键都必须存在于三个 JSON 文件中；JSON 键集合在各语言间必须一致；代码中未使用的孤儿键会被记录。

### 🗑️ 移除

- **从 CI 移除 AppImage 构建。** `v0.1.4` 预构建的 AppImage 仍可在其发布页面获取。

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
```

---

## ⚠️ Не забудьте про JSON-ключ `"📋 Copy"`

`TestTranslationsCoverage` упадёт, пока вы не добавите ключ `"📋 Copy"` во все три файла переводов:

- **`internal/assets/translations/en.json`** → `"📋 Copy": "📋 Copy",`
- **`internal/assets/translations/ru.json`** → `"📋 Copy": "📋 Копировать",`
- **`internal/assets/translations/zh.json`** → `"📋 Copy": "📋 复制",`

После этого:

```bash
gofmt -w main.go main_test.go
go vet ./...
go test -v ./...
```

Ожидается `ключей lang.L в main.go: 73 (уникальных: 60)` — все три подтеста `TestTranslationsCoverage` зелёные.

## 🚀 Ритуал релиза `v0.2.0`

```bash
# В distrobox
distrobox enter hex-loader
cd ~/hex-loader

git add README.md README.ru.md README.zh.md CHANGELOG.md docs/release-notes/v0.2.0/
git commit -m "chore: release v0.2.0"
exit

# На хосте
git push origin main
# дождаться зелёного test на main

git tag v0.2.0
git show v0.2.0 --no-patch --format="%H %s"     # без [skip ci]
git push origin v0.2.0
```

После завершения CI откройте **Releases → v0.2.0 → Edit** и вставьте содержимое `docs/release-notes/v0.2.0/en.md` (или `ru.md` / `zh.md` — по аудитории). 🚀