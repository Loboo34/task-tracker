package models

type Status string

const (
	NOTDONE    Status = "not-done"
	Done       Status = "done"
	INPROGRESS        = "in-progress"
)

type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"task"`
	Status Status `json:"status"`
}

var Tasks = make([]Task, 0)

var NextId = 1