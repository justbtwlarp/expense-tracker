package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/qwecold/expense-tracker/internal"
)

func main() {
	storage, err := internal.NewEXPStorage("../data.json")
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) < 2 {
		fmt.Println("usage: expense-tracker <command> [flag]")
		os.Exit(1)
	}

	cmd := os.Args[1]

	switch cmd {
	case "add":
		addCmd := flag.NewFlagSet("add", flag.ExitOnError)
		description := addCmd.String("description", "", "expense description")
		amount := addCmd.Float64("amount", 0, "amount of expense")
		addCmd.Parse(os.Args[2:])
		if err := storage.NewExpense(*description, *amount); err != nil {
			log.Fatal(err)
			fmt.Println("usage: expense-tracker <command> [flag]")
		}
	case "tui":
		Hi(storage)
	case "delete":
		deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)
		id := deleteCmd.Int("id", 0, "delete expense")
		deleteCmd.Parse(os.Args[2:])
		if err := storage.DeleteExpense(uint64(*id)); err != nil {
			log.Fatal(err)
			fmt.Println("usage: expense-tracker <command> [flag]")
		}
	case "list":
		storage.ShowExpenses()
	case "summary":
		fmt.Printf("Total: %.2f\n", storage.Total())
	default:
		fmt.Println("usage: expense-tracker <command> [flag]")
	}
}
