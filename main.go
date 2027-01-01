package main

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"hex-loader/internal/assets"
)

// version устанавливается при сборке через -ldflags "-X main.version=..."
var version = "dev"

// sizeVersionText — кастомный размер для строки с версией.
const sizeVersionText fyne.ThemeSizeName = "versionText"

// Таймауты для вызовов arduino-cli.
const (
	timeoutQuick  = 15 * time.Second
	timeoutUpload = 120 * time.Second
)

// BoardInfo хранит информацию о подключенной плате
type BoardInfo struct {
	Port    string
	FQBN    string
	IsCH340 bool // true, если порт определен как CH340-клон
}

// boardEntry — один элемент в ответе `arduino-cli board list --json`.
type boardEntry struct {
	MatchingBoards []struct {
		Name string `json:"name"`
		FQBN string `json:"fqbn"`
	} `json:"matching_boards"`
	Port struct {
		Address    string            `json:"address"`
		Properties map[string]string `json:"properties"`
	} `json:"port"`
}

// myTheme — кастомная тема.
type myTheme struct {
	fyne.Theme
}

func (t myTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 16
	case theme.SizeNamePadding:
		return 14
	case theme.SizeNameHeadingText:
		return 22
	case sizeVersionText:
		return 12
	default:
		return t.Theme.Size(name)
	}
}

func (t myTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameShadow:
		return color.Transparent
	default:
		return t.Theme.Color(name, variant)
	}
}

// buttonWithBorder — кастомная кнопка с обводкой
type buttonWithBorder struct {
	widget.Button
}

func newButtonWithBorder(label string, onTap func()) *buttonWithBorder {
	btn := &buttonWithBorder{}
	btn.ExtendBaseWidget(btn)
	btn.Text = label
	btn.OnTapped = onTap
	return btn
}

func (b *buttonWithBorder) CreateRenderer() fyne.WidgetRenderer {
	return &buttonRenderer{btn: b}
}

type buttonRenderer struct {
	btn       *buttonWithBorder
	label     *canvas.Text
	bg        *canvas.Rectangle
	border    *canvas.Rectangle
	objects   []fyne.CanvasObject
	container *fyne.Container
}

func (r *buttonRenderer) init() {
	if r.container != nil {
		return
	}
	r.label = canvas.NewText(r.btn.Text, theme.Color(theme.ColorNameForeground))
	r.label.Alignment = fyne.TextAlignCenter
	r.label.TextSize = theme.TextSize()

	r.bg = canvas.NewRectangle(theme.Color(theme.ColorNameButton))
	r.bg.CornerRadius = 8

	r.border = canvas.NewRectangle(color.Transparent)
	r.border.StrokeWidth = 2
	r.border.StrokeColor = theme.Color(theme.ColorNameForeground)
	r.border.CornerRadius = 8

	r.container = container.NewStack(r.bg, r.border, r.label)
	r.objects = []fyne.CanvasObject{r.container}
}

func (r *buttonRenderer) Layout(size fyne.Size) {
	r.init()
	r.container.Resize(size)
}

func (r *buttonRenderer) MinSize() fyne.Size {
	r.init()
	minSize := r.container.MinSize()
	return fyne.NewSize(minSize.Width+40, minSize.Height+16)
}

func (r *buttonRenderer) Refresh() {
	r.init()
	r.label.Text = r.btn.Text
	r.label.Color = theme.Color(theme.ColorNameForeground)
	r.label.TextSize = theme.TextSize()

	if r.btn.Disabled() {
		r.bg.FillColor = theme.Color(theme.ColorNameDisabled)
		r.border.StrokeColor = theme.Color(theme.ColorNameDisabled)
	} else {
		r.bg.FillColor = theme.Color(theme.ColorNameButton)
		r.border.StrokeColor = theme.Color(theme.ColorNameForeground)
	}
	r.bg.CornerRadius = 8
	r.border.CornerRadius = 8

	r.label.Refresh()
	r.bg.Refresh()
	r.border.Refresh()
	canvas.Refresh(r.btn)
}

func (r *buttonRenderer) Objects() []fyne.CanvasObject {
	r.init()
	return r.objects
}

func (r *buttonRenderer) Destroy() {}

