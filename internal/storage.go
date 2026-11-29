package internal

import (
	"errors"
	"fmt"
	"time"
)

type EXPStorage struct {
	nextID  uint64
	storage []Expense
}

func NewEXPStorage() *EXPStorage {
	return &EXPStorage{}
}

func (s *EXPStorage) NewExpense(description string, amount float64) error {
	if amount < 0 || amount == 0 {
		return errors.New("The amount must be greater than zero.")
	}
	if description == "" {
		return errors.New("The description must not be empty.")
	}
	exp := Expense{
		ID:          s.nextID,
		Date:        time.Now(),
		Description: description,
		Amount:      amount,
	}

	s.nextID++
	s.storage = append(s.storage, exp)
	return nil
}

func (s *EXPStorage) DeleteExpense(id uint64) error {
	for i, exp := range s.storage {
		if exp.ID == id {
			s.storage = append(s.storage[:i], s.storage[i+1:]...)
			return nil
		}
	}
	return errors.New("Expense not found")
}

func (s *EXPStorage) ShowExpenses() {
	for _, exp := range s.storage {
		fmt.Println(exp.ID, exp.Date.Format("01-02-2006 15:04"), exp.Description, exp.Amount)
	}
}
