package budget

import (
	"testing"

	"expensetracker/internal/domain"

	"github.com/google/uuid"
)

func TestSeedBudgetSummaryGroupsLegacyCategoryIDs(t *testing.T) {
	categoryID := uuid.New()
	otherCategoryID := uuid.New()
	state := domain.State{
		Budgets: []domain.Budget{
			{CategoryId: &categoryID, AmountSubunit: 500},
			{CategoryId: &otherCategoryID, AmountSubunit: 700},
		},
		Allocations: []domain.ExpenseAllocation{
			{CategoryID: &categoryID, AmountSubunit: 200},
			{CategoryID: &categoryID, AmountSubunit: 300},
		},
	}

	budgets, allocations := SeedBudgetSummary(state)
	if budgets[categoryID] != 500 || allocations[categoryID] != 500 {
		t.Fatalf("matching category has budget %d and allocation %d, want 500 each", budgets[categoryID], allocations[categoryID])
	}
	if _, ok := budgets[otherCategoryID]; ok {
		t.Fatalf("budget for category without allocations was returned")
	}
	if len(budgets) != 1 || len(allocations) != 1 {
		t.Fatalf("got %d budgets and %d allocations, want 1 matching category", len(budgets), len(allocations))
	}
}
