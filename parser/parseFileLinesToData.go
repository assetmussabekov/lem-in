package parser

import (
	"fmt" // используем псевдоним c вместо core
	"lem-in/shared"
	"strconv"
	"strings"
)

func parseFileLinesToData(fileLines *shared.InputLines) (shared.InputParsedData, error) {
	var parsedData shared.InputParsedData

	// Инициализируем структуры данных
	parsedData.Rooms = make(map[string]*shared.Room)
	parsedData.Tunnels = make(map[string][]string)

	// 1. Проверка на наличие стартовой и конечной комнат
	if fileLines.StartRoomLine == "" {
		return parsedData, fmt.Errorf("ERROR: invalid data format, no start room found")
	}
	if fileLines.EndRoomLine == "" {
		return parsedData, fmt.Errorf("ERROR: invalid data format, no end room found")
	}

	// 2. Парсим основные данные
	parsedData.Ants = fileLines.AntsLine
	parsedData.StartRoom = fileLines.StartRoomLine
	parsedData.EndRoom = fileLines.EndRoomLine

	// 3. Проверка на совпадение имен стартовой и конечной комнат
	if parsedData.StartRoom == parsedData.EndRoom {
		return parsedData, fmt.Errorf("ERROR: invalid data format, start and end rooms cannot be the same")
	}

	// 4. Парсим все комнаты
	roomsFound := make(map[string]bool)  // Для проверки дубликатов имен
	coordsFound := make(map[string]bool) // Для проверки дубликатов координат

	for _, line := range fileLines.RoomsLines {
		// Пропускаем комментарии
		if strings.HasPrefix(line, "#") {
			continue
		}

		// Пропускаем строки туннелей
		if strings.Contains(line, "-") && !strings.Contains(line, " ") {
			continue
		}

		parts := strings.Split(line, " ")
		if len(parts) != 3 {
			continue // Пропускаем некорректные форматы комнат
		}

		roomName := parts[0]

		// Проверка на валидность имени комнаты
		if strings.HasPrefix(roomName, "L") || strings.HasPrefix(roomName, "#") {
			return parsedData, fmt.Errorf("ERROR: invalid data format, room name cannot start with 'L' or '#': %s", roomName)
		}

		// Проверка на наличие пробелов в имени
		if strings.Contains(roomName, " ") {
			return parsedData, fmt.Errorf("ERROR: invalid data format, room name cannot contain spaces: %s", roomName)
		}

		// Проверка на дубликаты имен комнат
		if roomsFound[roomName] {
			return parsedData, fmt.Errorf("ERROR: invalid data format, duplicate room name: %s", roomName)
		}
		roomsFound[roomName] = true

		// Проверяем, что координаты - числа
		x, errX := strconv.Atoi(parts[1])
		y, errY := strconv.Atoi(parts[2])
		if errX != nil || errY != nil {
			return parsedData, fmt.Errorf("ERROR: invalid data format, room coordinates must be integers: %s", line)
		}

		// Проверка на дубликаты координат
		coordKey := fmt.Sprintf("%d,%d", x, y)
		if coordsFound[coordKey] {
			return parsedData, fmt.Errorf("ERROR: invalid data format, duplicate room coordinates: %s", coordKey)
		}
		coordsFound[coordKey] = true

		// Создаем структуру комнаты
		room := &shared.Room{
			Name:    roomName,
			X:       x,
			Y:       y,
			IsStart: roomName == fileLines.StartRoomLine,
			IsEnd:   roomName == fileLines.EndRoomLine,
		}

		// Добавляем комнату в карту комнат
		parsedData.Rooms[roomName] = room
	}

	// 5. Проверяем, что start и end комнаты найдены в списке комнат
	if _, exists := parsedData.Rooms[parsedData.StartRoom]; !exists {
		return parsedData, fmt.Errorf("ERROR: invalid data format, start room '%s' not found in room definitions", parsedData.StartRoom)
	}
	if _, exists := parsedData.Rooms[parsedData.EndRoom]; !exists {
		return parsedData, fmt.Errorf("ERROR: invalid data format, end room '%s' not found in room definitions", parsedData.EndRoom)
	}

	// 6. Парсим туннели
	tunnelSet := make(map[string]bool) // Для проверки дубликатов туннелей

	for _, line := range fileLines.TunnelsLines {
		// Пропускаем комментарии
		if strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Split(line, "-")
		if len(parts) != 2 {
			return parsedData, fmt.Errorf("ERROR: invalid data format, tunnel must be in format 'room1-room2': %s", line)
		}

		room1, room2 := parts[0], parts[1]

		// Проверка на туннель в ту же комнату
		if room1 == room2 {
			return parsedData, fmt.Errorf("ERROR: invalid data format, tunnel cannot connect room to itself: %s", line)
		}

		// Проверяем, что обе комнаты существуют
		if _, exists := parsedData.Rooms[room1]; !exists {
			return parsedData, fmt.Errorf("ERROR: invalid data format, tunnel connects to non-existent room: %s", room1)
		}
		if _, exists := parsedData.Rooms[room2]; !exists {
			return parsedData, fmt.Errorf("ERROR: invalid data format, tunnel connects to non-existent room: %s", room2)
		}

		// Проверка на дубликаты туннелей
		tunnelKey1 := fmt.Sprintf("%s-%s", room1, room2)
		tunnelKey2 := fmt.Sprintf("%s-%s", room2, room1)
		if tunnelSet[tunnelKey1] || tunnelSet[tunnelKey2] {
			return parsedData, fmt.Errorf("ERROR: invalid data format, duplicate tunnel: %s", line)
		}
		tunnelSet[tunnelKey1] = true
		tunnelSet[tunnelKey2] = true

		// Добавляем туннель в обе стороны (неориентированный граф)
		parsedData.Tunnels[room1] = append(parsedData.Tunnels[room1], room2)
		parsedData.Tunnels[room2] = append(parsedData.Tunnels[room2], room1)
	}

	// 7. Проверяем, что есть хотя бы один туннель
	if len(parsedData.Tunnels) == 0 {
		return parsedData, fmt.Errorf("ERROR: invalid data format, no valid tunnels found")
	}

	// 8. Проверяем, что существует путь от старта до финиша
	if !isPathExists(parsedData.StartRoom, parsedData.EndRoom, parsedData.Tunnels) {
		return parsedData, fmt.Errorf("ERROR: no path exists from start room to end room")
	}

	return parsedData, nil
}

func isPathExists(start, end string, tunnels map[string][]string) bool {
	visited := make(map[string]bool)
	queue := []string{start}
	visited[start] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == end {
			return true
		}

		for _, neighbor := range tunnels[current] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return false
}
