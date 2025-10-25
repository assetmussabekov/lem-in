package log

import (
	"encoding/json"
	"fmt"
	"lem-in/shared"
	"strings"
)

// PrintExactFormatResult выводит результат точно в требуемом формате из примера
// и сохраняет данные для визуализации
func PrintExactFormatResult(inputData shared.InputParsedData, moves []string) {
	// 1. Выводим количество муравьев
	fmt.Println(inputData.Ants)

	// 2. Выводим start комнату
	fmt.Println("##start")
	startRoom := inputData.Rooms[inputData.StartRoom]
	fmt.Printf("%s %d %d\n", startRoom.Name, startRoom.X, startRoom.Y)

	// 3. Выводим end комнату
	fmt.Println("##end")
	endRoom := inputData.Rooms[inputData.EndRoom]
	fmt.Printf("%s %d %d\n", endRoom.Name, endRoom.X, endRoom.Y)

	// 4. Выводим остальные комнаты
	for name, room := range inputData.Rooms {
		if name != inputData.StartRoom && name != inputData.EndRoom {
			fmt.Printf("%s %d %d\n", room.Name, room.X, room.Y)
		}
	}

	// 5. Выводим туннели (без дубликатов)
	printedTunnels := make(map[string]bool)
	for room, connections := range inputData.Tunnels {
		for _, connectedRoom := range connections {
			// Создаем уникальный ключ для туннеля
			tunnelKey := getTunnelKey(room, connectedRoom)

			if !printedTunnels[tunnelKey] {
				fmt.Printf("%s-%s\n", room, connectedRoom)
				printedTunnels[tunnelKey] = true
			}
		}
	}

	// 6. Пустая строка между входными данными и результатом
	fmt.Println()

	// 7. Выводим результаты перемещений муравьев
	fmt.Println(strings.Join(moves, "\n"))
}

// LogAsJSON преобразует данные в JSON и логирует их в консоль
func LogAsJSON(inputData shared.InputParsedData, disjointPaths [][]string, moves []string) {
	// Создаем структуру для JSON
	data := struct {
		InputData shared.InputParsedData `json:"inputData"`
		Paths     [][]string             `json:"paths"`
		Moves     []string               `json:"moves"`
	}{
		InputData: inputData,
		Paths:     disjointPaths,
		Moves:     moves,
	}

	// Преобразуем в JSON
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Println("Ошибка при преобразовании в JSON:", err)
		return
	}

	// Выводим JSON в консоль
	fmt.Println("\n--- JSON DATA ---")
	fmt.Println(string(jsonData))
	fmt.Println("--- END JSON DATA ---")
}

// getTunnelKey создает уникальный ключ для туннеля, сортируя имена комнат
func getTunnelKey(room1, room2 string) string {
	if room1 < room2 {
		return room1 + "-" + room2
	}
	return room2 + "-" + room1
}