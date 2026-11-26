package main

import (
	"log"

	"github.com/qwecold/expense-tracker/internal"
)

func main() {
	storage := internal.NewEXPStorage()
	if err := storage.NewExpense("Buy milk", 1); err != nil {
		log.Fatal(err)
	}
	storage.ShowExpenses()
}
