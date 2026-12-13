package internal

import "time"

type Expense struct {
	ID          uint64    `json:"id"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
}
