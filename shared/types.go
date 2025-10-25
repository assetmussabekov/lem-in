package shared

type InputLines struct {
	AntsLine      int
	StartRoomLine string
	EndRoomLine   string
	RoomsLines    []string
	TunnelsLines  []string
}

type Room struct {
	Name    string
	X, Y    int
	IsStart bool
	IsEnd   bool
}

type InputParsedData struct {
	Ants      int
	StartRoom string
	EndRoom   string
	Rooms     map[string]*Room
	Tunnels   map[string][]string
}

type Graph map[string][]string

type Path []string
type AntPath struct {
	AntID int
	Path  Path
	Step  int
}

type AntDistribution struct {
	Path         []string // Путь (последовательность комнат)
	TotalAnts    int      // Общее количество муравьёв на этом пути
	AntsAssigned []int    // Номера муравьёв, назначенных на этот путь
}

type VisualizationData struct {
	InputData struct {
		Ants      int        `json:"Ants"`
		StartRoom string     `json:"StartRoom"`
		EndRoom   string     `json:"EndRoom"`
		Rooms     []Room     `json:"Rooms"`
		Tunnels   [][]string `json:"Tunnels"`
	} `json:"inputData"`
	Paths [][]string `json:"paths"`
	Moves []string   `json:"moves"`
}

// VisualizationResponse определяет формат данных для API-ответа
type VisualizationResponse struct {
	InputData struct {
		Ants      int        `json:"Ants"`
		StartRoom string     `json:"StartRoom"`
		EndRoom   string     `json:"EndRoom"`
		Rooms     []Room     `json:"Rooms"`   // Массив вместо map
		Tunnels   [][]string `json:"Tunnels"` // Массив пар вместо map
	} `json:"inputData"`
	Paths [][]string `json:"paths"`
	Moves []string   `json:"moves"`
}
