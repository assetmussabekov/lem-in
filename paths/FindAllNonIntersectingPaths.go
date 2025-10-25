package paths

import (
	"fmt"
	"lem-in/shared"
	"sort"
)

func PathsMain(graph shared.Graph, start, end string, ants int) ([]shared.Path, error) {
	allNonIntersectingPaths, err := FindAllNonIntersectingPaths(graph, start, end)
	if err != nil {
		return nil, err
	}

	mapOfShortestPaths := GetShortestPathsByCount(allNonIntersectingPaths)
	if paths, exists := mapOfShortestPaths[ants]; exists {
		return paths, nil
	}

	// If the exact number of ants is not found, find the largest key
	maxKey := -1
	for key := range mapOfShortestPaths {
		if key > maxKey {
			maxKey = key
		}
	}

	if maxKey == -1 {
		return nil, fmt.Errorf("no path sets found")
	}

	if ants > maxKey {
		return mapOfShortestPaths[maxKey], nil
	}

	return nil, fmt.Errorf("no suitable path set found for %d ants", ants)
}

// FindAllNonIntersectingPaths находит все возможные непересекающиеся пути от start до end в графе.
func FindAllNonIntersectingPaths(graph shared.Graph, start, end string) ([][]shared.Path, error) {
	// Проверяем, есть ли стартовая и конечная вершины в графе
	if _, exists := graph[start]; !exists {
		return nil, fmt.Errorf("start vertex %s not found in graph", start)
	}
	if _, exists := graph[end]; !exists {
		return nil, fmt.Errorf("end vertex %s not found in graph", end)
	}

	// Находим все возможные пути от start до end
	paths := findAllPaths(graph, start, end)

	// Если путей нет, возвращаем пустой результат
	if len(paths) == 0 {
		return nil, nil
	}

	// Находим все комбинации непересекающихся путей
	pathSets := generateNonIntersectingPathSets(paths, start, end)

	return pathSets, nil
}

// GetShortestPathsByCount возвращает map с числом путей и массивом самых коротких путей.
// Ключи map - это строковое представление количества путей в наборе.
// Значения - это массивы наборов путей с минимальной общей длиной.
func GetShortestPathsByCount(pathSets [][]shared.Path) map[int][]shared.Path {
	// Create a map to group path sets by their count
	pathsByCount := make(map[int][][]shared.Path)

	// Group path sets by their count
	for _, pathSet := range pathSets {
		count := len(pathSet)
		pathsByCount[count] = append(pathsByCount[count], pathSet)
	}

	// Create the resulting map
	result := make(map[int][]shared.Path)

	// For each count, find the shortest path sets
	for count, sets := range pathsByCount {
		// Skip if there are no sets with this count
		if len(sets) == 0 {
			continue
		}

		// Find the minimum total length of paths
		minTotalLength := calculateTotalLength(sets[0])
		for _, set := range sets {
			totalLength := calculateTotalLength(set)
			if totalLength < minTotalLength {
				minTotalLength = totalLength
			}
		}

		// Select only the sets with the minimum total length
		var shortestSets [][]shared.Path
		// Add sets with uniqueness check
		pathSignatures := make(map[string]bool)

		for _, set := range sets {
			totalLength := calculateTotalLength(set)
			if totalLength == minTotalLength {
				// Create a signature for the path set
				signature := createPathSetSignature(set)

				// Skip if this set is already added
				if !pathSignatures[signature] {
					pathSignatures[signature] = true
					shortestSets = append(shortestSets, set)
				}
			}
		}

		// Select the best path set
		var bestPathSet []shared.Path

		// Special handling for the case with one path
		if count == 1 {
			// If multiple options, choose the shortest path
			if len(shortestSets) > 1 {
				shortestPath := shortestSets[0]
				shortestLength := len(shortestPath[0])

				for _, pathSet := range shortestSets {
					if len(pathSet[0]) < shortestLength {
						shortestPath = pathSet
						shortestLength = len(pathSet[0])
					}
				}

				bestPathSet = shortestPath
			} else if len(shortestSets) == 1 {
				// If only one option, use it
				bestPathSet = shortestSets[0]
			}
		} else {
			// For cases with multiple paths, take the first suitable set
			// In the current logic, all shortestSets have the same total length
			if len(shortestSets) > 0 {
				bestPathSet = shortestSets[0]
			}
		}

		// Add to result with the count as the key
		if len(bestPathSet) > 0 {
			result[count] = bestPathSet
		}
	}

	return result
}