// showCustomInformation — кастомный информационный диалог с кнопками
// «📋 Copy» (копирует сообщение в буфер обмена) и «OK» (закрывает диалог).
// Используется для всех информационных и ошибочных диалогов.
func showCustomInformation(title, message string, w fyne.Window) {
	label := widget.NewLabel(message)
	label.Wrapping = fyne.TextWrapWord

	var d *dialog.CustomDialog

	copyBtn := newButtonWithBorder(lang.L("📋 Copy"), func() {
		w.Clipboard().SetContent(message)
	})

	okBtn := newButtonWithBorder(lang.L("OK"), func() {
		if d != nil {
			d.Hide()
		}
	})

	d = dialog.NewCustomWithoutButtons(title, container.NewVBox(
		label,
		container.NewCenter(container.NewHBox(copyBtn, okBtn)),
	), w)
	d.Resize(fyne.NewSize(500, 250))
	d.Show()
}

// checkArduinoCLI проверяет, доступен ли arduino-cli в PATH
func checkArduinoCLI() error {
	_, err := exec.LookPath("arduino-cli")
	return err
}

// checkUserInGroup проверяет, состоит ли текущий пользователь в указанной группе.
func checkUserInGroup(groupName string) (bool, error) {
	if runtime.GOOS != "linux" {
		return false, nil
	}
	if _, err := exec.LookPath("groups"); err != nil {
		return false, nil
	}

	currentUser, err := user.Current()
	if err != nil {
		return false, err
	}

	cmd := exec.Command("groups", currentUser.Username)
	output, err := cmd.Output()
	if err != nil {
		return false, err
	}
	groups := strings.Fields(string(output))
	for _, g := range groups {
		if g == groupName {
			return true, nil
		}
	}
	return false, nil
}

// resolveVersion возвращает версию для отображения.
func resolveVersion() string {
	if version != "" && version != "dev" {
		return version
	}
	if info, err := buildinfo.ReadFile(os.Args[0]); err == nil {
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}
	}
	return "dev"
}

// showPermissionWarning показывает предупреждение о правах.
// Есть кнопка «📋 Copy» — можно скопировать текст с командой sudo.
func showPermissionWarning(w fyne.Window) {
	var d *dialog.CustomDialog

	message := lang.L(
		"⚠️ You don't have permission to access serial ports.\n\n" +
			"To let Hex Loader detect and flash boards,\n" +
			"add your user to the dialout group:\n\n" +
			"  sudo usermod -a -G dialout $USER\n\n" +
			"After that, log out and log back in.\n\n" +
			"You can still use the app,\n" +
			"but ports may not be detected.",
	)
	label := widget.NewLabel(message)
	label.Wrapping = fyne.TextWrapWord

	copyBtn := newButtonWithBorder(lang.L("📋 Copy"), func() {
		w.Clipboard().SetContent(message)
	})

	btnOk := newButtonWithBorder(lang.L("Got it"), func() {
		if d != nil {
			d.Hide()
		}
	})

	content := container.NewVBox(
		label,
		container.NewCenter(container.NewHBox(copyBtn, btnOk)),
	)
	d = dialog.NewCustomWithoutButtons(lang.L("Attention"), content, w)
	d.Resize(fyne.NewSize(500, 300))
	d.Show()
}

