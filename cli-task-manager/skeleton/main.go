package main

import (
	"fmt"
	"os"
	"strconv"
)

// ─────────────────────────────────────────
// STEP 1 — Define the Task struct
// A Task has an ID (int), a Title (string),
// and a Done field (bool).
// ─────────────────────────────────────────
type Task struct {
	// TODO: add fields ID, Title, Done
}

// ─────────────────────────────────────────
// STEP 2 — Global state
// tasks is our in-memory slice of Task.
// nextID starts at 1 and increments.
// ─────────────────────────────────────────
var tasks []Task
var nextID = 1

// ─────────────────────────────────────────
// STEP 3 — addTask
// Creates a new Task with the given title,
// appends it to tasks, increments nextID.
// ─────────────────────────────────────────
func addTask(title string) {
	// TODO: create Task{}, append to tasks, increment nextID
	fmt.Printf("✅ Added: %q\n", title)
}

// ─────────────────────────────────────────
// STEP 4 — listTasks
// Prints all tasks. If tasks is empty,
// print "No tasks yet. Add one!".
// Format each line as:
//
//	[✓] 1. Buy groceries    (done)
//	[ ] 2. Write tests      (not done)
//
// ─────────────────────────────────────────
func listTasks() {
	if len(tasks) == 0 {
		fmt.Println("No tasks yet. Add one!")
		return
	}
	// TODO: loop over tasks and print each one
}

// ─────────────────────────────────────────
// STEP 5 — completeTask
// Finds the task with the given id and sets
// Done = true. If not found, print an error.
// ─────────────────────────────────────────
func completeTask(id int) {
	// TODO: loop over tasks using index (range gives a copy!)
	// Hint: use tasks[i].Done = true
	fmt.Printf("🎉 Task %d marked as done!\n", id)
}

// ─────────────────────────────────────────
// STEP 6 — deleteTask
// Removes the task with the given id from
// the slice. If not found, print an error.
// Hint: append(tasks[:i], tasks[i+1:]...)
// ─────────────────────────────────────────
func deleteTask(id int) {
	// TODO: find the index, then use the slice delete idiom
	fmt.Printf("🗑️  Task %d deleted.\n", id)
}

// ─────────────────────────────────────────
// STEP 7 — printHelp
// Print usage instructions.
// ─────────────────────────────────────────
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

// ─────────────────────────────────────────
// STEP 8 — main
// Read os.Args and route to the right function.
// os.Args[0] is the program name.
// os.Args[1] is the command (add/list/done/delete).
// os.Args[2] is the argument (title or id).
//
// If no command is given, call printHelp().
// ─────────────────────────────────────────
func main() {
	fmt.Println("🔨 Forge Task Manager — Ready to build!")

	// TODO: check len(os.Args) and route to the right function
	// Hint: use a switch on os.Args[1]
	// Hint: use strconv.Atoi() to convert string IDs to int

	// Remove this line once you implement the switch:
	_ = strconv.Atoi // prevents "imported and not used" error
	_ = os.Args
	printHelp()
}
