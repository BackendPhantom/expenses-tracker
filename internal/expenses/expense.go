package expenses

import (
	"bufio"
	"expensetracker/internal/category"
	"expensetracker/internal/domain"

	// "expensetracker/internal/storage"
	"expensetracker/internal/utils"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

func CreateRecurringExpenses(expense ...domain.RecurringExpense) []domain.RecurringExpense {

	created := make([]domain.RecurringExpense, 0, len(expense))

	for _, exp := range expense {
		exp.ID = uuid.New()
		exp.CreatedAt = time.Now()
		exp.UpdatedAt = time.Now()

		created = append(created, exp)
	}

	return created
}

func CreateExpenses(expense ...domain.Expense) []domain.Expense {
	created := make([]domain.Expense, 0, len(expense))

	for _, exp := range expense {
		exp.ID = uuid.New()
		exp.CreatedAt = time.Now()
		exp.UpdatedAt = time.Now()
		created = append(created, exp)
	}

	return created
}

func CreateExpenseAllocations(expenseAllocation ...domain.ExpenseAllocation) []domain.ExpenseAllocation {
	created := make([]domain.ExpenseAllocation, 0, len(expenseAllocation))

	for _, expAll := range expenseAllocation {
		expAll.ID = uuid.New()
		expAll.CreatedAt = time.Now()
		expAll.UpdatedAt = time.Now()
		created = append(created, expAll)
	}
	return created
}

func GetExpenses(state domain.State) []domain.Expense {
	return state.Expenses
}
func GetRecurringExpenses(state domain.State, activeExp ...bool) []domain.RecurringExpense {
	showActive := true
	if len(activeExp) > 0 {
		showActive = activeExp[0]
	}
	activeRecurringExpenses := make([]domain.RecurringExpense, 0)

	for _, recExp := range state.RecurringExpenses {
		if len(strings.TrimSpace(recExp.Name)) == 0 {
			continue
		}
		if showActive && !recExp.IsActive {
			continue
		}
		activeRecurringExpenses = append(activeRecurringExpenses, recExp)
	}

	return activeRecurringExpenses
}
func GetExpenseAllocations(state domain.State) []domain.ExpenseAllocation {
	return state.Allocations
}

func SeedRecurringExpense(scanner *bufio.Scanner, state domain.State) []domain.RecurringExpense {

	var recurringExpenses []domain.RecurringExpense

	categories := category.GetCategories(state)
	var categoryOption []string
	for _, cat := range categories {

		categoryOption = append(categoryOption, cat.Name)
	}
	for {
		var recurringExpense domain.RecurringExpense
		choice := utils.Menu(scanner, "Recurring Expense Menu", "Add Recurring Expense", "Finish")
		switch choice {
		case "1":

			fmt.Printf("Enter Recurring Expense Name: ")
			if !scanner.Scan() {
				return recurringExpenses
			}
			if len(strings.TrimSpace(scanner.Text())) == 0 {
				fmt.Println("Recurring expense name cannot be empty")
				continue
			}
			recurringExpense.Name = utils.StringToLowerCase(scanner.Text())

			if len(categories) == 0 {
				fmt.Println("No categories avaliable. Create a category first")
				continue
			}

			categoryChoice := utils.Menu(scanner, "List of Categories", categoryOption...)
			choice, err := strconv.Atoi(categoryChoice)
			if err != nil || choice < 1 || choice > len(categories) {
				fmt.Println("Invalid Selection")
				continue
			}
			selectedcategory := categories[choice-1]
			recurringExpense.CategoryID = selectedcategory.ID
			fmt.Printf("Enter Expense Amount in Naira: ")
			if !scanner.Scan() {
				return recurringExpenses
			}
			amountNaira, err := strconv.ParseFloat(scanner.Text(), 64)
			decimaPlaces := amountNaira * 100

			if err != nil || decimaPlaces != math.Trunc(decimaPlaces) {
				fmt.Println("Invalid amount. Please enter a valid number.")
				continue
			}
			recurringExpense.AmountSubunit = utils.SavetoKobo(amountNaira)

			fmt.Printf("Enter Recurring expense description: ")
			if !scanner.Scan() {
				return recurringExpenses
			}
			recurringExpense.ExpenseDescription = utils.StringToLowerCase(scanner.Text())

			fmt.Printf("Is the recurring expense active")
			for {
				isActiveChoice := utils.Menu(scanner, "Active Menu", "True", "False")
				switch isActiveChoice {
				case "1":
					recurringExpense.IsActive = true
				case "2":
					recurringExpense.IsActive = false
				default:
					fmt.Println("Invalid Selection")
					continue
				}
				break

			}

			if recurringExpense.IsActive == true {
				fmt.Printf("Select expense period: ")
				for {
					freqChoice := utils.Menu(scanner, "Frequency Choice Menu", "Weekly", "Monthly", "Yearly")
					switch freqChoice {
					case "1":
						recurringExpense.Frequency = domain.WeeklyRecurring
					case "2":
						recurringExpense.Frequency = domain.MonthlyRecurring
					case "3":
						recurringExpense.Frequency = domain.YearlyRecurring
					default:
						fmt.Println("Invalid Period choice")
						continue
					}
					break
				}

				fmt.Print("Enter recurring expense start date (YYYY-MM-DD): ")
				if !scanner.Scan() {
					return recurringExpenses
				}
				startDate, err := time.Parse("2006-01-02", scanner.Text())
				if err != nil {
					fmt.Println("Invalid date format. Please use YYYY-MM-DD format")
					continue
				}

				if utils.ValidateAfterToday(startDate) {
					fmt.Println("Expense date cannot be in the future")
					continue
				}
				recurringExpense.StartDate = &startDate
				recurringExpense.EndDate = nil
				nextDate, err := utils.CalculateNextOccurenceDate(startDate, recurringExpense.Frequency)
				if err != nil {
					fmt.Println(err)
					continue
				}
				recurringExpense.NextOccurrenceDate = &nextDate

			} else {
				fmt.Print("Enter recurring expense start date (YYYY-MM-DD): ")
				if !scanner.Scan() {
					return recurringExpenses
				}
				startDate, startErr := time.Parse("2006-01-02", scanner.Text())
				if startErr != nil {
					fmt.Println("Invalid date format. Please use YYYY-MM-DD format")
					continue
				}
				fmt.Print("Enter recurring expense end date (YYYY-MM-DD): ")
				if !scanner.Scan() {
					return recurringExpenses
				}
				endDate, endErr := time.Parse("2006-01-02", scanner.Text())
				if endErr != nil {
					fmt.Println("Invalid date format. Please use YYYY-MM-DD format")
					continue
				}
				if err := utils.ValidateRecurringEndDate(startDate, endDate); err != nil {
					fmt.Println(err)
					continue
				}
				fmt.Printf("Select expense period: ")
				for {
					freqChoice := utils.Menu(scanner, "Frequency Choice Menu", "Weekly", "Monthly", "Yearly")
					switch freqChoice {
					case "1":
						recurringExpense.Frequency = domain.WeeklyRecurring
					case "2":
						recurringExpense.Frequency = domain.MonthlyRecurring
					case "3":
						recurringExpense.Frequency = domain.YearlyRecurring
					default:
						fmt.Println("Invalid Period choice")
						continue
					}
					break
				}

				recurringExpense.StartDate = &startDate
				recurringExpense.EndDate = &endDate
				recurringExpense.NextOccurrenceDate = nil
			}
			recurringExpenses = append(recurringExpenses, recurringExpense)
		case "2":
			fmt.Println("Added Expense Successfully")
			return CreateRecurringExpenses(recurringExpenses...)
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}
	}
}

func SeedExpenses(scanner *bufio.Scanner, state domain.State) (domain.State, domain.ExpenseData) {
	var expenseData domain.ExpenseData

	recurringExpense := GetRecurringExpenses(state)

	var recurringExpenseOption []string
	for _, recExp := range recurringExpense {
		recurringExpenseOption = append(recurringExpenseOption, recExp.Name)
	}

	for {
		var expense domain.Expense
		choice := utils.Menu(scanner, "Expense Menu", "Add Expense", "Exit")
		switch choice {
		case "1":

			fmt.Printf("Enter Expense Title: ")
			if !scanner.Scan() {
				return state, expenseData
			}
			if len(strings.TrimSpace(scanner.Text())) == 0 {
				fmt.Println("Expense title cannot be empty")
				continue
			}
			expense.Title = utils.StringToLowerCase(scanner.Text())

			isRecurring := utils.Menu(scanner, "Is Recurring Expense", "True", "False")

			switch isRecurring {
			case "1":

				if len(recurringExpense) == 0 {
					fmt.Println("No recurring Expense.")
					continue
				}
				recurringExpeneChoice := utils.Menu(scanner, "List of recurring expense", recurringExpenseOption...)
				choice, err := strconv.Atoi(recurringExpeneChoice)
				if err != nil || choice < 1 || choice > len(recurringExpense) {
					fmt.Println("Invalid Selection")
					continue
				}
				selectedRecurringExpense := recurringExpense[choice-1]
				expense.RecurringExpenseID = &selectedRecurringExpense.ID
				expense.AmountSubunit = selectedRecurringExpense.AmountSubunit
				expense.ExpenseDescription = selectedRecurringExpense.ExpenseDescription
				if selectedRecurringExpense.StartDate == nil {
					fmt.Println("This recurring expense has no valid start date")
					continue
				}
				fmt.Print("Enter expense date (YYYY-MM-DD): ")
				if !scanner.Scan() {
					return state, expenseData
				}
				startDate, err := time.Parse("2006-01-02", scanner.Text())
				if err != nil {
					fmt.Println("Invalid date format. Please use YYYY-MM-DD format")
					continue
				}

				if utils.ValidateAfterToday(startDate) {
					fmt.Println("Expense date cannot be in the future")
					continue
				}
				if startDate.Before(*selectedRecurringExpense.StartDate) {
					fmt.Println("Expense date cannot be before the recurring expense start date")
					continue
				}

				if !selectedRecurringExpense.IsActive &&
					selectedRecurringExpense.EndDate != nil &&
					startDate.After(*selectedRecurringExpense.EndDate) {
					fmt.Println("Expense date cannot be after the recurring expense end date")
					continue
				}
				expense.Date = startDate
			case "2":
				expense.RecurringExpenseID = nil
				fmt.Printf("Enter Expense Amount in Naira: ")
				if !scanner.Scan() {
					return state, expenseData
				}
				amountNaira, err := strconv.ParseFloat(scanner.Text(), 64)

				if err != nil || amountNaira <= 0 || math.Trunc(amountNaira*100) != amountNaira*100 {
					fmt.Println("Invalid amount.")
					continue
				}
				expense.AmountSubunit = utils.SavetoKobo(amountNaira)

				fmt.Printf("Enter Expense Description: ")
				if !scanner.Scan() {
					return state, expenseData
				}
				if len(strings.TrimSpace(scanner.Text())) == 0 {
					fmt.Println("Expense description cannot be empty")
					continue
				}
				expense.ExpenseDescription = utils.StringToLowerCase(scanner.Text())

				fmt.Printf("Enter expense date (YYYY-MM-DD): ")
				if !scanner.Scan() {
					return state, expenseData
				}
				startDate, err := time.Parse("2006-01-02", scanner.Text())
				if err != nil {
					fmt.Println("Invalid date format. Please use YYYY-MM-DD format")
					continue
				}
				if utils.ValidateAfterToday(startDate) {
					fmt.Println("Expense date cannot be in the future")
					continue
				}
				expense.Date = startDate

			default:
				fmt.Println("Invalid option. Try Again")
				continue
			}
			createdExpense := CreateExpenses(expense)[0]
			updatedState, expensesAllocation, allocationComplete := SeedExpensesAllocation(scanner, state, createdExpense)
			state = updatedState
			if !allocationComplete {
				fmt.Println("Expense was not created because its allocations were incomplete.")
				continue
			}
			expenseData.Expenses = append(expenseData.Expenses, createdExpense)
			expenseData.ExpenseAllocation = append(expenseData.ExpenseAllocation, expensesAllocation...)

		case "2":
			fmt.Println("Added Expense Successfully")
			return state, expenseData
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}

	}

}

func SeedExpensesAllocation(scanner *bufio.Scanner, state domain.State, expenses domain.Expense) (domain.State, []domain.ExpenseAllocation, bool) {
	var allocations []domain.ExpenseAllocation

	categories := category.GetCategories(state)

	var categoriesOption []string

	for _, cat := range categories {
		categoriesOption = append(categoriesOption, cat.Name)
	}
	categoriesOption = append(categoriesOption, "Not Available")

	for {
		var allocation domain.ExpenseAllocation
		choices := utils.Menu(scanner, "Expenses Allocation Menu", "Create Expenses Allocation", "Exit")
		switch choices {
		case "1":

			hasCategory := utils.Menu(
				scanner,
				"Allocation Has Category",
				"True",
				"False",
			)

			switch hasCategory {
			case "1":
				var selectedCategory *domain.Category

				updatedState, selectedCategory, err := category.SelectOrCreateAllocationCategory(
					scanner,
					state,
				)

				if err != nil {
					fmt.Println(err)
					continue
				}

				state = updatedState

				if selectedCategory != nil {
					allocation.CategoryID = &selectedCategory.ID
				} else {
					allocation.CategoryID = nil
				}

			case "2":
				allocation.CategoryID = nil

			default:
				fmt.Println("Invalid option. Try Again")
				continue
			}
			allocation.ExpenseID = expenses.ID

			fmt.Printf("Enter Expense Amount in Naira: ")
			if !scanner.Scan() {
				return state, nil, false
			}
			amountNaira, err := strconv.ParseFloat(scanner.Text(), 64)

			if err != nil || amountNaira <= 0 || math.Trunc(amountNaira*100) != amountNaira*100 {
				fmt.Println("Invalid amount.")
				continue
			}
			amount := utils.SavetoKobo(amountNaira)

			allocation.AmountSubunit = amount
			allocationAmounts := []int64{allocation.AmountSubunit}
			for _, existingAllocation := range state.Allocations {
				if existingAllocation.ExpenseID == expenses.ID {
					allocationAmounts = append(allocationAmounts, existingAllocation.AmountSubunit)
				}
			}
			for _, pendingAllocation := range allocations {
				if pendingAllocation.ExpenseID == expenses.ID {
					allocationAmounts = append(allocationAmounts, pendingAllocation.AmountSubunit)
				}
			}
			if err := utils.ValidateExpenseAllocation(expenses.AmountSubunit, allocationAmounts...); err != nil {
				fmt.Println(err)
				continue
			}
			allocations = append(allocations, allocation)

			if err := utils.ValidateAllocation(state, allocations); err != nil {
				allocations = allocations[:len(allocations)-1]
				fmt.Println(err)
				continue
			}
			if err := utils.ValidateAllocationBudget(state, allocations, expenses); err != nil {
				allocations = allocations[:len(allocations)-1]
				// fmt.Println(err)
				continue
			}

		case "2":
			var totalAllocated int64

			for _, existingAllocation := range state.Allocations {
				if existingAllocation.ExpenseID == expenses.ID {
					totalAllocated += existingAllocation.AmountSubunit
				}
			}

			for _, pendingAllocation := range allocations {
				totalAllocated += pendingAllocation.AmountSubunit
			}

			if totalAllocated != expenses.AmountSubunit {
				fmt.Printf(
					"Allocations total %d; they must equal %d\n",
					totalAllocated,
					expenses.AmountSubunit,
				)
				return state, nil, false
			}

			fmt.Println("Expense Allocation Created:")
			return state, CreateExpenseAllocations(allocations...), true
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}
	}
}
