package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Task struct {
	Id          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

const fileName = "tasks.json"

func loadTasks() []Task {
	_, err := os.Stat(fileName)

	if os.IsNotExist(err) {
		return []Task{}
	}

	data, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return []Task{}
	}

	if len(data) == 0 {
		return []Task{}
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return []Task{}
	}

	return tasks
}

func saveTasks(tasks []Task) {
	data, err := json.Marshal(tasks)
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
		return
	}

	err = os.WriteFile(fileName, data, 0644)
	if err != nil {
		fmt.Println("Error saving file:", err)
	}
}

func genNextId(tasks []Task) int {
	maxId := 0

	for _, task := range tasks {
		if task.Id > maxId {
			maxId = task.Id
		}
	}

	return maxId + 1
}

func addTask(description string) {
	tasks := loadTasks()

	task := Task{
		Id:          genNextId(tasks),
		Description: description,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	tasks = append(tasks, task)
	saveTasks(tasks)

	fmt.Printf("Task added successfully (ID: %d)\n", task.Id)
}

func updateTask(id int, newDescription string) {
	tasks := loadTasks()

	for i := range tasks {
		if tasks[i].Id == id {
			tasks[i].Description = newDescription
			tasks[i].UpdatedAt = time.Now()

			saveTasks(tasks)
			fmt.Println("Task updated successfully")
			return
		}
	}

	fmt.Println("Task not found")
}

func deleteTask(id int) {
	tasks := loadTasks()
	newTasks := []Task{}

	found := false

	for _, task := range tasks {
		if task.Id == id {
			found = true
			continue
		}
		newTasks = append(newTasks, task)
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	saveTasks(newTasks)
	fmt.Println("Task deleted successfully")
}

func markTask(id int, status string) {
	tasks := loadTasks()

	for i := range tasks {
		if tasks[i].Id == id {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now()

			saveTasks(tasks)
			fmt.Println("Task updated successfully")
			return
		}
	}

	fmt.Println("Task not found")
}

func listTasks(filter string) {
	tasks := loadTasks()

	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return
	}

	for _, task := range tasks {
		if filter == "" || task.Status == filter {
			fmt.Printf("ID: %d\n", task.Id)
			fmt.Printf("Description: %s\n", task.Description)
			fmt.Printf("Status: %s\n", task.Status)
			fmt.Printf("Created At: %s\n", task.CreatedAt.Format(time.RFC1123))
			fmt.Printf("Updated At: %s\n", task.UpdatedAt.Format(time.RFC1123))
			fmt.Println("------------------------")
		}
	}
}

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("task-cli add \"task description\"")
		fmt.Println("task-cli update <id> \"new description\"")
		fmt.Println("task-cli delete <id>")
		fmt.Println("task-cli mark-done <id>")
		fmt.Println("task-cli mark-in-progress <id>")
		fmt.Println("task-cli list [status]")
		return
	}

	command := args[1]

	switch command {

	case "add":
		if len(args) < 3 {
			fmt.Println("Please provide task description")
			return
		}
		addTask(args[2])

	case "update":
		if len(args) < 4 {
			fmt.Println("Usage: task-cli update <id> \"new description\"")
			return
		}

		id, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}

		updateTask(id, args[3])

	case "delete":
		if len(args) < 3 {
			fmt.Println("Usage: task-cli delete <id>")
			return
		}

		id, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}

		deleteTask(id)

	case "mark-done":
		if len(args) < 3 {
			fmt.Println("Usage: task-cli mark-done <id>")
			return
		}

		id, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}

		markTask(id, "done")

	case "mark-in-progress":
		if len(args) < 3 {
			fmt.Println("Usage: task-cli mark-in-progress <id>")
			return
		}

		id, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}

		markTask(id, "in-progress")

	case "list":
		if len(args) == 3 {
			listTasks(args[2]) // done / todo / in-progress
		} else {
			listTasks("")
		}

	default:
		fmt.Println("Invalid command")
	}
}
