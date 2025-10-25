Вот эквивалент алгоритма BFS на языке Go:

```go
package main

import (
	"fmt"
)

// BFS выполняет поиск в ширину от start до end.
// graph — это отображение комнат (вершин) в их соседей.
func BFS(start, end string, graph map[string][]string) (map[string]string, map[string]int) {
	queue := []string{start}
	visited := map[string]bool{start: true}
	parent := make(map[string]string)
	distance := map[string]int{start: 0}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == end {
			break
		}

		for _, neighbor := range graph[current] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
				parent[neighbor] = current
				distance[neighbor] = distance[current] + 1
			}
		}
	}

	return parent, distance
}
```

### Пример использования:

```go
func main() {
	graph := map[string][]string{
		"A": {"B", "C"},
		"B": {"A", "D", "E"},
		"C": {"A", "F"},
		"D": {"B"},
		"E": {"B", "F"},
		"F": {"C", "E"},
	}

	parent, distance := BFS("A", "F", graph)

	fmt.Println("Parent map:", parent)
	fmt.Println("Distance map:", distance)
}
```

Хочешь, чтобы я добавил восстановление пути из `start` в `end`?
