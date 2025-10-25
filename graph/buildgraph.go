package graph

import (
	"fmt"
	"lem-in/shared"
)

// BuildGraph строит граф на основе комнат и туннелей
func BuildGraph(rooms map[string]*shared.Room, tunnels map[string][]string) (shared.Graph, error) {
	graph := make(shared.Graph)

	// Инициализация графа для всех комнат
	for name := range rooms {
		graph[name] = []string{}
	}

	// Копируем связи из tunnels в graph
	for room, neighbors := range tunnels {
		// Проверка существования комнаты
		if _, exists := rooms[room]; !exists {
			return nil, fmt.Errorf("unknown room: %s", room)
		}

		// Копируем список соседей
		graph[room] = make([]string, len(neighbors))
		copy(graph[room], neighbors)
	}

	return graph, nil
}
