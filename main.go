package main

import (
	"bufio"
	"expensetracker/internal/budget"
	"expensetracker/internal/category"
	"expensetracker/internal/expenses"
	"expensetracker/internal/storage"
	"expensetracker/internal/utils"
	"fmt"
	"os"
	"time"
)

func main() {
	state, err := storage.LoadState()
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(os.Stdin)


	for {
		choice := utils.Menu(scanner, "Expense Tracker", "Create Category", "Create Budget", "Create Recurring Expense", "Create Expenses", "Edit Category", "Exit")
		switch choice {
		case "1":
			category := category.SeedCategory(scanner, state)
			state.Categories = append(state.Categories, category...)

			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Categories Created:")

		case "2":
			updatedState, budgets := budget.SeedBudget(scanner, state)
			state = updatedState
			state.Budgets = append(state.Budgets, budgets...)

			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Budgets Created:")

		case "3":
			recurringExpense := expenses.SeedRecurringExpense(scanner, state)
			state.RecurringExpenses = append(state.RecurringExpenses, recurringExpense...)

			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Recurring Expense Created:")
		case "4":
			updatedState, expenses := expenses.SeedExpenses(scanner, state)
			state = updatedState
			state.Expenses = append(state.Expenses, expenses.Expenses...)
			state.Allocations = append(state.Allocations, expenses.ExpenseAllocation...)

			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Expense Created:")

		case "5":
			editedCategory := category.EditCategory(scanner, state)

			found := false
			for i := range state.Categories {
				if state.Categories[i].ID == editedCategory.ID {
					editedCategory.CreatedAt = state.Categories[i].CreatedAt
					editedCategory.UpdatedAt = time.Now()
					state.Categories[i] = editedCategory
					found = true
					break
				}
			}

			if found {
				if err := storage.File(state); err != nil {
					panic(err)
				}
				fmt.Println("Category Updated:")
			} else {
				fmt.Println("Category update cancelled or failed.")
			}
		case "6":
			fmt.Println("Exiting the application.")
			return

		default:
			fmt.Println("Invalid option. Try Again")
		}

	}

}