// uploadWithProgress выполняет загрузку с отображением статуса.
func uploadWithProgress(ctx context.Context, hexPath, portPath, fqbn string, statusLabel *widget.Label) error {
	fyne.DoAndWait(func() {
		statusLabel.SetText(lang.L("⏳ Please wait, uploading..."))
		statusLabel.Refresh()
	})

	uploadCtx, cancel := context.WithTimeout(ctx, timeoutUpload)
	defer cancel()

	cmd := exec.CommandContext(uploadCtx, "arduino-cli",
		"upload",
		"-p", portPath,
		"--fqbn", fqbn,
		"--input-file", hexPath,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()

	if err != nil {
		if uploadCtx.Err() == context.DeadlineExceeded {
			fyne.Do(func() {
				statusLabel.SetText(lang.L("❌ Upload timeout"))
				statusLabel.Refresh()
			})
			return fmt.Errorf(lang.L("upload timeout (%s)"), timeoutUpload)
		}
		if uploadCtx.Err() == context.Canceled {
			fyne.Do(func() {
				statusLabel.SetText(lang.L("❌ Upload canceled"))
				statusLabel.Refresh()
			})
			// Не переводим: строка используется как sentinel в main().
			return fmt.Errorf("загрузка отменена")
		}
		fyne.Do(func() {
			statusLabel.SetText(lang.L("❌ Upload failed"))
			statusLabel.Refresh()
		})
		return fmt.Errorf(lang.L("upload error: %v: %s"), err, stderr.String())
	}

	fyne.Do(func() {
		statusLabel.SetText(lang.L("✅ Upload completed successfully!"))
		statusLabel.Refresh()
	})
	return nil
}

func main() {
	a := app.NewWithID("com.example.hexloader")
	a.Settings().SetTheme(&myTheme{theme.DefaultTheme()})

	// Загружаем переводы из embed.FS. Язык выбирается по системной локали.
	if err := lang.AddTranslationsFS(assets.Translations, "translations"); err != nil {
		fyne.LogError("failed to load translations", err)
	}

	w := a.NewWindow(lang.L("HEX Loader for Arduino"))
	w.Resize(fyne.NewSize(700, 540))

	var hexPath string
	var portPath string
	var fqbn string

	appCtx, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()

	var uploadMu sync.Mutex
	isUploading := false

	prefs := a.Preferences()

	lastHexPath := prefs.String("lastHexPath")
	if lastHexPath != "" {
		hexPath = lastHexPath
	}

	hexLabel := widget.NewLabel(lang.L("No file selected"))
	if hexPath != "" {
		hexLabel.SetText(hexPath)
	}

	portLabel := widget.NewLabel(lang.L("No port selected"))
	statusLabel := widget.NewLabel(lang.L("Ready"))

	// --- ИКОНКА В ИНТЕРФЕЙСЕ ---
	iconResource := fyne.NewStaticResource("hex-loader.png", assets.IconPNG)
	iconImage := canvas.NewImageFromResource(iconResource)
	iconImage.FillMode = canvas.ImageFillContain
	iconImage.SetMinSize(fyne.NewSize(64, 64))
	iconImage.Resize(fyne.NewSize(64, 64))
	iconImage.Refresh()

	title := widget.NewRichText(&widget.TextSegment{
		Text: lang.L("HEX File Loader for Arduino"),
		Style: widget.RichTextStyle{
			SizeName:  theme.SizeNameHeadingText,
			TextStyle: fyne.TextStyle{Bold: true},
			Alignment: fyne.TextAlignCenter,
		},
	})
	title.Wrapping = fyne.TextWrapWord

	versionLabel := widget.NewRichText(&widget.TextSegment{
		Text: lang.L("Version: ") + resolveVersion(),
		Style: widget.RichTextStyle{
			SizeName:  sizeVersionText,
			Alignment: fyne.TextAlignCenter,
		},
	})
	versionLabel.Wrapping = fyne.TextWrapWord

	header := container.NewVBox(
		container.NewCenter(iconImage),
		title,
		versionLabel,
	)

	btnSelectHex := newButtonWithBorder(lang.L("📂 Select HEX"), func() {
		fileFilter := storage.NewExtensionFileFilter([]string{".hex"})
		fileDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				showCustomInformation(lang.L("Error"), err.Error(), w)
				return
			}
			if reader == nil {
				return
			}
			defer reader.Close()
			hexPath = reader.URI().Path()
			hexLabel.SetText(hexPath)
			statusLabel.SetText(lang.L("HEX file selected"))

			prefs.SetString("lastHexPath", hexPath)
		}, w)
		fileDialog.SetFilter(fileFilter)
		fileDialog.Show()
	})

	showPortChooser := func(boards []BoardInfo) {
		if len(boards) == 1 {
			selectBoard(boards[0], &portPath, &fqbn, portLabel, statusLabel, w)
			return
		}

		items := make([]string, len(boards))
		for i, b := range boards {
			label := b.Port
			if b.FQBN != "" && strings.Count(b.FQBN, ":") >= 2 {
				label += " (" + b.FQBN + ")"
			} else {
				label += " (" + lang.L("type not detected") + ")"
			}
			items[i] = label
		}
		selected := widget.NewSelect(items, func(s string) {
			port := strings.Split(s, " ")[0]
			for _, b := range boards {
				if b.Port == port {
					selectBoard(b, &portPath, &fqbn, portLabel, statusLabel, w)
					break
				}
			}
		})
		dialog.ShowCustom(lang.L("Select board"), lang.L("OK"), selected, w)
	}

	btnSelectPort := newButtonWithBorder(lang.L("🔌 Select port"), func() {
		boards, err := getAvailableBoards(appCtx)
		if err != nil {
			showCustomInformation(lang.L("Error"),
				fmt.Sprintf(lang.L("failed to get board list: %v"), err), w)
			return
		}
		if len(boards) == 0 {
			showCustomInformation(lang.L("No boards"), lang.L("No connected Arduino boards found."), w)
			return
		}
		showPortChooser(boards)
	})

	btnRefreshPorts := newButtonWithBorder(lang.L("🔄 Refresh ports"), func() {
		boards, err := getAvailableBoards(appCtx)
		if err != nil {
			showCustomInformation(lang.L("Error"),
				fmt.Sprintf(lang.L("failed to get board list: %v"), err), w)
			return
		}

		if len(boards) == 0 {
			portPath = ""
			fqbn = ""
			portLabel.SetText(lang.L("No port selected"))
			statusLabel.SetText(lang.L("No boards found"))
			return
		}

		currentPortPresent := false
		if portPath != "" {
			for _, b := range boards {
				if b.Port == portPath {
					currentPortPresent = true
					break
				}
			}
		}

		if currentPortPresent {
			statusLabel.SetText(fmt.Sprintf(lang.L("Ports refreshed. Port %s is still present."), portPath))
			return
		}

		if len(boards) == 1 {
			selectBoard(boards[0], &portPath, &fqbn, portLabel, statusLabel, w)
			statusLabel.SetText(fmt.Sprintf(lang.L("Ports refreshed. Selected %s"), boards[0].Port))
			return
		}
		showPortChooser(boards)
	})

	btnUpload := newButtonWithBorder(lang.L("⬆️ Upload"), func() {
		uploadMu.Lock()
		if isUploading {
			uploadMu.Unlock()
			showCustomInformation(lang.L("Please wait"), lang.L("Upload already in progress."), w)
			return
		}
		uploadMu.Unlock()

		if hexPath == "" {
			showCustomInformation(lang.L("Error"), lang.L("Select a HEX file first."), w)
			return
		}
		if portPath == "" {
			showCustomInformation(lang.L("Error"), lang.L("Select a port first."), w)
			return
		}

		if _, err := os.Stat(hexPath); err != nil {
			showCustomInformation(lang.L("Error"),
				fmt.Sprintf(lang.L("HEX file not found at path:\n%s\n\nIt may have been moved or deleted. Select the file again."), hexPath), w)
			return
		}

		if fqbn == "" {
			showFQBNInputDialog(w, &fqbn, statusLabel)
			if fqbn == "" {
				return
			}
		}

		if strings.Count(fqbn, ":") < 2 {
			showCustomInformation(lang.L("Error"),
				fmt.Sprintf(lang.L("Invalid FQBN: \"%s\".\n\nExpected format vendor:architecture:board, e.g. arduino:avr:uno."), fqbn), w)
			return
		}

		coreName := strings.Split(fqbn, ":")[0] + ":" + strings.Split(fqbn, ":")[1]
		coreCtx, cancelCore := context.WithTimeout(appCtx, timeoutQuick)
		defer cancelCore()
		cmd := exec.CommandContext(coreCtx, "arduino-cli", "core", "list")
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Run(); err != nil {
			if coreCtx.Err() == context.DeadlineExceeded {
				showCustomInformation(lang.L("Error"),
					fmt.Sprintf(lang.L("Command `arduino-cli core list` did not respond within %s."), timeoutQuick.String()), w)
				return
			}
			showCustomInformation(lang.L("Error"),
				fmt.Sprintf(lang.L("Failed to get core list: %s"), err.Error()), w)
			return
		}
		if !strings.Contains(out.String(), coreName) {
			showCustomInformation(lang.L("Error"),
				fmt.Sprintf(lang.L("Core %s is not installed.\n\nInstall it via `arduino-cli core install %s` or copy the packages folder."), coreName, coreName), w)
			return
		}

		uploadMu.Lock()
		isUploading = true
		uploadMu.Unlock()

		go func() {
			defer func() {
				uploadMu.Lock()
				isUploading = false
				uploadMu.Unlock()
			}()

			uploadCtx, cancelUpload := context.WithCancel(appCtx)
			defer cancelUpload()

			err := uploadWithProgress(uploadCtx, hexPath, portPath, fqbn, statusLabel)
			if err != nil {
				if err.Error() == "загрузка отменена" {
					return
				}
				fyne.Do(func() {
					showCustomInformation(lang.L("Error"),
						fmt.Sprintf(lang.L("upload error: %v"), err), w)
				})
			}
		}()
	})

	if err := checkArduinoCLI(); err != nil {
		btnSelectHex.Disable()
		btnSelectPort.Disable()
		btnRefreshPorts.Disable()
		btnUpload.Disable()
		statusLabel.SetText(lang.L("❌ arduino-cli not found"))
	}

	if runtime.GOOS == "linux" {
		inDialout, _ := checkUserInGroup("dialout")
		inUucp, _ := checkUserInGroup("uucp")
		if !inDialout && !inUucp {
			go func() {
				time.Sleep(500 * time.Millisecond)
				showPermissionWarning(w)
			}()
			statusLabel.SetText(lang.L("⚠️ No permission to access ports (dialout group required)"))
		}
	}

	w.SetCloseIntercept(func() {
		cancelApp()
		w.Close()
	})

	content := container.NewVBox(
		header,
		widget.NewSeparator(),
		container.NewHBox(btnSelectHex, hexLabel),
		container.NewHBox(btnSelectPort, btnRefreshPorts, portLabel),
		widget.NewSeparator(),
		btnUpload,
		statusLabel,
	)

	w.SetContent(content)
	w.ShowAndRun()
}

