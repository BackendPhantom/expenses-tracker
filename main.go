package main

import (
	"expensetracker/internal/budget"
	"expensetracker/internal/category"
	"expensetracker/internal/expenses"
	"expensetracker/internal/storage"
	"expensetracker/internal/utils"
	"fmt"
)

// func seedExpenseWithAllocation(RecurringExpenseId uuid.UUID, CategoryID uuid.UUID) ([]domain.Expense, []domain.ExpenseAllocation) {

// 	expense := expenses.CreateExpenses(domain.Expense{
// 		RecurringExpenseID: &RecurringExpenseId,
// 		AmountSubunit:      50000,
// 		ExpenseDescription: "Monthly subscription",
// 		Date:               time.Now(),
// 	})

// 	expenseAllocation := expenses.CreateExpenseAllocations(domain.ExpenseAllocation{
// 		AmountSubunit: 50000,
// 		ExpenseID:     expense.ID[],
// 		CategoryID:    &CategoryID,
// 	})

// 	return expense, expenseAllocation
// }

func main() {
	state, err := storage.LoadState()
	if err != nil {
		panic(err)
	}

	for {
		choice := utils.Menu("Expense Tracker", "Create Category", "Create Budget", "Create Recurring Expense", "Create Expenses", "Create Expense Allocation", "Exit")
		switch choice {
		case "1":
			category := category.SeedCategory()
			state.Categories = append(state.Categories, category...)
			state.SchemaVersion++
			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Categories Created:")

		case "2":
			budget := budget.SeedBudget()
			state.Budgets = append(state.Budgets, budget...)
			state.SchemaVersion++
			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Budgets Created:")

		case "3":
			recurringExpense := expenses.SeedRecurringExpense()
			state.RecurringExpenses = append(state.RecurringExpenses, recurringExpense...)
			state.SchemaVersion++
			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Recurring Expense Created:")
		case "4":
			expenses := expenses.SeedExpenses()
			state.Expenses = append(state.Expenses, expenses...)
			state.SchemaVersion++
			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Expense Created:")

		case "5":
			expenses := expenses.SeedExpensesAllocation()
			state.Allocations = append(state.Allocations, expenses...)
			state.SchemaVersion++
			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Expense Created:")
		case "6":

			err = storage.File(state)
			if err != nil {
				panic(err)
			}
			fmt.Println("Exiting the application.")
			return

		default:
			fmt.Println("Invalid option. Try Again")
		}

	}

}
