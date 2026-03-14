# 🔨 Project #1 — CLI Task Manager

**Day 1 · 1 hour · All Day 1 concepts combined**

Build a command-line task manager that runs in your terminal.

## What it does
```bash
go run main.go add "Buy groceries"
go run main.go list
go run main.go done 1
go run main.go delete 1
```

## Concepts practiced
- Structs and slice of structs
- Functions with multiple returns
- os.Args for command-line input
- Error handling with if err != nil
- The slice delete idiom: append(s[:i], s[i+1:]...)

## How to start
```bash
cd skeleton
go run main.go   # should print the help menu
```

Read the TODO comments top to bottom — they walk you through every step.
Stuck for more than 10 minutes? Peek at `solution/` — then close it and write it yourself.
