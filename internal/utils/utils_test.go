package utils

import (
	"testing"
	"time"

	"expensetracker/internal/domain"

	"github.com/google/uuid"
)

func TestValidateAllocationBudgetCategoryBudgetIncludesAllMatchingAllocations(t *testing.T) {
	categoryID := uuid.New()
	otherCategoryID := uuid.New()
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)
	insideExpense := domain.Expense{ID: uuid.New(), Date: start.AddDate(0, 0, 5)}
	outsideExpense := domain.Expense{ID: uuid.New(), Date: end.AddDate(0, 0, 1)}
	currentExpense := domain.Expense{ID: uuid.New(), Date: start.AddDate(0, 0, 10)}

	state := domain.State{
		Budgets: []domain.Budget{{
			Name:          "Food",
			AmountSubunit: 1000,
			CategoryId:    &categoryID,
			StartDate:     start,
			EndDate:       &end,
		}},
		Expenses: []domain.Expense{insideExpense, outsideExpense},
		Allocations: []domain.ExpenseAllocation{
			{ExpenseID: insideExpense.ID, CategoryID: &categoryID, AmountSubunit: 400},
			{ExpenseID: outsideExpense.ID, CategoryID: &categoryID, AmountSubunit: 900},
			{ExpenseID: insideExpense.ID, CategoryID: &otherCategoryID, AmountSubunit: 300},
		},
	}
	allocations := []domain.ExpenseAllocation{
		{CategoryID: &categoryID, AmountSubunit: 350},
		{CategoryID: &categoryID, AmountSubunit: 300},
	}

	err := ValidateAllocationBudget(state, allocations, currentExpense)
	if err == nil {
		t.Fatal("expected matching historical and new allocations to exceed category budget")
	}
}

func TestValidateAllocationBudgetGlobalBudgetUsesPeriodAndAllCategories(t *testing.T) {
	firstCategoryID := uuid.New()
	secondCategoryID := uuid.New()
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)
	insideExpense := domain.Expense{ID: uuid.New(), Date: start.AddDate(0, 0, 5)}
	outsideExpense := domain.Expense{ID: uuid.New(), Date: end.AddDate(0, 0, 1)}

	state := domain.State{
		Budgets: []domain.Budget{{
			Name:          "All spending",
			AmountSubunit: 1000,
			StartDate:     start,
			EndDate:       &end,
		}},
		Expenses: []domain.Expense{insideExpense, outsideExpense},
		Allocations: []domain.ExpenseAllocation{
			{ExpenseID: insideExpense.ID, CategoryID: &firstCategoryID, AmountSubunit: 400},
			{ExpenseID: outsideExpense.ID, CategoryID: &secondCategoryID, AmountSubunit: 1000},
		},
	}
	currentExpense := domain.Expense{ID: uuid.New(), Date: start.AddDate(0, 0, 10)}

	err := ValidateAllocationBudget(state, []domain.ExpenseAllocation{
		{CategoryID: &secondCategoryID, AmountSubunit: 601},
	}, currentExpense)
	if err == nil {
		t.Fatal("expected global budget to include in-period allocations across categories")
	}

	err = ValidateAllocationBudget(state, []domain.ExpenseAllocation{
		{CategoryID: &secondCategoryID, AmountSubunit: 600},
	}, currentExpense)
	if err != nil {
		t.Fatalf("expected allocation at the global budget limit to pass: %v", err)
	}
}

func TestValidateAllocationBudgetDoesNotCountStoredAllocationsForCurrentExpense(t *testing.T) {
	categoryID := uuid.New()
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	currentExpense := domain.Expense{ID: uuid.New(), Date: start}
	state := domain.State{
		Budgets: []domain.Budget{{
			Name:          "Food",
			AmountSubunit: 500,
			CategoryId:    &categoryID,
			StartDate:     start,
		}},
		Expenses: []domain.Expense{currentExpense},
		Allocations: []domain.ExpenseAllocation{{
			ExpenseID: currentExpense.ID, CategoryID: &categoryID, AmountSubunit: 450,
		}},
	}

	err := ValidateAllocationBudget(state, []domain.ExpenseAllocation{{
		CategoryID: &categoryID, AmountSubunit: 300,
	}}, currentExpense)
	if err != nil {
		t.Fatalf("stored allocation for the current expense should be replaced by pending allocations: %v", err)
	}
}
