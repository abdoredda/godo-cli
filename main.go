package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

func printTasks(tasks []Task) {
	for _, task := range tasks {
		fmt.Println("ID:", task.ID)
		fmt.Println("Title:", task.Title)
		fmt.Println("State:", task.Done)
		fmt.Println("==================")
	}
}

func deleteTask(id int, tasks []Task) ([]Task, error) {
	isFound := false
	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			isFound = true
			break
		}
	}

	if !isFound {
		return nil, fmt.Errorf("task with id = %d not found", id)
	}
	return tasks, nil
}

func statusToggle(id int, tasks []Task) ([]Task, error) {
	isFound := false
	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Done = !task.Done
			isFound = true
		}
	}

	if !isFound {
		return nil, fmt.Errorf("task with id = %d not found", id)
	}
	return tasks, nil
}

func loadTasks(filename string) ([]Task, error) {
	var tasks []Task

	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Task{}, nil
		}
		return nil, fmt.Errorf("read tasks file %q: %w", filename, err)
	}

	if len(data) == 0 {
		return []Task{}, nil
	}

	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("parse tasks JSON in %q: %w", filename, err)
	}

	return tasks, nil
}

func saveTasks(filename string, tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

func getArgs(args []string) (string, string, error) {
	if len(args) < 2 {
		return "", "", fmt.Errorf("usage: <command> [taskName]")
	}
	if len(args) < 3 {
		return args[1], "", nil
	}
	return args[1], args[2], nil
}

func main() {
	fileName := "tasks.json"
	tasks, err := loadTasks(fileName)
	if err != nil {
		fmt.Println(err)
		return
	}

	command, title, err := getArgs(os.Args)
	if err != nil {
		fmt.Println(err)
		return
	}

	switch command {
	case "add":
		tasks = append(tasks, Task{ID: len(tasks) + 1, Title: title, Done: false})
		if err := saveTasks(fileName, tasks); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("Task %q added.\n", title)

	case "list":
		printTasks(tasks)
		return

	case "toggle":
		id, err := strconv.Atoi(title)
		if err != nil {
			fmt.Println(err)
			return
		}

		tasks, err = statusToggle(id, tasks)
		if err != nil {
			fmt.Println(err)
			return
		}
		if err := saveTasks(fileName, tasks); err != nil {
			fmt.Println(err)
			return
		}
		printTasks(tasks)
		return

	case "delete":
		id, err := strconv.Atoi(title)
		if err != nil {
			fmt.Println(err)
			return
		}

		tasks, err = deleteTask(id, tasks)
		if err != nil {
			fmt.Println(err)
			return
		}

		if err := saveTasks(fileName, tasks); err != nil {
			fmt.Println(err)
			return
		}

		printTasks(tasks)
		return

	default:
		fmt.Println("available commands (add, list)")
		return
	}
}
