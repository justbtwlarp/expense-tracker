# Expense Tracker

Minimal expense tracker with CLI and TUI. Built with Go and Bubble Tea.

## Features

- Add, list, and delete expenses
- View total spending summary
- Terminal UI (TUI) with interactive menus
- JSON-based local storage

## Installation

```bash
git clone https://github.com/qwecold/expense-tracker.git
cd expense-tracker
go build ./cmd
```

## Usage

```bash
./expense-tracker add --description "Coffee" --amount 5.50
./expense-tracker list
./expense-tracker summary
./expense-tracker delete --id 1
./expense-tracker tui
```

## Project Structure

```
expense-tracker/
├── cmd/
│   ├── main.go
│   └── tui.go
├── internal/
│   ├── expense.go
│   └── storage.go
├── data.json
└── go.mod
```

## License

MIT