// createPathSetSignature создает строковую подпись для набора путей
// для определения уникальности наборов
func createPathSetSignature(pathSet []shared.Path) string {
	// Сортируем пути для консистентной подписи
	sortedPaths := make([]string, len(pathSet))

	for i, path := range pathSet {
		// Преобразуем каждый путь в строку
		pathString := ""
		for _, vertex := range path {
			pathString += vertex + "-"
		}
		sortedPaths[i] = pathString
	}

	// Сортируем строки путей
	sort.Strings(sortedPaths)

	// Объединяем в одну строку
	signature := ""
	for _, p := range sortedPaths {
		signature += p + "|"
	}

	return signature
}

// findAllPaths находит все возможные пути от start до end с помощью DFS.
func findAllPaths(graph shared.Graph, start, end string) []shared.Path {
	var result []shared.Path
	visited := make(map[string]bool)
	currentPath := []string{start}
	dfs(graph, start, end, visited, currentPath, &result)
	return result
}

// dfs выполняет поиск в глубину для нахождения всех путей.
func dfs(graph shared.Graph, current, end string, visited map[string]bool, currentPath []string, result *[]shared.Path) {
	if current == end {
		// Сохраняем копию текущего пути
		pathCopy := make([]string, len(currentPath))
		copy(pathCopy, currentPath)
		*result = append(*result, pathCopy)
		return
	}

	visited[current] = true
	for _, neighbor := range graph[current] {
		if !visited[neighbor] {
			currentPath = append(currentPath, neighbor)
			dfs(graph, neighbor, end, visited, currentPath, result)
			currentPath = currentPath[:len(currentPath)-1]
		}
	}
	visited[current] = false
}

// generateNonIntersectingPathSets генерирует все возможные наборы непересекающихся путей.
func generateNonIntersectingPathSets(paths []shared.Path, start, end string) [][]shared.Path {
	var result [][]shared.Path
	usedVertices := make(map[string]bool)
	currentSet := []shared.Path{}

	// Сортируем пути по длине для оптимизации (короткие пути предпочтительнее)
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	// Вызываем новую функцию для поиска максимальных наборов
	findMaximalPathSets(paths, 0, usedVertices, start, end, currentSet, &result)

	return result
}

// findMaximalPathSets находит только максимальные наборы непересекающихся путей
func findMaximalPathSets(paths []shared.Path, index int, usedVertices map[string]bool, start, end string, currentSet []shared.Path, result *[][]shared.Path) {
	// Если дошли до конца всех путей, добавляем набор в результат
	if index >= len(paths) {
		if len(currentSet) > 0 {
			setCopy := make([]shared.Path, len(currentSet))
			copy(setCopy, currentSet)
			*result = append(*result, setCopy)
		}
		return
	}

	// Пробуем добавить текущий путь к набору
	path := paths[index]
	if isNonIntersecting(path, usedVertices, start, end) {
		// Добавляем вершины пути в использованные
		for _, vertex := range path {
			if vertex != start && vertex != end {
				usedVertices[vertex] = true
			}
		}
		currentSet = append(currentSet, path)

		// Рекурсивно переходим к следующему пути
		findMaximalPathSets(paths, index+1, usedVertices, start, end, currentSet, result)

		// Удаляем вершины пути из использованных (backtracking)
		for _, vertex := range path {
			if vertex != start && vertex != end {
				delete(usedVertices, vertex)
			}
		}
		currentSet = currentSet[:len(currentSet)-1]
	}

	// Пробуем пропустить текущий путь
	findMaximalPathSets(paths, index+1, usedVertices, start, end, currentSet, result)
}

// isNonIntersecting проверяет, не пересекается ли путь с уже использованными вершинами.
func isNonIntersecting(path shared.Path, usedVertices map[string]bool, start, end string) bool {
	for _, vertex := range path {
		if vertex != start && vertex != end && usedVertices[vertex] {
			return false
		}
	}
	return true
}

// calculateTotalLength рассчитывает общую длину всех путей в наборе
func calculateTotalLength(pathSet []shared.Path) int {
	totalLength := 0
	for _, path := range pathSet {
		totalLength += len(path)
	}
	return totalLength
}
