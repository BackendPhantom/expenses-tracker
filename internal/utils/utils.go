package utils

import (
	"bufio"
	"expensetracker/internal/domain"
	"fmt"
	"math"
	"strings"
	"time"
)

func Menu(scanner *bufio.Scanner, title string, options ...string) string {
	fmt.Println("\n====", title, "====")
	for i, option := range options {
		fmt.Printf("%d. %s\n", i+1, option)
	}
	fmt.Print("Select an option: ")
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func CalculateNextOccurenceDate(startDate time.Time, frequency domain.RecurringExpenseFrequency) (time.Time, error) {
	switch frequency {
	case domain.WeeklyRecurring:
		return startDate.AddDate(0, 0, 7), nil
	case domain.MonthlyRecurring:
		return startDate.AddDate(0, 1, 0), nil
	case domain.YearlyRecurring:
		return startDate.AddDate(1, 0, 0), nil
	default:
		return time.Time{},
			fmt.Errorf("Invalid frequency: %s", frequency)
	}
}

func StringToLowerCase(text string) string {
	return strings.ToLower(text)
}
func StringToTitleCase(text string) string {
	return strings.ToTitle(text)
}

func ValidateExpenseAllocation(expenseAmount int64, totalAllocationAmount ...int64) error {
	if expenseAmount <= 0 {
		return fmt.Errorf("Expense amount must be greater than zero")
	}

	var totalAllocated int64
	for _, allocation := range totalAllocationAmount {
		if allocation <= 0 {
			return fmt.Errorf("Allocation amount must be greater than zero")
		}
		totalAllocated += allocation
	}

	if totalAllocated > expenseAmount {
		return fmt.Errorf(
			"Total allocation amount (%d) exceeds the expense amount (%d)",
			totalAllocated,
			expenseAmount,
		)
	}
	return nil

	// 122232300
	// 1234500

	// 1222200
	// 12300
}

func SavetoKobo(amount float64) int64 {
	return int64(math.Round(amount * 100))
}

func ValidateAfterToday(expenseDate time.Time) bool {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	expenseDay := time.Date(expenseDate.Year(), expenseDate.Month(), expenseDate.Day(), 0, 0, 0, 0, expenseDate.Location())

	return expenseDay.After(today)
}

func ValidateRecurringEndDate(startDate time.Time, endDate time.Time) error {
	if endDate.Before(startDate) {
		return fmt.Errorf("End date cannot be before start date")
	}
	return nil
}
func ValidateAllocation(state domain.State, allocations []domain.ExpenseAllocation) error {
	for _, allocation := range allocations {
		if allocation.AmountSubunit <= 0 {
			return fmt.Errorf("Allocation amount must be greater than zero")
		}

		if allocation.CategoryID == nil {
			continue
		}

		categoryFound := false
		for _, category := range state.Categories {
			if *allocation.CategoryID != category.ID {
				continue
			}

			categoryFound = true
			if category.IsArchived {
				return fmt.Errorf("Cannot allocate to archived category: %s", category.Name)
			}
			break
		}

		if !categoryFound {
			return fmt.Errorf("Allocation references an unknown category")
		}
	}

	return nil
}

func ValidateAllocationBudget(state domain.State, allocations []domain.ExpenseAllocation, expense domain.Expense) error {
	for _, budget := range state.Budgets {
		if expense.Date.Before(budget.StartDate) ||
			(budget.EndDate != nil && expense.Date.After(*budget.EndDate)) {
			continue
		}
		var totalAllocation int64

		// Check existing allocations.
		for _, existingAllocation := range state.Allocations {
			if existingAllocation.ExpenseID == expense.ID {
				continue
			}

			// If the budget has a category, only count allocations
			// belonging to that category.
			if budget.CategoryId != nil {
				if existingAllocation.CategoryID == nil ||
					*existingAllocation.CategoryID != *budget.CategoryId {
					continue
				}
			}

			// Find the expense associated with the existing allocation.
			for _, existingExpense := range state.Expenses {
				if existingExpense.ID != existingAllocation.ExpenseID {
					continue
				}

				// Check if the existing expense falls within the budget dates.
				if existingExpense.Date.Before(budget.StartDate) {
					break
				}

				if budget.EndDate != nil &&
					existingExpense.Date.After(*budget.EndDate) {
					break
				}

				totalAllocation += existingAllocation.AmountSubunit
				break
			}
		}

		// Check the new allocations.
		for _, allocation := range allocations {
			// If the budget has a category, only count allocations
			// belonging to that category.
			if budget.CategoryId != nil {
				if allocation.CategoryID == nil ||
					*allocation.CategoryID != *budget.CategoryId {
					continue
				}
			}

			totalAllocation += allocation.AmountSubunit
		}

		// Check if the total allocation exceeds the budget.
		if totalAllocation > budget.AmountSubunit {
			return fmt.Errorf(
				"allocation would exceed budget %s: total %d, limit %d",
				budget.Name,
				totalAllocation,
				budget.AmountSubunit,
			)
		}
	}

	return nil
}

func ValidateCategoryName(state domain.State, category ...domain.Category) error {
	for _, c := range category {
		if len(strings.TrimSpace(c.Name)) == 0 {
			return fmt.Errorf("Category name cannot be empty")
		}
		for _, newCategory := range category {
			if strings.EqualFold(strings.TrimSpace(newCategory.Name), strings.TrimSpace(c.Name)) && newCategory.ID != c.ID {
				return fmt.Errorf("Category name '%s' already exists", c.Name)
			}
		}
		for _, existingCategory := range state.Categories {
			if strings.EqualFold(strings.TrimSpace(existingCategory.Name), strings.TrimSpace(c.Name)) {
				return fmt.Errorf("Category name '%s' already exists", c.Name)
			}
		}
	}
	return nil
}