func selectBoard(board BoardInfo, portPath *string, fqbn *string, portLabel *widget.Label, statusLabel *widget.Label, w fyne.Window) {
	*portPath = board.Port
	portLabel.SetText(board.Port)
	if board.FQBN != "" && strings.Count(board.FQBN, ":") >= 2 {
		*fqbn = board.FQBN
		portLabel.SetText(fmt.Sprintf("%s (%s)", board.Port, board.FQBN))
		statusLabel.SetText(fmt.Sprintf(lang.L("Port selected: %s (%s)"), board.Port, board.FQBN))
	} else if board.IsCH340 && *fqbn == "" {
		// CH340-клон: автоматически предлагаем FQBN для Nano (old bootloader)
		suggestedFQBN := "arduino:avr:nano:cpu=atmega328old"
		*fqbn = suggestedFQBN
		portLabel.SetText(fmt.Sprintf("%s (%s)", board.Port, suggestedFQBN))
		statusLabel.SetText(fmt.Sprintf(lang.L("CH340 clone detected. Auto-selected FQBN: %s"), suggestedFQBN))
	} else {
		statusLabel.SetText(lang.L("Board type not detected. Select FQBN."))
		showFQBNInputDialog(w, fqbn, statusLabel)
		if *fqbn != "" {
			portLabel.SetText(fmt.Sprintf("%s (%s)", board.Port, *fqbn))
			statusLabel.SetText(fmt.Sprintf(lang.L("Port selected: %s (%s)"), board.Port, *fqbn))
		} else {
			portLabel.SetText(board.Port + lang.L(" (type not selected)"))
			statusLabel.SetText(lang.L("FQBN not selected"))
		}
	}
}

