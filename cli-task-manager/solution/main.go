package main

import (
	"fmt"
	"os"
	"strconv"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

var tasks []Task
var nextID = 1

func addTask(title string) {
	tasks = append(tasks, Task{ID: nextID, Title: title, Done: false})
	nextID++
	fmt.Printf("✅ Added: %q\n", title)
}

func listTasks() {
	if len(tasks) == 0 {
		fmt.Println("No tasks yet. Add one!")
		return
	}
	fmt.Println()
	for _, t := range tasks {
		status := "[ ]"
		if t.Done {
			status = "[✓]"
		}
		fmt.Printf("  %s %d. %s\n", status, t.ID, t.Title)
	}
	fmt.Println()
}

func completeTask(id int) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			fmt.Printf("🎉 Task %d marked as done!\n", id)
			return
		}
	}
	fmt.Printf("❌ Task %d not found.\n", id)
}

func deleteTask(id int) {
	for i, t := range tasks {
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			fmt.Printf("🗑️  Task %d deleted.\n", id)
			return
		}
	}
	fmt.Printf("❌ Task %d not found.\n", id)
}

func printHelp() {
	fmt.Println(`
🔨 Forge Task Manager

Usage:
  go run main.go add "task title"   → add a new task
  go run main.go list               → list all tasks
  go run main.go done <id>          → mark task as complete
  go run main.go delete <id>        → delete a task
  go run main.go help               → show this message
`)
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: go run main.go add \"task title\"")
			return
		}
		addTask(os.Args[2])

	case "list":
		listTasks()

	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Usage: go run main.go done <id>")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("❌ Invalid id: %q\n", os.Args[2])
			return
		}
		completeTask(id)

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: go run main.go delete <id>")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("❌ Invalid id: %q\n", os.Args[2])
			return
		}
		deleteTask(id)

	case "help":
		printHelp()

	default:
		fmt.Printf("❌ Unknown command: %q\n", command)
		printHelp()
	}
}
