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

/*
First, I have to go through all the existing budgets and check if the category in the new allocation matches the category in any of the budgets. I also have to take the global budget into consideration, which is a budget without a category. If it is a category budget, I only consider allocations that have the same category. But if it is a global budget, I consider all allocations, whether they have a category or not.

Next, I have to check the existing allocations that match the budget and add their amounts together with the new allocations. However, I cannot just add all the existing allocations because I have to take the budget period into consideration. Since each allocation belongs to an expense, I have to get the expense associated with each allocation using its ExpenseID and check the expense date to know if it falls within the budget's start and end dates. I also have to check the date of the new expense to know if its allocations should be included in that budget.

After adding the amounts of all the allocations that match the budget and fall within its date range, I can compare the total with the budget amount. I have to repeat this for every budget because there could be multiple budgets for the same category with different periods. If the total allocation exceeds any of the budgets, I should return a warning to the user.
*/
func ValidateAllocationBudget(state domain.State, allocations []domain.ExpenseAllocation, expense domain.Expense) error {
	for _, budget := range state.Budgets {
		// Check if the new expense falls within the budget's date range.
		if expense.Date.Before(budget.StartDate) {
			fmt.Println("new expense date is before budget start date")
			continue
		}

		if budget.EndDate != nil && expense.Date.After(*budget.EndDate) {
			fmt.Println("expense date is after start date")
			continue
		}
		fmt.Println("expense date is within budget period")
		var totalAllocation int64

		// Check existing allocations.
		for _, existingAllocation := range state.Allocations {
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
				"Total allocation amount (%d) exceeds the budget amount (%d) for budget %s",
				totalAllocation,
				budget.AmountSubunit,
				budget.Name,
			)
		}
	}

	return nil
}
