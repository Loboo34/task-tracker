package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"track/crud"
	"track/file"
	"track/models"
	//"track/requests"
)

func main() {
	// requests.Server()
	file.LoadTasks()
	//welcome section
	fmt.Println("MEN, Welcome to your task tracker")
	//fmt.Println("what can i do for you")
	

	//getTasks()


	for {

		fmt.Println("What would you like to do?")
		fmt.Println("Add, Delete or Update task")
		scanner := bufio.NewScanner(os.Stdin)

		fmt.Print(">")
		scanner.Scan()
		input := scanner.Text()
		parts := strings.Fields(input)

		if len(parts) == 0 {
			continue
		}

		command := parts[0]

		command = strings.ToLower(command)

		switch command {
		case "add":
			if len(parts) < 2 {
				fmt.Println("Usage: add <task>")
				continue
			}
			title := strings.Join(parts[1:], " ")
			crud.AddTask(title)

		case "update":
			if len(parts) < 2 {
				fmt.Println("Usage: update <task id> <new task>")
				continue
			}
			idStr := parts[1]
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("invalid id")
			}

			title := strings.Join(parts[2:], " ")

			crud.UpdateTask(id, title)

		case "status":
			if len(parts) < 2 {
				fmt.Println("Usage: status <task id> <status>(done, in-progress, not-done)")
			}
			idStr := parts[1]
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("invalid id")
			}
			newStatus := strings.Join(parts[2:], " ")
			crud.UpdateStatus(id, newStatus)
		case "delete":
			if len(parts) < 2 {
				fmt.Println("Usage: delete <task id>")
				continue
			}
			idStr := parts[1]

			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("invalid id")
			}
			crud.DeleteTask(id)
		case "ls":
			getTasks()
		case "help":
			help()
		case "exit":
			fmt.Println("BYE BYE!!!!")
			return
		default:
			fmt.Println("Invalid command")
		}

	}
	

}

// get all tasks
func getTasks() {
	if len(models.Tasks) == 0 {
		fmt.Println("No taks found")
		return
	}

	fmt.Println("Current Tasks:")
	for _, task := range models.Tasks {
		fmt.Printf(" ID: %v, Title: %v, Status: %v\n", task.ID, task.Title, task.Status)
	}

}

func help() {
	const help = `
Welcome to the task CLI – quick reference
==========================================

COMMANDS
  add     <task>                 create new task
  update  <task-id> <new-task>   edit task text
  status  <task-id> <status>     change status (done | in-progress | not-done)
  delete  <task-id>              remove task
  ls                           show all tasks
  exit                           leave the program

EXAMPLES
  add "Buy milk"
  status 3 done
  update 2 "Buy whole milk"
`
	fmt.Print(help)
}

// func userInput(choice string) []string {
// 	scanner := bufio.NewScanner(os.Stdin)

// 	fmt.Print(">")
// 	scanner.Scan()
// 	input := scanner.Text()
// 	parts := strings.Fields(input)

// 	// if len(parts) == 0{
// 	// 	continue
// 	// }

// 	choice = parts[0]

// 	return parts
// }

// func getUserInput(choice string) (string, error) {
// 	reader := bufio.NewReader(os.Stdin)
// 	var title string

// 	switch choice {
// 	case "add":
// 		fmt.Println("Enter task")
// 	case "delete":
// 		fmt.Println("Enter id of task you want to delete")
// 	case "update":
// 		fmt.Println("Enter id of task you want to update")
// 	case "status":
// 		fmt.Println("Enter id of task you want to update")
// 	default:

// 		fmt.Println("invalid input")
// 	}
// 	title, err := reader.ReadString('\n') //reads everything the user enters including \n
// 	if err != nil {
// 		return "", err
// 	}

// 	title = strings.TrimSpace(title) //cleans input(removing any trailing spaces)

// 	if title == "" {
// 		return "", fmt.Errorf("task can not be empty")
// 	}

// 	return title, nil
// }

// choice, err := reader.ReadString('\n')
// if err != nil {
// 	fmt.Println("Error reading input")
// 	continue
// }
// choice = strings.ToLower(strings.TrimSpace(choice))

// switch choice {
// case "add":
// 	title, err := getUserInput(choice)
// 	if err != nil {
// 		fmt.Println("Error:", err)
// 		break
// 	}
// 	addTask(title)
// case "delete":
// 	idStr, err := getUserInput(choice)
// 	if err != nil {
// 		fmt.Println("Error:", err)
// 		break
// 	}

// 	id, err := strconv.Atoi(idStr) //ASCII to int ie "4"-4()
// 	if err != nil {
// 		fmt.Println("Error: Invalid id")
// 		break
// 	}
// 	deleteTask(id)
// case "update":
// 	idStr, err := getUserInput(choice)
// 	if err != nil {
// 		fmt.Println("Error:", err)
// 		break
// 	}

// 	id, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		fmt.Println("Error: Invalid id")
// 	}
// 	updateTask(id, choice)
// case "status":
// 	idStr, err := getUserInput(choice)
// 	if err != nil {
// 		fmt.Println("Erroe", err)
// 	}
// 	id, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		fmt.Println("invalid id")
// 	}
// 	updateStatus(id)
// default:
// 	fmt.Println("Invalid choice")
// }
