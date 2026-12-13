package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

type EXPStorage struct {
	nextID  uint64
	storage []Expense
	path    string
}

func (s *EXPStorage) Expenses() []Expense {
	return s.storage
}

func NewEXPStorage(path string) (*EXPStorage, error) {
	s := &EXPStorage{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, &s.storage); err != nil {
			return nil, err
		}
	}

	for _, e := range s.storage {
		if e.ID >= s.nextID {
			s.nextID = e.ID + 1
		}
	}
	return s, nil
}

func (s *EXPStorage) save() error {
	data, err := json.MarshalIndent(s.storage, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *EXPStorage) NewExpense(description string, amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	if description == "" {
		return errors.New("description must not be empty")
	}

	exp := Expense{
		ID:          s.nextID,
		Date:        time.Now(),
		Description: description,
		Amount:      amount,
	}

	s.nextID++
	s.storage = append(s.storage, exp)

	return s.save()
}

func (s *EXPStorage) DeleteExpense(id uint64) error {
	for i, exp := range s.storage {
		if exp.ID == id {
			s.storage = append(s.storage[:i], s.storage[i+1:]...)
			return s.save()
		}
	}
	return errors.New("expense not found")
}

func (s *EXPStorage) ShowExpenses() {
	for _, exp := range s.storage {
		fmt.Println(exp.ID, exp.Date.Format("01-02-2006 15:04"), exp.Description, exp.Amount)
	}
}

func (s *EXPStorage) Total() float64 {
	var total float64
	for _, e := range s.storage {
		total += e.Amount
	}
	return total
}
