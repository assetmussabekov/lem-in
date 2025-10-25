package balancer

import (
	"lem-in/shared"
)

// BalanceAnts распределяет муравьёв по путям оптимальным образом
func BalanceAnts(paths [][]string, totalAnts int) ([]shared.AntDistribution, int) {
	if len(paths) == 0 || totalAnts <= 0 {
		return nil, 0
	}

	// Сортируем пути по длине (самые короткие в начале)
	sortPathsByLength(paths)

	// Создаем структуру для распределения
	distribution := make([]shared.AntDistribution, len(paths))
	for i, path := range paths {
		distribution[i] = shared.AntDistribution{
			Path:         path,
			TotalAnts:    0,
			AntsAssigned: []int{},
		}
	}

	// Определяем задержку для каждого пути (насколько он длиннее самого короткого)
	delays := make([]int, len(paths))
	for i := range paths {
		// Задержка - это разница в длине пути (в количестве переходов)
		delays[i] = len(paths[i]) - len(paths[0])
	}

	// Определяем минимальное количество ходов
	minTurns := calculateMinTurns(paths, totalAnts)

	// Пока у нас есть муравьи для распределения
	antID := 1

	// Чередуем пути при распределении муравьев
	// Начинаем с самого короткого пути (0)
	currentPathIndex := 0

	for antID <= totalAnts {
		// Проверяем, может ли муравей пойти по текущему пути
		// Муравей может пойти по пути, если он успеет дойти до конца за minTurns ходов
		// Это значит, что он должен выйти со старта не позже чем на (minTurns - pathLength + 1) ходу
		pathLength := len(paths[currentPathIndex]) - 1 // -1, т.к. количество переходов = кол-во комнат - 1
		maxAntsOnPath := minTurns - pathLength + 1

		// Если на этом пути уже достаточно муравьев, переходим к следующему пути
		if distribution[currentPathIndex].TotalAnts >= maxAntsOnPath {
			currentPathIndex = (currentPathIndex + 1) % len(paths)
			continue
		}

		// Добавляем муравья на текущий путь
		distribution[currentPathIndex].TotalAnts++
		distribution[currentPathIndex].AntsAssigned = append(distribution[currentPathIndex].AntsAssigned, antID)
		antID++

		// Переходим к следующему пути
		currentPathIndex = (currentPathIndex + 1) % len(paths)
	}

	return distribution, minTurns
}

// sortPathsByLength сортирует пути по длине (самые короткие в начале)
func sortPathsByLength(paths [][]string) {
	// Сортировка вставками (для небольшого количества путей достаточно эффективна)
	for i := 1; i < len(paths); i++ {
		current := paths[i]
		j := i - 1
		for j >= 0 && len(paths[j]) > len(current) {
			paths[j+1] = paths[j]
			j--
		}
		paths[j+1] = current
	}
}

// calculateMinTurns вычисляет минимальное количество ходов, необходимое для перемещения всех муравьёв
func calculateMinTurns(paths [][]string, totalAnts int) int {
	if len(paths) == 0 || totalAnts <= 0 {
		return 0
	}

	// Бинарный поиск для нахождения минимального числа ходов
	left := len(paths[0]) - 1 // Минимальное количество ходов = длина кратчайшего пути - 1
	right := left + totalAnts // Максимальное количество ходов (все муравьи идут по одному пути)

	for left < right {
		mid := left + (right-left)/2
		if isPossible(paths, totalAnts, mid) {
			right = mid
		} else {
			left = mid + 1
		}
	}

	return left
}

// isPossible проверяет, возможно ли перевести всех муравьёв за заданное количество ходов
func isPossible(paths [][]string, totalAnts int, turns int) bool {
	antsDistributed := 0

	for _, path := range paths {
		pathLength := len(path) - 1 // -1, так как количество переходов = кол-во комнат - 1

		// Для каждого пути вычисляем, сколько муравьёв можно пустить,
		// чтобы все успели дойти до конца за turns ходов
		antsOnPath := turns - pathLength + 1

		// Если antsOnPath <= 0, то по этому пути нельзя пустить ни одного муравья
		if antsOnPath > 0 {
			antsDistributed += antsOnPath
		}
	}

	// Если распределили как минимум totalAnts муравьёв, значит это возможно
	return antsDistributed >= totalAnts
}
