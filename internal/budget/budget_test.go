package budget

import (
	"testing"
	"time"

	"expensetracker/internal/domain"

	"github.com/google/uuid"
)

func TestHasBudgetForCategoryAndPeriodDateOverlap(t *testing.T) {
	categoryID := uuid.New()
	otherCategoryID := uuid.New()
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.January, 8, 0, 0, 0, 0, time.UTC)
	budgetStart := time.Date(2026, time.January, 7, 0, 0, 0, 0, time.UTC)
	budgetEnd := time.Date(2026, time.January, 14, 0, 0, 0, 0, time.UTC)

	budgets := []domain.Budget{{
		CategoryId:   &categoryID,
		BudgetPeriod: domain.Weekly,
		StartDate:    budgetStart,
		EndDate:      &budgetEnd,
	}}

	if !HasBudgetForCategoryAndPeriod(domain.Weekly, &categoryID, start, &end, budgets) {
		t.Fatal("expected overlapping date ranges for the same category to match")
	}
	if HasBudgetForCategoryAndPeriod(domain.Weekly, &otherCategoryID, start, &end, budgets) {
		t.Fatal("different categories must not match")
	}
	if HasBudgetForCategoryAndPeriod(domain.Monthly, &categoryID, start, &end, budgets) {
		t.Fatal("different periods must not match")
	}

	nonOverlappingStart := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	nonOverlappingEnd := time.Date(2026, time.January, 22, 0, 0, 0, 0, time.UTC)
	if HasBudgetForCategoryAndPeriod(domain.Weekly, &categoryID, nonOverlappingStart, &nonOverlappingEnd, budgets) {
		t.Fatal("non-overlapping date ranges must not match")
	}
}

func TestHasBudgetForCategoryAndPeriodGlobalScope(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.January, 8, 0, 0, 0, 0, time.UTC)
	categoryID := uuid.New()
	budgets := []domain.Budget{{
		BudgetPeriod: domain.Weekly,
		StartDate:    start,
		EndDate:      &end,
	}}

	if !HasBudgetForCategoryAndPeriod(domain.Weekly, nil, start, &end, budgets) {
		t.Fatal("expected overlapping global budget ranges to match")
	}
	if HasBudgetForCategoryAndPeriod(domain.Weekly, &categoryID, start, &end, budgets) {
		t.Fatal("global and category-specific budgets must not match")
	}
}
