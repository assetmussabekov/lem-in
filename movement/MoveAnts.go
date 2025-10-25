package movement

import (
	"fmt"
	"lem-in/shared"
	"strings"
)

// MoveAnts реализует перемещение муравьёв по путям
func MoveAnts(antDistribution []shared.AntDistribution) []string {
	// Результаты - каждый элемент массива представляет один ход со всеми перемещениями
	var results []string

	// Создаем структуру для отслеживания муравьев
	type AntPosition struct {
		AntID       int
		PathIndex   int    // Индекс пути, по которому идет муравей
		RoomIndex   int    // Текущая позиция (индекс комнаты) в пути
		CurrentRoom string // Имя текущей комнаты
	}

	// Определяем стартовое положение каждого муравья
	// Муравьи с номером i стартуют в момент времени startTime[i]
	antPositions := make(map[int]*AntPosition)

	// Подготовка очереди запуска муравьев
	type AntStart struct {
		AntID     int
		PathIndex int
		StartTime int
	}

	antStarts := []AntStart{}

	// Для каждого пути
	for pathIndex, dist := range antDistribution {
		// Для каждого муравья на этом пути
		for i, antID := range dist.AntsAssigned {
			// i - это порядковый номер муравья на этом пути
			// Рассчитываем время запуска муравья - соответствует его порядковому номеру
			// для оптимального движения
			antStarts = append(antStarts, AntStart{
				AntID:     antID,
				PathIndex: pathIndex,
				StartTime: i,
			})
		}
	}

	// Основной цикл моделирования движения
	turn := 0
	allAntsMoved := false

	// Запоминаем финишную комнату, чтобы разрешить множественный вход
	var endRoom string
	if len(antDistribution) > 0 && len(antDistribution[0].Path) > 0 {
		endRoom = antDistribution[0].Path[len(antDistribution[0].Path)-1]
	}

	// Продолжаем до тех пор, пока все муравьи не достигнут финиша
	for !allAntsMoved {
		// Список перемещений для текущего хода
		var moves []string

		// Освобождаем комнаты в начале хода
		occupiedRooms := make(map[string]bool)

		// 1. Запускаем новых муравьев с нулевой комнаты (старт), если пора
		for _, antStart := range antStarts {
			// Проверяем, пора ли запускать этого муравья
			if antStart.StartTime == turn {
				// Определяем первую комнату пути (после старта)
				path := antDistribution[antStart.PathIndex].Path
				if len(path) > 1 {
					firstRoom := path[1]

					// Проверяем, не занята ли первая комната
					if !occupiedRooms[firstRoom] {
						// Создаем нового активного муравья
						antPositions[antStart.AntID] = &AntPosition{
							AntID:       antStart.AntID,
							PathIndex:   antStart.PathIndex,
							RoomIndex:   1,
							CurrentRoom: firstRoom,
						}

						// Добавляем перемещение в текущий ход
						moves = append(moves, fmt.Sprintf("L%d-%s", antStart.AntID, firstRoom))

						// Помечаем комнату как занятую
						occupiedRooms[firstRoom] = true
					}
				}
			}
		}

		// 2. Перемещаем существующих муравьев
		// Муравьев нужно перемещать в порядке их удаления от старта,
		// чтобы избежать столкновений

		// Создаем список муравьев для сортировки
		antsToMove := make([]*AntPosition, 0, len(antPositions))
		for _, ant := range antPositions {
			antsToMove = append(antsToMove, ant)
		}

		// Сортируем муравьев по убыванию индекса комнаты
		for i := 0; i < len(antsToMove); i++ {
			for j := i + 1; j < len(antsToMove); j++ {
				if antsToMove[i].RoomIndex < antsToMove[j].RoomIndex {
					antsToMove[i], antsToMove[j] = antsToMove[j], antsToMove[i]
				}
			}
		}

		// Перемещаем муравьев в отсортированном порядке
		for _, ant := range antsToMove {
			// Исключаем муравьев, которые только что были добавлены на этом ходу
			if found := false; !found {
				for _, move := range moves {
					if strings.Contains(move, fmt.Sprintf("L%d-", ant.AntID)) {
						found = true
						break
					}
				}
				if found {
					continue
				}
			}

			// Перемещаем муравья на одну комнату вперед
			ant.RoomIndex++

			// Проверяем, не достиг ли муравей конца пути
			path := antDistribution[ant.PathIndex].Path
			if ant.RoomIndex >= len(path) {
				// Муравей достиг финиша
				delete(antPositions, ant.AntID)
				continue
			}

			// Обновляем текущую комнату муравья
			ant.CurrentRoom = path[ant.RoomIndex]

			// Проверяем, не занята ли новая комната
			// Исключение для финишной комнаты - она может принимать несколько муравьев сразу
			if !occupiedRooms[ant.CurrentRoom] || ant.CurrentRoom == endRoom {
				// Добавляем перемещение в текущий ход
				moves = append(moves, fmt.Sprintf("L%d-%s", ant.AntID, ant.CurrentRoom))

				// Помечаем комнату как занятую, если это не финишная комната
				// Финишную не помечаем, так как в неё может войти любое количество муравьев
				if ant.CurrentRoom != endRoom {
					occupiedRooms[ant.CurrentRoom] = true
				}
			}
		}

		// Если были перемещения, добавляем их в результат
		if len(moves) > 0 {
			results = append(results, strings.Join(moves, " "))
		}

		// Проверяем, закончили ли мы перемещение всех муравьев
		if len(antPositions) == 0 {
			// Проверяем, запущены ли все муравьи
			allStarted := true
			for _, antStart := range antStarts {
				if antStart.StartTime > turn {
					allStarted = false
					break
				}
			}

			if allStarted {
				allAntsMoved = true
			}
		}

		// Увеличиваем счетчик ходов
		turn++

		// Защита от бесконечного цикла
		if turn > 1000 {
			break
		}
	}

	return results
}