func showFQBNInputDialog(w fyne.Window, fqbn *string, statusLabel *widget.Label) {
	commonFQBNs := []string{
		"arduino:avr:uno",
		"arduino:avr:nano",
		"arduino:avr:nano:cpu=atmega328old",
		"arduino:avr:mega",
		"arduino:avr:leonardo",
		"esp32:esp32:esp32",
		"esp8266:esp8266:generic",
	}

	var dialogObj *dialog.CustomDialog

	selectWidget := widget.NewSelect(commonFQBNs, func(s string) {
		*fqbn = s
		statusLabel.SetText(fmt.Sprintf(lang.L("FQBN selected: %s"), s))
	})

	border := canvas.NewRectangle(color.Transparent)
	border.StrokeWidth = 2
	border.StrokeColor = theme.Color(theme.ColorNameForeground)
	border.CornerRadius = 8

	selectWithBorder := container.NewStack(border, selectWidget)
	selectWrapper := container.NewHBox(selectWithBorder)
	selectWrapper.Resize(fyne.NewSize(600, 80))

	entry := widget.NewEntry()
	entry.SetPlaceHolder(lang.L("Or enter your FQBN manually"))
	entry.OnSubmitted = func(s string) {
		if s != "" {
			*fqbn = s
			statusLabel.SetText(fmt.Sprintf(lang.L("FQBN entered: %s"), s))
			if dialogObj != nil {
				dialogObj.Hide()
			}
		}
	}

	okButton := newButtonWithBorder(lang.L("✅ OK"), func() {
		if *fqbn == "" && entry.Text != "" {
			*fqbn = entry.Text
			statusLabel.SetText(fmt.Sprintf(lang.L("FQBN selected: %s"), *fqbn))
		}
		if *fqbn == "" && len(commonFQBNs) > 0 {
			*fqbn = commonFQBNs[0]
			statusLabel.SetText(fmt.Sprintf(lang.L("FQBN selected: %s"), *fqbn))
		}
		if dialogObj != nil {
			dialogObj.Hide()
		}
	})

	content := container.NewVBox(
		widget.NewLabel(lang.L("Select or enter FQBN for your board:")),
		selectWrapper,
		widget.NewLabel(lang.L("or")),
		entry,
		container.NewCenter(okButton),
	)

	dialogObj = dialog.NewCustomWithoutButtons(lang.L("Select FQBN"), content, w)
	dialogObj.Resize(fyne.NewSize(600, 340))
	dialogObj.Show()
}

