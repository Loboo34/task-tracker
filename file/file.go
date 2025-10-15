package file

import (
	"encoding/json"
	"fmt"
	"os"
	"track/models"
)

var fileName = "tasks.txt"


func LoadTasks() {
	data, err := os.ReadFile(fileName)
	if err != nil {
		models.Tasks = []models.Task{}
		return
	}
	json.Unmarshal(data, &models.Tasks)

	// Update nextId to the highest existing ID + 1
	//var nextId int
	highestID := 0
	for _, task := range models.Tasks {
		if task.ID > highestID {
			highestID = task.ID
		}
	}
	models.NextId = highestID + 1
}

func SaveTasks() {
	data, err := json.MarshalIndent(models.Tasks, "", " ") //""-prefix, " "-indetation for nested structs
	if err != nil {
		fmt.Println("Error saving task")
		return
	}

	os.WriteFile(fileName, data, 0644)
}
