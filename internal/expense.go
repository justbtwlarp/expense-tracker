package internal

import "time"

type Expense struct {
	ID          uint64
	Date        time.Time
	Description string
	Amount      float64
}
