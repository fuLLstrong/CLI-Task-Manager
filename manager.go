package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const fileName = "tasks.txt"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run todo.go [add|list] [task]")
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Error: Missing task description.")
			return
		}
		task := strings.Join(os.Args[2:], " ")
		addTask(task)
	case "list":
		listTasks()
	default:
		fmt.Println("Unknown command. Use 'add' or 'list'.")
	}
}

func addTask(task string) {
	// Open file in Append mode, Create if not exists, Write only
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	if _, err := file.WriteString(task + "\n"); err != nil {
		fmt.Println("Error writing task:", err)
	} else {
		fmt.Println("Task added!")
	}
}

func listTasks() {
	file, err := os.Open(fileName)
	if err != nil {
		// If file doesn't exist, just say list is empty
		if os.IsNotExist(err) {
			fmt.Println("No tasks found.")
			return
		}
		fmt.Println("Error reading file:", err)
		return
	}
	defer file.Close()

	fmt.Println("--- To-Do List ---")
	scanner := bufio.NewScanner(file)
	index := 1
	for scanner.Scan() {
		fmt.Printf("%d. %s\n", index, scanner.Text())
		index++
	}
}
