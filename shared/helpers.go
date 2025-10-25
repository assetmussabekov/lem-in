package shared

import (
	"fmt"
)

func InputLinesLog(startLine string, lines []string) {
	fmt.Printf("*********%s*********\n", startLine)

	fmt.Print("[")
	for i, line := range lines {
		fmt.Print("\"", line, "\"")
		if i != len(lines)-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println("]")
}

func InputParsedDataLog(title string, data interface{}) {
	fmt.Printf("*********%s*********\n", title)

	switch v := data.(type) {
	case map[string]*Room:
		for name, room := range v {
			fmt.Printf("Room: %s, X: %d, Y: %d, Start: %t, End: %t\n",
				name, room.X, room.Y, room.IsStart, room.IsEnd)
		}
	case map[string][]string:
		for room, connections := range v {
			fmt.Printf("Room: %s => %v\n", room, connections)
		}
	default:
		fmt.Println("Unsupported data type")
	}
}
