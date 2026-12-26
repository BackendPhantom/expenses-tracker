package domain

import "time"
import "github.com/google/uuid"

type BudgetPeriod string

const (
	Weekly  BudgetPeriod = "weekly"
	Monthly BudgetPeriod = "monthly"
	Yearly  BudgetPeriod = "yearly"
)

type Budget struct {
	ID                uuid.UUID    `json:"id"`
	Name              string       `json:"name"`
	AmountSubunit     int64        `json:"amount_subunit"`
	BudgetDescription string       `json:"budget_desc"`
	CategoryId        *uuid.UUID   `json:"category_id"`
	BudgetPeriod      BudgetPeriod `json:"budget_period"`
	StartDate         time.Time    `json:"start_date"`
	EndDate           *time.Time   `json:"end_date"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
}

type BudgetSummary struct {
	BudgetID               uuid.UUID
	PeriodStartDate        time.Time
	PeriodEndDate          time.Time
	AmountSubunitLimit     int64
	AmountSubunitSpent     int64
	AmountSubunitRemaining int64
	PercentageSpent        float64
}
