package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"testing"

	"fyne.io/fyne/v2/lang"
	"hex-loader/internal/assets"
)

// TestMain загружает переводы в lang до запуска тестов.
// Без этого lang.L в parseBoardListJSON (и других функциях) будет писать
// "Fyne error: Translation failure" в лог при системной локали ru/zh,
// потому что main() с AddTranslationsFS в тестах не вызывается.
func TestMain(m *testing.M) {
	if err := lang.AddTranslationsFS(assets.Translations, "translations"); err != nil {
		fmt.Fprintln(os.Stderr, "failed to load translations:", err)
	}
	os.Exit(m.Run())
}

// ============================================================================
// Тесты парсера board list JSON (12 тестов)
// ============================================================================

// --- 1. Современный формат: {"detected_ports": [...]} ---

func TestParseBoardListJSON_DetectedPorts(t *testing.T) {
	raw := []byte(`{
		"detected_ports": [
			{
				"port": {"address": "/dev/ttyUSB0"},
				"matching_boards": [
					{"name": "Arduino Uno", "fqbn": "arduino:avr:uno"}
				]
			},
			{
				"port": {"address": "/dev/ttyACM0"}
			}
		]
	}`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 2 {
		t.Fatalf("ожидалось 2 платы, получено %d", len(boards))
	}
	if boards[0].Port != "/dev/ttyUSB0" {
		t.Errorf("плата 0: Port = %q, ожидалось /dev/ttyUSB0", boards[0].Port)
	}
	if boards[0].FQBN != "arduino:avr:uno" {
		t.Errorf("плата 0: FQBN = %q, ожидалось arduino:avr:uno", boards[0].FQBN)
	}
	if boards[1].Port != "/dev/ttyACM0" {
		t.Errorf("плата 1: Port = %q, ожидалось /dev/ttyACM0", boards[1].Port)
	}
	if boards[1].FQBN != "" {
		t.Errorf("плата 1: FQBN = %q, ожидалось пустое (нет matching_boards)", boards[1].FQBN)
	}
}

// --- 2. Старый формат: {"boards": [...]} ---

func TestParseBoardListJSON_Boards(t *testing.T) {
	raw := []byte(`{
		"boards": [
			{
				"port": {"address": "COM3"},
				"matching_boards": [{"fqbn": "arduino:avr:nano"}]
			}
		]
	}`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 1 {
		t.Fatalf("ожидалась 1 плата, получено %d", len(boards))
	}
	if boards[0].Port != "COM3" {
		t.Errorf("Port = %q, ожидалось COM3", boards[0].Port)
	}
	if boards[0].FQBN != "arduino:avr:nano" {
		t.Errorf("FQBN = %q, ожидалось arduino:avr:nano", boards[0].FQBN)
	}
}

// --- 3. Очень старый формат: массив [...] ---

func TestParseBoardListJSON_Array(t *testing.T) {
	raw := []byte(`[
		{
			"port": {"address": "/dev/ttyACM1"},
			"matching_boards": []
		}
	]`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 1 {
		t.Fatalf("ожидалась 1 плата, получено %d", len(boards))
	}
	if boards[0].Port != "/dev/ttyACM1" {
		t.Errorf("Port = %q, ожидалось /dev/ttyACM1", boards[0].Port)
	}
	if boards[0].FQBN != "" {
		t.Errorf("FQBN = %q, ожидалось пустое (matching_boards пуст)", boards[0].FQBN)
	}
}

// --- 4. Пустой вывод — плат нет, ошибки нет ---

func TestParseBoardListJSON_Empty(t *testing.T) {
	boards, err := parseBoardListJSON([]byte(""))
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 0 {
		t.Errorf("ожидалось 0 плат, получено %d", len(boards))
	}
}

func TestParseBoardListJSON_WhitespaceOnly(t *testing.T) {
	boards, err := parseBoardListJSON([]byte("  \n\t\n  "))
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 0 {
		t.Errorf("ожидалось 0 плат, получено %d", len(boards))
	}
}

// --- 5. Невалидный JSON — должна быть ошибка ---

func TestParseBoardListJSON_InvalidJSON(t *testing.T) {
	_, err := parseBoardListJSON([]byte("not json at all"))
	if err == nil {
		t.Fatal("ожидалась ошибка, но её нет")
	}
}

func TestParseBoardListJSON_BrokenJSON(t *testing.T) {
	_, err := parseBoardListJSON([]byte(`{"detected_ports": [`))
	if err == nil {
		t.Fatal("ожидалась ошибка парсинга, но её нет")
	}
}

// --- 6. Запись с пустым address должна пропускаться ---

func TestParseBoardListJSON_SkipsEmptyAddress(t *testing.T) {
	raw := []byte(`{
		"detected_ports": [
			{"port": {"address": ""}},
			{"port": {"address": "/dev/ttyUSB0"}}
		]
	}`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 1 {
		t.Fatalf("ожидалась 1 плата (с пустым address пропускается), получено %d", len(boards))
	}
	if boards[0].Port != "/dev/ttyUSB0" {
		t.Errorf("Port = %q, ожидалось /dev/ttyUSB0", boards[0].Port)
	}
}

// --- 7. Реальный вывод arduino-cli с CH340 ---

func TestParseBoardListJSON_RealCH340Output(t *testing.T) {
	raw := []byte(`{
		"detected_ports": [
			{
				"port": {
					"address": "/dev/ttyUSB0",
					"label": "/dev/ttyUSB0",
					"protocol": "serial",
					"protocol_label": "Serial Port (USB)",
					"properties": {
						"pid": "0x7523",
						"serialNumber": "",
						"vid": "0x1a86"
					}
				}
			}
		]
	}`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 1 {
		t.Fatalf("ожидалась 1 плата, получено %d", len(boards))
	}
	if boards[0].Port != "/dev/ttyUSB0" {
		t.Errorf("Port = %q, ожидалось /dev/ttyUSB0", boards[0].Port)
	}
	if boards[0].FQBN != "" {
		t.Errorf("FQBN = %q, ожидалось пустое (CH340 не распознаётся)", boards[0].FQBN)
	}
	if !boards[0].IsCH340 {
		t.Error("ожидалось IsCH340=true для реального вывода CH340 (VID=0x1a86 PID=0x7523)")
	}
}

// --- 8. Приоритет detected_ports над boards ---

func TestParseBoardListJSON_DetectedPortsPrecedence(t *testing.T) {
	raw := []byte(`{
		"detected_ports": [
			{"port": {"address": "/dev/ttyNEW"}}
		],
		"boards": [
			{"port": {"address": "/dev/ttyOLD"}}
		]
	}`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 1 {
		t.Fatalf("ожидалась 1 плата, получено %d", len(boards))
	}
	if boards[0].Port != "/dev/ttyNEW" {
		t.Errorf("Port = %q, ожидалось /dev/ttyNEW (detected_ports имеет приоритет)", boards[0].Port)
	}
}

// --- 9. Несколько плат в detected_ports ---

func TestParseBoardListJSON_MultipleBoards(t *testing.T) {
	raw := []byte(`{
		"detected_ports": [
			{"port": {"address": "/dev/ttyUSB0"}, "matching_boards": [{"fqbn": "arduino:avr:uno"}]},
			{"port": {"address": "/dev/ttyACM0"}, "matching_boards": [{"fqbn": "arduino:avr:mega"}]},
			{"port": {"address": "/dev/ttyACM1"}}
		]
	}`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 3 {
		t.Fatalf("ожидалось 3 платы, получено %d", len(boards))
	}

	wantPorts := []string{"/dev/ttyUSB0", "/dev/ttyACM0", "/dev/ttyACM1"}
	wantFQBNs := []string{"arduino:avr:uno", "arduino:avr:mega", ""}

	for i, want := range wantPorts {
		if boards[i].Port != want {
			t.Errorf("плата %d: Port = %q, ожидалось %q", i, boards[i].Port, want)
		}
		if boards[i].FQBN != wantFQBNs[i] {
			t.Errorf("плата %d: FQBN = %q, ожидалось %q", i, boards[i].FQBN, wantFQBNs[i])
		}
	}
}

// --- 10. Неизвестное начало ответа (не [ и не {) ---

func TestParseBoardListJSON_UnexpectedFormat(t *testing.T) {
	_, err := parseBoardListJSON([]byte(`"just a string"`))
	if err == nil {
		t.Fatal("ожидалась ошибка 'неожиданный формат', но её нет")
	}
}

// --- 11. CH340-клоны: определение по VID/PID ---

func TestIsCH340Port_CH340Standard(t *testing.T) {
	props := map[string]string{"vid": "0x1a86", "pid": "0x7523"}
	if !isCH340Port(props) {
		t.Error("ожидался CH340 (standard), но не определился")
	}
}

func TestIsCH340Port_CH340G(t *testing.T) {
	props := map[string]string{"vid": "0x1a86", "pid": "0x5523"}
	if !isCH340Port(props) {
		t.Error("ожидался CH340G, но не определился")
	}
}

func TestIsCH340Port_CH340R(t *testing.T) {
	props := map[string]string{"vid": "0x2341", "pid": "0x0036"}
	if !isCH340Port(props) {
		t.Error("ожидался CH340R (Arduino clone), но не определился")
	}
}

func TestIsCH340Port_UndefinedProperties(t *testing.T) {
	if isCH340Port(nil) {
		t.Error("nil properties не должен определяться как CH340")
	}
	if isCH340Port(map[string]string{}) {
		t.Error("пустые properties не должны определяться как CH340")
	}
}

func TestIsCH340Port_NotCH340(t *testing.T) {
	// FTDI
	props := map[string]string{"vid": "0x0403", "pid": "0x6001"}
	if isCH340Port(props) {
		t.Error("FTDI не должен определяться как CH340")
	}
	// CP2102
	props = map[string]string{"vid": "0x10c4", "pid": "0xea60"}
	if isCH340Port(props) {
		t.Error("CP2102 не должен определяться как CH340")
	}
	// USB-to-Serial (Arduino official)
	props = map[string]string{"vid": "0x2341", "pid": "0x0043"}
	if isCH340Port(props) {
		t.Error("Arduino official USB-to-Serial не должен определяться как CH340")
	}
}

func TestIsCH340Port_CaseInsensitive(t *testing.T) {
	props := map[string]string{"vid": "0x1A86", "pid": "0x7523"}
	if !isCH340Port(props) {
		t.Error("проверка VID/PID должна быть регистронезависимой")
	}
	props = map[string]string{"vid": "0x1a86", "pid": "0x7523"}
	if !isCH340Port(props) {
		t.Error("нижний регистр тоже должен работать")
	}
}

func TestParseBoardListJSON_CH340Board(t *testing.T) {
	raw := []byte(`{
		"detected_ports": [
			{
				"port": {
					"address": "/dev/ttyUSB0",
					"properties": {
						"pid": "0x7523",
						"vid": "0x1a86"
					}
				}
			}
		]
	}`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 1 {
		t.Fatalf("ожидалась 1 плата, получено %d", len(boards))
	}
	if !boards[0].IsCH340 {
		t.Error("ожидалось IsCH340=true для VID=0x1a86 PID=0x7523")
	}
}

func TestParseBoardListJSON_CH340GBoard(t *testing.T) {
	raw := []byte(`{
		"detected_ports": [
			{
				"port": {
					"address": "/dev/ttyACM0",
					"properties": {
						"pid": "0x5523",
						"vid": "0x1a86"
					}
				}
			}
		]
	}`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 1 {
		t.Fatalf("ожидалась 1 плата, получено %d", len(boards))
	}
	if !boards[0].IsCH340 {
		t.Error("ожидалось IsCH340=true для CH340G (VID=0x1a86 PID=0x5523)")
	}
}

func TestParseBoardListJSON_NotCH340(t *testing.T) {
	raw := []byte(`{
		"detected_ports": [
			{
				"port": {
					"address": "/dev/ttyACM0",
					"properties": {
						"pid": "0x0043",
						"vid": "0x2341"
					}
				}
			}
		]
	}`)

	boards, err := parseBoardListJSON(raw)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if len(boards) != 1 {
		t.Fatalf("ожидалась 1 плата, получено %d", len(boards))
	}
	if boards[0].IsCH340 {
		t.Error("Arduino official (VID=0x2341 PID=0x0043) не должен определяться как CH340")
	}
}

// ============================================================================
// Тесты покрытия переводов (i18n)
// ============================================================================

// extractLangKeys парсит main.go и возвращает все ключи, переданные в lang.L(...).
func extractLangKeys(t *testing.T) []string {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", nil, 0)
	if err != nil {
		t.Fatalf("не удалось разобрать main.go: %v", err)
	}

	var keys []string

	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := sel.X.(*ast.Ident)
		if !ok || ident.Name != "lang" || sel.Sel.Name != "L" {
			return true
		}
		if len(call.Args) != 1 {
			t.Errorf("lang.L: ожидался 1 аргумент, получено %d (%s)",
				len(call.Args), fset.Position(call.Pos()))
			return true
		}
		key, ok := evalStringLiteral(call.Args[0])
		if !ok {
			t.Errorf("lang.L: аргумент не является строковым литералом (%s). "+
				"Для перевода используйте литерал или конкатенацию литералов.",
				fset.Position(call.Pos()))
			return true
		}
		keys = append(keys, key)
		return true
	})

	return keys
}

// evalStringLiteral вычисляет строковый литерал или конкатенацию литералов.
func evalStringLiteral(e ast.Expr) (string, bool) {
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(v.Value)
		if err != nil {
			return "", false
		}
		return s, true
	case *ast.BinaryExpr:
		if v.Op != token.ADD {
			return "", false
		}
		x, ok1 := evalStringLiteral(v.X)
		y, ok2 := evalStringLiteral(v.Y)
		if !ok1 || !ok2 {
			return "", false
		}
		return x + y, true
	case *ast.ParenExpr:
		return evalStringLiteral(v.X)
	default:
		return "", false
	}
}

// loadTranslationKeys читает JSON-файл переводов из embed.FS и возвращает набор ключей.
func loadTranslationKeys(t *testing.T, path string) map[string]bool {
	t.Helper()
	data, err := assets.Translations.ReadFile(path)
	if err != nil {
		t.Fatalf("не удалось прочитать %s: %v", path, err)
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("не удалось разобрать %s: %v", path, err)
	}
	keys := make(map[string]bool, len(m))
	for k := range m {
		keys[k] = true
	}
	return keys
}

// TestTranslationsCoverage проверяет, что каждый ключ из lang.L(...) в main.go
// присутствует во всех трёх файлах переводов (en, ru, zh).
func TestTranslationsCoverage(t *testing.T) {
	codeKeys := extractLangKeys(t)
	if len(codeKeys) == 0 {
		t.Fatal("в main.go не найдено ни одного lang.L(...)")
	}
	t.Logf("ключей lang.L в main.go: %d (уникальных: %d)", len(codeKeys), uniqueCount(codeKeys))

	codeSet := make(map[string]bool, len(codeKeys))
	for _, k := range codeKeys {
		codeSet[k] = true
	}

	langFiles := map[string]string{
		"en": "translations/en.json",
		"ru": "translations/ru.json",
		"zh": "translations/zh.json",
	}

	for lang, path := range langFiles {
		t.Run(lang, func(t *testing.T) {
			keys := loadTranslationKeys(t, path)
			var missing []string
			for k := range codeSet {
				if !keys[k] {
					missing = append(missing, k)
				}
			}
			if len(missing) > 0 {
				t.Errorf("%s: отсутствует %d ключ(ей):", path, len(missing))
				for _, k := range missing {
					t.Errorf("  - %q", k)
				}
			}
		})
	}
}

// TestTranslationsConsistency проверяет, что en.json, ru.json и zh.json содержат
// одинаковый набор ключей. Это ловит случаи, когда перевод добавили только в один язык.
func TestTranslationsConsistency(t *testing.T) {
	enKeys := loadTranslationKeys(t, "translations/en.json")
	ruKeys := loadTranslationKeys(t, "translations/ru.json")
	zhKeys := loadTranslationKeys(t, "translations/zh.json")

	// Важно: типы параметров указаны раздельно (a map[string]bool, b map[string]bool),
	// иначе Go сгруппирует "a, bName string" и a станет string вместо map.
	compare := func(aName string, a map[string]bool, bName string, b map[string]bool) {
		t.Helper()
		for k := range a {
			if !b[k] {
				t.Errorf("%s: отсутствует ключ %q (есть в %s)", bName, k, aName)
			}
		}
	}

	compare("en.json", enKeys, "ru.json", ruKeys)
	compare("en.json", enKeys, "zh.json", zhKeys)
	compare("ru.json", ruKeys, "en.json", enKeys)
	compare("zh.json", zhKeys, "en.json", enKeys)
}

// TestTranslationsNoOrphans проверяет, что в JSON нет ключей, не используемых в main.go.
// Это не ошибка (лишние ключи не ломают приложение), но полезно для чистоты.
func TestTranslationsNoOrphans(t *testing.T) {
	codeKeys := extractLangKeys(t)
	codeSet := make(map[string]bool, len(codeKeys))
	for _, k := range codeKeys {
		codeSet[k] = true
	}

	enKeys := loadTranslationKeys(t, "translations/en.json")
	var orphans []string
	for k := range enKeys {
		if !codeSet[k] {
			orphans = append(orphans, k)
		}
	}
	if len(orphans) > 0 {
		t.Logf("в en.json есть %d ключ(ей), не используемых в main.go:", len(orphans))
		for _, k := range orphans {
			t.Logf("  - %q", k)
		}
		t.Logf("Это не ошибка — можно удалить для чистоты или оставить на будущее.")
	}
}

// uniqueCount возвращает количество уникальных элементов в срезе.
func uniqueCount(ss []string) int {
	m := make(map[string]bool, len(ss))
	for _, s := range ss {
		m[s] = true
	}
	return len(m)
}
