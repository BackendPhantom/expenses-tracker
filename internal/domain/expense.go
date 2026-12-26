package domain

import "time"

import "github.com/google/uuid"

type Expense struct {
	ID                 uuid.UUID  `json:"id"`
	RecurringExpenseID *uuid.UUID `json:"recurring_expense"`
	Title              string     `json:"title"`
	AmountSubunit      int64      `json:"amount_subunit"`
	ExpenseDescription string     `json:"expense_desc"`
	Date               time.Time  `json:"date"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type ExpenseAllocation struct {
	ID            uuid.UUID  `json:"id"`
	ExpenseID     uuid.UUID  `json:"expense_id"`
	CategoryID    *uuid.UUID `json:"category_id"`
	AmountSubunit int64      `json:"amount_subunit"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type RecurringExpenseFrequency string

const (
	WeeklyRecurring  RecurringExpenseFrequency = "weekly"
	MonthlyRecurring RecurringExpenseFrequency = "monthly"
	YearlyRecurring  RecurringExpenseFrequency = "yearly"
)

type RecurringExpense struct {
	ID                 uuid.UUID                 `json:"id"`
	CategoryID         uuid.UUID                 `json:"category_id"`
	Name               string                    `json:"name"`
	AmountSubunit      int64                     `json:"amount_subunit"`
	ExpenseDescription string                    `json:"expense_desc"`
	Frequency          RecurringExpenseFrequency `json:"frequency"`
	IsActive           bool                      `json:"is_active"`
	CreatedAt          time.Time                 `json:"created_at"`
	UpdatedAt          time.Time                 `json:"updated_at"`
	StartDate          *time.Time                `json:"start_date"`
	NextOccurrenceDate *time.Time                `json:"next_date"`
	EndDate            *time.Time                `json:"end_date"`
}

type ExpenseData struct {
	Expenses          []Expense
	ExpenseAllocation []ExpenseAllocation
}
