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
)

func main() {
	state, err := storage.LoadState()
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		choice := utils.Menu(scanner, "Expense Tracker", "Create Category", "Create Budget", "Create Recurring Expense", "Create Expenses", "Exit")
		switch choice {
		case "1":
			category := category.SeedCategory(scanner)
			state.Categories = append(state.Categories, category...)

			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Categories Created:")

		case "2":
			budget := budget.SeedBudget(scanner, state)
			state.Budgets = append(state.Budgets, budget...)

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
			expenses := expenses.SeedExpenses(scanner, state)
			state.Expenses = append(state.Expenses, expenses.Expenses...)
			state.Allocations = append(state.Allocations, expenses.ExpenseAllocation...)

			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Expense Created:")

		// case "5":
		// 	expenses := expenses.SeedExpensesAllocation(scanner, state)
		// 	state.Allocations = append(state.Allocations, expenses...)

		// 	err = storage.File(state)
		// 	if err != nil {
		// 		panic(err)
		// 	}
		// 	fmt.Println("Expense Allocation Created:")
		case "5":
			fmt.Println("Exiting the application.")
			return

		default:
			fmt.Println("Invalid option. Try Again")
		}

	}

}
