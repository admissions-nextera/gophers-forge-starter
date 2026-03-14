# 🔨 Gopher's Forge — Starter Code

Welcome to the official starter repo for **Gopher's Forge: A Weekend with Go**.

This repo contains skeleton code for all three projects you'll build during the bootcamp.
Each project has two folders:

- `skeleton/` — Your starting point. Structs are defined, functions are stubbed, TODOs guide you.
- `solution/` — The complete working solution. Only open this after you've given it a real try.

---

## 📁 Projects

| Folder | Project | Day | Concepts |
|--------|---------|-----|----------|
| `cli-task-manager/` | 🔨 CLI Task Manager | Day 1 | slices, functions, os.Args, error handling |
| `web-scraper/` | 🕷️ Concurrent Web Scraper | Day 2 | goroutines, channels, WaitGroup, net/http |
| `url-shortener/` | 🏆 URL Shortener API (Capstone) | Day 2 | REST API, JSON, routing, middleware, RWMutex |

---

## 🚀 Before Day 1 — Setup Checklist

**1. Install Go**
```bash
# macOS
brew install go

# Windows — download installer from:
https://go.dev/dl/

# Linux
sudo apt install golang-go
```

**2. Verify installation**
```bash
go version
# Should print: go version go1.22.x ...
```

**3. Install VS Code + Go extension**
- Download VS Code: https://code.visualstudio.com
- Open VS Code → Extensions → search **"Go"** → install the one by Google
- Reopen VS Code — it will prompt to install Go tools. Click **Install All**.

**4. Clone this repo**
```bash
git clone https://github.com/YOUR_USERNAME/gophers-forge-starter.git
cd gophers-forge-starter
```

**5. Run the Hello World check**
```bash
cd cli-task-manager/skeleton
go run main.go
# Should print: 🔨 Forge Task Manager — Ready to build!
```

If that works, you're ready. See you on Day 1. 🐹

---

## 💡 How to use this repo during the bootcamp

1. Open the project folder for the current module in VS Code
2. Read the `TODO` comments — they tell you exactly what to implement
3. Run `go run .` (or `go run main.go`) often — the compiler is your friend
4. If you're stuck for more than 10 minutes, peek at `solution/` — then close it and write it yourself

---

*Built with 🔨 · Nextera Education · Gopher's Forge*
