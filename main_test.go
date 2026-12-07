package main

import (
	"testing"
)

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

// Вывод из одних пробелов/переводов строк — тоже пусто.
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

// Битая структура (незакрытая скобка) — тоже ошибка.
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

// --- 7. Реальный вывод arduino-cli с CH340 (ваш случай) ---

func TestParseBoardListJSON_RealCH340Output(t *testing.T) {
	// Именно такой JSON вернул `arduino-cli board list --json`
	// на машине с CH340-клоном (vid:0x1a86, pid:0x7523).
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
	// CH340 не распознаётся arduino-cli как Arduino, поэтому FQBN пустой.
	if boards[0].FQBN != "" {
		t.Errorf("FQBN = %q, ожидалось пустое (CH340 не распознаётся)", boards[0].FQBN)
	}
}

// --- 8. Приоритет detected_ports над boards ---

func TestParseBoardListJSON_DetectedPortsPrecedence(t *testing.T) {
	// Если в ответе есть оба поля, должен использоваться detected_ports.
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
