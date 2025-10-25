package main

import (
	"encoding/json"
	"fmt"
	"lem-in/balancer"
	"lem-in/graph"
	"lem-in/log"
	"lem-in/movement"
	"lem-in/parser"
	"lem-in/paths"
	"lem-in/shared"
	"net/http"
	"os"
	"sort"
	"sync"
)

var (
	vizData     shared.VisualizationData
	vizDataLock sync.RWMutex
)

func main() {
	// Создаём WaitGroup для ожидания завершения сервера
	var wg sync.WaitGroup
	wg.Add(1)

	// Запускаем HTTP сервер в отдельной горутине
	go func() {
		defer wg.Done()
		startServer()
	}()

	// Выполняем основную логику программы
	runMainLogic()

	// Ожидаем завершения сервера (или держим программу активной)
	// fmt.Println("Программа работает, сервер доступен на порту 8080...")
	wg.Wait()
}

func startServer() {
	// Обработчик для отправки данных визуализации
	http.HandleFunc("/api/visualization", func(w http.ResponseWriter, r *http.Request) {
		vizDataLock.RLock()
		defer vizDataLock.RUnlock()

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*") // Разрешаем CORS

		if err := json.NewEncoder(w).Encode(vizData); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	// Запускаем сервер на порту 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// fmt.Printf("Сервер запущен на порту %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
	}
}

func runMainLogic() {
	// ### **1. Парсинг входных данных**
	inputData, _, err := parser.ParserMain()
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	// ### **2. Построение Graph**
	ourGraph, err := graph.BuildGraph(inputData.Rooms, inputData.Tunnels)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	// ### **3. Поиск всех кратчайших непересекающихся путей (Disjoint BFS)**
	paths, err := paths.PathsMain(ourGraph, inputData.StartRoom, inputData.EndRoom, inputData.Ants)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// ### **4. Распределение муравьёв по путям (Load Balancing)**
	// Convert []shared.Path to [][]string
	pathsAsStringSlice := make([][]string, len(paths))
	for i, path := range paths {
		pathsAsStringSlice[i] = path
	}
	antDistribution, _ := balancer.BalanceAnts(pathsAsStringSlice, inputData.Ants)
	if antDistribution == nil {
		fmt.Println("Error: No valid ant distribution found")
		return
	}

	// ### **5. Перемещение муравьёв по путям**
	moves := movement.MoveAnts(antDistribution)

	// ### **6. Вывод результата в стандартном формате**
	log.PrintExactFormatResult(inputData, moves)

	// ### **7. Сохраняем данные для визуализации**
	vizDataLock.Lock()
	response := shared.VisualizationResponse{
		Paths: pathsAsStringSlice, // Use converted paths
		Moves: moves,
	}
	response.InputData.Ants = inputData.Ants
	response.InputData.StartRoom = inputData.StartRoom
	response.InputData.EndRoom = inputData.EndRoom

	// Преобразуем Rooms из map[string]*Room в []Room
	response.InputData.Rooms = make([]shared.Room, 0, len(inputData.Rooms))
	for _, room := range inputData.Rooms {
		response.InputData.Rooms = append(response.InputData.Rooms, *room) // Разыменовываем указатель
	}

	// Сортируем комнаты для предсказуемого порядка (опционально)
	sort.Slice(response.InputData.Rooms, func(i, j int) bool {
		return response.InputData.Rooms[i].Name < response.InputData.Rooms[j].Name
	})

	// Преобразуем Tunnels из map[string][]string в [][]string
	response.InputData.Tunnels = make([][]string, 0)
	seen := make(map[string]bool) // Для избежания дублирования туннелей
	for room1, connections := range inputData.Tunnels {
		for _, room2 := range connections {
			key := room1 + "-" + room2
			reverseKey := room2 + "-" + room1
			if !seen[key] && !seen[reverseKey] {
				response.InputData.Tunnels = append(response.InputData.Tunnels, []string{room1, room2})
				seen[key] = true
				// fmt.Printf("Added tunnel: %s-%s\n", room1, room2) // Отладка
			}
		}
	}

	vizData = shared.VisualizationData{
		InputData: response.InputData,
		Paths:     response.Paths,
		Moves:     response.Moves,
	}
	vizDataLock.Unlock()
}
