package model

type Task struct {
	Type   string   `json:"Type"`
	Title  string   `json:"Title"`
	Day    []string `json:"Day"`
	Hour   int      `json:"Hour"`
	Minute int      `json:"Minute"`
}
