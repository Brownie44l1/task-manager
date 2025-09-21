package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

type Task struct {
	ID int `json:"id"`
	Description string `json:"description"`
	Done bool `json:"done"`
}

func loadTodos() ([]Task, error ) {
	file, err := os.ReadFile("tasks.json")
	if err != nil {
		fmt.Println("file not found")
		return []Task{}, err 
	}

	var tasks []Task
	if err := json.Unmarshal(file, &tasks); err != nil {
		fmt.Println("failed to unmarshal")
	}
	return tasks, nil
}

func saveTodos(tasks []Task) error {
	file, err := os.Create("tasks.json")
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("","	")
	if err = encoder.Encode(tasks); err != nil {
		return fmt.Errorf("failed to encode json: %w", err)
	}
	return nil
}

func printTodos() {
	tasks, err := loadTodos(); 
	if err != nil {
		fmt.Println(err) 
	}
	for i, v := range tasks {
		if tasks[i].Done {
			fmt.Printf("ID: %d, Description: %s, [✓]\n", v.ID, v.Description)
		} else {
			fmt.Printf("ID: %d, Description: %s, []\n", v.ID, v.Description)
		}
	}
}

func getTasksIDFromArgs() (int, error){
	if len(os.Args) < 3 {
		fmt.Println("usage: go run main.go <command> <id>")
		return 0, fmt.Errorf("Try again")
	}

	id := os.Args[2]
	num, err := strconv.Atoi(id)
	if err != nil {
		fmt.Printf("invalid ID '%s': must be a number", id)
	}
	return num, nil 
}

func completeTodos() {
	num, err := getTasksIDFromArgs()
	if err != nil {
		fmt.Println(err)
	}

	tasks, err := loadTodos()
	if err != nil {
		fmt.Println(err) 
	}

	found := false
	for i := range tasks {
		if tasks[i].ID == num {
			tasks[i].Done = true
			fmt.Printf("Task %d is marked as done\n", num)
			found = true
			break
		}
	}
	if !found {
		fmt.Printf("Task %d not found\n", num)
		return
	}
	if err := saveTodos(tasks); err != nil {
		fmt.Println(err)
	}
	fmt.Println("Changes saved to tasks.json")
}

func deleteTodos() {
	num, err := getTasksIDFromArgs()
	if err != nil {
		fmt.Println(err)
	}

	tasks, err := loadTodos()
	if err != nil {
		fmt.Println(err) 
	}

	found := false
	for i := range tasks {
		if tasks[i].ID == num {
			tasks = append(tasks[:i], tasks[i+1:]...)
			fmt.Printf("Task %d has been successfully delected\n", num)
			found = true
			break	
		}	
	}
	if !found {
		fmt.Printf("Task %d not found\n", num)
	}
	if err := saveTodos(tasks); err != nil {
		fmt.Println(err)
	}
	fmt.Println("tasks.json has been updated")
}

func getNextID(tasks []Task) int {
    maxID := 0
    for _, task := range tasks {
        if task.ID > maxID {
            maxID = task.ID
        }
    }
    return maxID + 1
}

func addTodos() {
	if len(os.Args) < 3 {
		fmt.Println("usage: go run main.go <add> <'description'>")
	}
	description := os.Args[2]

	tasks, err := loadTodos()
	if err != nil {
		fmt.Println(err) 
	}

	id := getNextID(tasks)

	newTask := Task {
		ID: id,
		Description: description,
		Done: false,
	}

	tasks = append(tasks, newTask)

	if err := saveTodos(tasks); err != nil {
		fmt.Println(err)
	}
	printTodos()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run main.go <command>")
	}

	command := os.Args[1]

	switch command {
	case "add":
		addTodos()
	case "list":
		printTodos()
	case "complete":
		completeTodos()
	case "delete":
		deleteTodos()
	default:
		fmt.Println("Unknown Command")
	}
}