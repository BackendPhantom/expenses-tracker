package domain

import "time"
import "github.com/google/uuid"

type BudgetPeriod string

const (
	Daily   BudgetPeriod = "daily"
	Weekly  BudgetPeriod = "weekly"
	Monthly BudgetPeriod = "monthly"
	Yearly  BudgetPeriod = "yearly"
)

type Budget struct {
	ID                uuid.UUID    `json:"id"`
	AmountSubunit     int64        `json:"amountSubunit"`
	BudgetDescription string       `json:"budgetDesc"`
	CategoryId        *uuid.UUID   `json:"categoryId"`
	BudgetPeriod      BudgetPeriod `json:"budgetPeriod"`
	StartDate         time.Time    `json:"startDate"`
	EndDate           *time.Time   `json:"endDate"`
	CreatedAt         time.Time    `json:"createdAt"`
	UpdatedAt         time.Time    `json:"updatedAt"`
}

type BudgetSummary struct {
	BudgetID               int
	PeriodStartDate        time.Time
	PeriodEndDate          time.Time
	AmountSubunitLimit     int
	AmountSubunitSpent     int
	AmountSubunitRemaining int
	PercentageSpent        float64
}
