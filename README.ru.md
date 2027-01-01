## 📄 `README.ru.md`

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