// isCH340Port проверяет VID/PID на соответствие чипу CH340.
// CH340: VID=0x1a86, PID=0x7523 (основной вариант)
// CH340G: VID=0x1a86, PID=0x5523
// CH340R: VID=0x2341, PID=0x0036 (Arduino Nano clone с CH340R)
func isCH340Port(props map[string]string) bool {
	if props == nil {
		return false
	}
	vid := strings.ToLower(props["vid"])
	pid := strings.ToLower(props["pid"])
	if vid == "0x1a86" && (pid == "0x7523" || pid == "0x5523") {
		return true
	}
	if vid == "0x2341" && pid == "0x0036" {
		return true
	}
	return false
}

// parseBoardListJSON разбирает ответ `arduino-cli board list --json`.
func parseBoardListJSON(raw []byte) ([]BoardInfo, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, nil
	}

	var entries []boardEntry

	switch raw[0] {
	case '[':
		if err := json.Unmarshal(raw, &entries); err != nil {
			return nil, fmt.Errorf(lang.L("JSON parse error (array): %v\nRaw output: %s"), err, raw)
		}
	case '{':
		var wrapper struct {
			DetectedPorts []boardEntry `json:"detected_ports"`
			Boards        []boardEntry `json:"boards"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, fmt.Errorf(lang.L("JSON parse error (object): %v\nRaw output: %s"), err, raw)
		}
		if len(wrapper.DetectedPorts) > 0 {
			entries = wrapper.DetectedPorts
		} else {
			entries = wrapper.Boards
		}
	default:
		return nil, fmt.Errorf(lang.L("unexpected arduino-cli response format: %s"), raw)
	}

	var boards []BoardInfo
	for _, b := range entries {
		if b.Port.Address == "" {
			continue
		}
		var fqbn string
		if len(b.MatchingBoards) > 0 {
			fqbn = b.MatchingBoards[0].FQBN
		}
		boards = append(boards, BoardInfo{
			Port:    b.Port.Address,
			FQBN:    fqbn,
			IsCH340: isCH340Port(b.Port.Properties),
		})
	}
	return boards, nil
}

// getAvailableBoards запускает `arduino-cli board list --json` и разбирает вывод.
func getAvailableBoards(ctx context.Context) ([]BoardInfo, error) {
	listCtx, cancel := context.WithTimeout(ctx, timeoutQuick)
	defer cancel()

	cmd := exec.CommandContext(listCtx, "arduino-cli",
		"board", "list",
		"--json",
		"--discovery-timeout", "5s",
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if listCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf(lang.L("command `arduino-cli board list` did not respond within %s"), timeoutQuick)
		}
		return nil, fmt.Errorf(lang.L("arduino-cli launch error: %v: %s"), err, stderr.String())
	}

	return parseBoardListJSON(out.Bytes())
}
