package domain

import "time"

import "github.com/google/uuid"

type Expense struct {
	ID                 uuid.UUID  `json:"id"`
	RecurringExpenseID *uuid.UUID `json:"recurringExpense"`
	Title              string     `json:"title"`
	AmountSubunit      int64      `json:"amountSubunit"`
	ExpenseDescription string     `json:"expenseDesc"`
	Date               time.Time  `json:"date"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

type ExpenseAllocation struct {
	ID            uuid.UUID  `json:"id"`
	ExpenseID     uuid.UUID  `json:"expenseId"`
	CategoryID    *uuid.UUID `json:"categoryId"`
	AmountSubunit int64      `json:"amountSubunit"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

type RecurringExpenseFrequency string

const (
	DailyRecurring   RecurringExpenseFrequency = "daily"
	WeeklyRecurring  RecurringExpenseFrequency = "weekly"
	MonthlyRecurring RecurringExpenseFrequency = "monthly"
	YearlyRecurring  RecurringExpenseFrequency = "yearly"
)

type RecurringExpense struct {
	ID                 uuid.UUID                 `json:"id"`
	CategoryID         uuid.UUID                 `json:"categoryId"`
	Name               string                    `json:"name"`
	AmountSubunit      int64                     `json:"amountSubunit"`
	ExpenseDescription string                    `json:"expenseDesc"`
	Frequency          RecurringExpenseFrequency `json:"freq"`
	IsActive           bool                      `json:"isActive"`
	CreatedAt          time.Time                 `json:"createdAt"`
	UpdatedAt          time.Time                 `json:"updatedAt"`
	StartDate          *time.Time                `json:"startDate"`
	NextOccurrenceDate *time.Time                `json:"nextDate"`
	EndDate            *time.Time                `json:"endDate"`
}

type ExpenseData struct {
	Expenses          []Expense
	ExpenseAllocation []ExpenseAllocation
}
