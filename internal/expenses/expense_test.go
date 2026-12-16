package expenses

import (
	"bufio"
	"strings"
	"testing"

	"expensetracker/internal/domain"
	"github.com/google/uuid"
)

func TestSeedExpensesReturnsAllocationLinkedToCreatedExpense(t *testing.T) {
	input := strings.Join([]string{
		"1",          // Add expense
		"Lunch",      // Title
		"2",          // Not recurring
		"20.00",      // Amount in naira
		"Work lunch", // Description
		"2026-12-16", // Date
		"1",          // Create allocation
		"2",          // No category
		"1000",       // Allocation amount in kobo
		"2",          // Finish allocations
		"2",          // Finish expenses
	}, "\n")

	result := SeedExpenses(bufio.NewScanner(strings.NewReader(input)), domain.NewState())

	if len(result.Expenses) != 1 {
		t.Fatalf("expected 1 expense, got %d", len(result.Expenses))
	}
	if len(result.ExpenseAllocation) != 1 {
		t.Fatalf("expected 1 allocation, got %d", len(result.ExpenseAllocation))
	}
	if result.Expenses[0].ID == uuid.Nil {
		t.Fatal("expected expense to have a generated ID")
	}
	if result.ExpenseAllocation[0].ID == uuid.Nil {
		t.Fatal("expected allocation to have a generated ID")
	}
	if result.ExpenseAllocation[0].ExpenseID != result.Expenses[0].ID {
		t.Fatalf("allocation references expense %s, want %s", result.ExpenseAllocation[0].ExpenseID, result.Expenses[0].ID)
	}
}
