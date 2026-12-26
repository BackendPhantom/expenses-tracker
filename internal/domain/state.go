package domain

type State struct {
	SchemaVersion     int                 `json:"schema_version"`
	Categories        []Category          `json:"categories"`
	Expenses          []Expense           `json:"expenses"`
	Allocations       []ExpenseAllocation `json:"allocations"`
	Budgets           []Budget            `json:"budgets"`
	BudgetSummary     []BudgetSummary     `json:"budget_summary"`
	RecurringExpenses []RecurringExpense  `json:"recurring_expenses"`
}

func NewState() State {
	return State{
		SchemaVersion:     1,
		Categories:        []Category{},
		Expenses:          []Expense{},
		Allocations:       []ExpenseAllocation{},
		Budgets:           []Budget{},
		BudgetSummary:     []BudgetSummary{},
		RecurringExpenses: []RecurringExpense{},
	}
}
