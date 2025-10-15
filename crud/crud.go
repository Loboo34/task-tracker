package crud

import (
	"fmt"
	"strings"
	"track/file"
	"track/models"
)

// add tasks to list
func AddTask(title string) (models.Task, bool) {

	var data = models.Task{
		ID:     models.NextId,
		Title:  title,
		Status: models.Status(models.NOTDONE),
	}
	if data.Title == ""{
		fmt.Println("Titlte can not be empty")
		return models.Task{}, true
	}

	//data.Title = strings.ToLower(title)
	for _, task := range models.Tasks {
		if strings.EqualFold(task.Title, data.Title) {
			fmt.Println("Task already exists")
			return models.Task{}, true
		}
	}

	models.Tasks = append(models.Tasks, data)

	file.SaveTasks()
	models.NextId++
	fmt.Printf("%v has been added succesfully\n", data.Title)

	return data, false
}

// update the tasks in the list
func UpdateTask(id int, title string) bool {
	//var newTitle string
	index := -1

	for i, task := range models.Tasks {
		if task.ID == id {
			index = i
			break
		}
	}

	if index != -1 {
		//newTitle := title
		for _, task := range models.Tasks {
			if strings.EqualFold(task.Title, title) {
				fmt.Printf("%v task already exists\n", title)
				return true
			}
		}
		previousTask := models.Tasks[index].Title //save task before update
		models.Tasks[index].Title = title
		file.SaveTasks()
		fmt.Printf("%v updated to: %v\n", previousTask, title)
	} else {
		fmt.Println("Task not found")
	}
	return false
}

// update status
func UpdateStatus(id int, newStatus string) {
	index := -1

	for i, task := range models.Tasks {
		if task.ID == id {
			index = i
			break
		}
	}

	if index != -1 {

		newStatus = strings.ToLower(strings.TrimSpace(newStatus))

		// Validate the new status
		switch newStatus {
		case string(models.NOTDONE), string(models.Done), string(models.INPROGRESS):
			oldStatus := models.Tasks[index].Status
			models.Tasks[index].Status = models.Status(newStatus)
			file.SaveTasks()
			fmt.Printf("Task ID %d status updated from '%v' to '%v'\n", id, oldStatus, newStatus)
		default:
			fmt.Println("Invalid status. Please enter 'not-done', 'done', or 'in-progress'.")
		}
	} else {
		fmt.Println("Task not found")
	}

}

// delete tasks from list
func DeleteTask(id int) {
	//getTasks()
	index := -1

	for i, task := range models.Tasks {
		if task.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		fmt.Printf("Task with id:'%v' not found in the list.\n", id)
		//return nil
	}
	if len(models.Tasks) == 0 {
		fmt.Println("No task to be found")
	}
	if index < 0 || index >= len(models.Tasks) {
		fmt.Println("invalid index")
		return
	}

	deletedTask := models.Tasks[index] //save task before deleting

	models.Tasks = append(models.Tasks[:index], models.Tasks[index+1:]...)
	file.SaveTasks()
	fmt.Printf("Deleted %v from list:\n", deletedTask)
	//return nil
}
