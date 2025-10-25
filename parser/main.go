package parser

import (
	"fmt"
	"lem-in/shared"
	"os"
)

func ParserMain() (shared.InputParsedData, *shared.InputLines, error) {
	// Проверка аргументов
	if len(os.Args) != 2 {
		return shared.InputParsedData{}, nil, fmt.Errorf("program takes argument (fileName)")
	}

	filename := os.Args[1]

	// GetFileData читает все строки из файла и возвращает их в виде структуры InputLines
	fileLines, err := getFileLines(filename)
	if err != nil {
		return shared.InputParsedData{}, nil, err
	}

	// Парсим строки в структуру InputParsedData
	inputData, err := parseFileLinesToData(fileLines)
	if err != nil {
		return shared.InputParsedData{}, nil, err
	}

	// fmt.Println("Ants =>", fileLines.AntsLine)
	// fmt.Println("StartRoom Name => ", fileLines.StartRoomLine)
	// fmt.Println("EndRoom Name => ", fileLines.EndRoomLine)
	// shared.InputLinesLog("Rooms Lines", fileLines.RoomsLines)
	// shared.InputLinesLog("Tunnels Lines", fileLines.TunnelsLines)

	// Возвращаем и данные, и строки ввода
	return inputData, fileLines, nil
}
