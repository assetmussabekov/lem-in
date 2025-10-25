package parser

import (
	"bufio"
	"fmt"
	"lem-in/shared"
	"os"
	"strconv"
	"strings"
)

func getFileLines(filename string) (*shared.InputLines, error) {
	// Открываем файл
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("cannot open file %s: %w", filename, err)
	}
	defer file.Close()

	var allInputLines []string
	scanner := bufio.NewScanner(file)

	// Чтение строк файла
	for scanner.Scan() {
		// Убираем все пробельные символы с начала и конца строки
		trimmedLine := strings.TrimSpace(scanner.Text())

		// Если строка не пуста после удаления пробельных символов, добавляем ее в список
		if trimmedLine != "" {
			allInputLines = append(allInputLines, scanner.Text())
		}
	}

	// InputLinesLog(allInputLines)

	// Создаем структуру для хранения всех данных
	var lines shared.InputLines

	// 1. Парсим количество муравьёв
	antsLine, err := parseAntsLine(allInputLines[0])
	if err != nil {
		return nil, err
	}
	lines.AntsLine = antsLine

	// 2. Ищем Start и End комнаты
	startFound, endFound, err := parseStartAndEndRooms(allInputLines, &lines)
	if err != nil {
		return nil, err
	}
	if !startFound || !endFound {
		return nil, fmt.Errorf("ERROR: missing start or end room")
	}

	// 3. Ищем все комнаты
	err = parseRooms(allInputLines, &lines)
	if err != nil {
		return nil, err
	}

	// 4. Ищем все туннели
	err = parseTunnels(allInputLines, &lines)
	if err != nil {
		return nil, err
	}

	return &lines, nil
}

// Функция для парсинга количества муравьёв
func parseAntsLine(antsStr string) (int, error) {
	// Убираем пробелы
	antsStr = strings.TrimSpace(antsStr)
	if antsStr == "" {
		return 0, fmt.Errorf("ERROR: invalid data format, ants line is empty")
	}

	// Проверяем, что строка является числом
	ants, err := strconv.Atoi(antsStr)
	if err != nil {
		return 0, fmt.Errorf("ERROR: invalid data format, number of ants must be a positive integer, got: %s", antsStr)
	}

	// Проверяем, что количество муравьёв больше нуля
	if ants <= 0 {
		return 0, fmt.Errorf("ERROR: invalid data format, number of ants must be a positive integer")
	}

	return ants, nil
}

// Функция для поиска строк Start и End комнат и добавления их в lines.StartRoomLine и lines.EndRoomLine
func parseStartAndEndRooms(allInputLines []string, lines *shared.InputLines) (bool, bool, error) {
	startFound := false
	endFound := false

	for i := 1; i < len(allInputLines); i++ {
		line := strings.TrimSpace(allInputLines[i])

		// Проверка на строку с ##start
		if line == "##start" && i+1 < len(allInputLines) {
			startRoomData := strings.TrimSpace(allInputLines[i+1])
			// Пример: "1 23 3", можно разделить на имя и координаты
			startRoomParts := strings.Split(startRoomData, " ")
			if len(startRoomParts) != 3 {
				return false, false, fmt.Errorf("ERROR: invalid format for start room, expected 'name x y' got: %s", startRoomData)
			}
			lines.StartRoomLine = startRoomParts[0] // Сохраняем имя комнаты
			startFound = true
			i++ // Пропускаем следующую строку, так как это уже обработанная информация о комнате
		}

		// Проверка на строку с ##end
		if line == "##end" && i+1 < len(allInputLines) {
			endRoomData := strings.TrimSpace(allInputLines[i+1])
			endRoomParts := strings.Split(endRoomData, " ")
			if len(endRoomParts) != 3 {
				return false, false, fmt.Errorf("ERROR: invalid format for end room, expected 'name x y' got: %s", endRoomData)
			}
			lines.EndRoomLine = endRoomParts[0] // Сохраняем имя комнаты
			endFound = true
			i++ // Пропускаем следующую строку, так как это уже обработанная информация о комнате
		}
	}

	return startFound, endFound, nil
}

// Функция для поиска всех комнат и добавления их в lines.RoomsLines
func parseRooms(allInputLines []string, lines *shared.InputLines) error {
	for i := 1; i < len(allInputLines); i++ {
		line := strings.TrimSpace(allInputLines[i])

		// Пропускаем строки с ##start и ##end
		if strings.HasPrefix(line, "##") {
			continue
		}

		// Проверяем, что это строка с комнатой (содержит пробелы и не содержит дефис)
		parts := strings.Split(line, " ")
		if len(parts) == 3 && !strings.Contains(line, "-") {
			// Проверяем, что координаты - числа
			_, errX := strconv.Atoi(parts[1])
			_, errY := strconv.Atoi(parts[2])
			if errX == nil && errY == nil {
				// Добавляем строку комнаты в RoomsLines
				lines.RoomsLines = append(lines.RoomsLines, line)
			}
		}
	}

	return nil
}

// Функция для поиска туннелей и добавления их в lines.TunnelsLines
func parseTunnels(allInputLines []string, lines *shared.InputLines) error {
	for i := 1; i < len(allInputLines); i++ {
		line := strings.TrimSpace(allInputLines[i])

		// Пропускаем строки с ##start, ##end, и комнатами
		if strings.HasPrefix(line, "#") || strings.Contains(line, " ") {
			continue
		}

		// Проверка, что строка имеет правильный формат туннеля "room1-room2"
		tunnelParts := strings.Split(line, "-")
		if len(tunnelParts) != 2 {
			return fmt.Errorf("ERROR: invalid tunnel format, expected 'room1-room2', got: %s", line)
		}

		// Добавляем туннель в TunnelsLines
		lines.TunnelsLines = append(lines.TunnelsLines, line)
	}

	return nil
}
