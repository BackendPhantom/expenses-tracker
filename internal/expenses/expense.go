package expenses

import (
	"bufio"
	"expensetracker/internal/category"
	"expensetracker/internal/domain"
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
func GetRecurringExpenses(state domain.State) []domain.RecurringExpense {
	return state.RecurringExpenses
}
func GetExpenseAllocations(state domain.State) []domain.ExpenseAllocation {
	return state.Allocations
}

func SeedRecurringExpense(scanner *bufio.Scanner, state domain.State) []domain.RecurringExpense {

	var recurringExpenses []domain.RecurringExpense
	var recurringExpense domain.RecurringExpense

	categories := category.GetCategories(state)
	var categoryOption []string
	for _, cat := range categories {

		categoryOption = append(categoryOption, cat.Name)
	}
	for {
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
			fmt.Printf("Enter Amount in Kobo: ")
			if !scanner.Scan() {
				return recurringExpenses
			}
			amount, err := strconv.ParseInt(scanner.Text(), 10, 64)
			if err != nil {
				fmt.Println("Invalid Input. Please input a valid number")
				continue
			}
			recurringExpense.AmountSubunit = amount

			fmt.Printf("Enter Recurringexpense description: ")
			if !scanner.Scan() {
				return recurringExpenses
			}
			recurringExpense.ExpenseDescription = utils.StringToLowerCase(scanner.Text())

			fmt.Printf("Is the recurringexpense active")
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
					freqChoice := utils.Menu(scanner, "Frequency Choice Menu", "Daily", "Weekly", "Monthly", "Yearly")
					switch freqChoice {
					case "1":
						recurringExpense.Frequency = domain.DailyRecurring
					case "2":
						recurringExpense.Frequency = domain.WeeklyRecurring
					case "3":
						recurringExpense.Frequency = domain.MonthlyRecurring
					case "4":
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
				recurringExpense.StartDate = &startDate
				recurringExpense.EndDate = nil
				nextDate, err := utils.CalculateNextOccurenceDate(startDate, recurringExpense.Frequency)
				if err != nil {
					fmt.Println(err)
					continue
				}
				recurringExpense.NextOccurrenceDate = &nextDate

			} else {
				endDate := time.Now()
				recurringExpense.StartDate = nil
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

func SeedExpenses(scanner *bufio.Scanner, state domain.State) (expenseData domain.ExpenseData) {

	recurringExpense := GetRecurringExpenses(state)

	var recurringExpenseOption []string
	for _, recExp := range recurringExpense {
		recurringExpenseOption = append(recurringExpenseOption, recExp.Name)
	}

	for {
		choice := utils.Menu(scanner, "Expense Menu", "Add Expense", "Exit")
		switch choice {
		case "1":
			var expense domain.Expense

			fmt.Printf("Enter Expense Title: ")
			if !scanner.Scan() {
				return expenseData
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
			case "2":
				expense.RecurringExpenseID = nil
			default:
				fmt.Println("Invalid option. Try Again")
				continue
			}

			fmt.Printf("Enter Expense Amount in Naira: ")
			if !scanner.Scan() {
				return expenseData
			}
			amountNaira, err := strconv.ParseFloat(scanner.Text(), 10)
			decimaPlaces := amountNaira * 100

			if err != nil || decimaPlaces != math.Trunc(decimaPlaces) {
				fmt.Println("Invalid amount. Please enter a valid number.")
				continue
			}
			expense.AmountSubunit = utils.SavetoKobo(amountNaira)

			fmt.Printf("Enter Expense Description: ")
			if !scanner.Scan() {
				return expenseData
			}
			expense.ExpenseDescription = utils.StringToLowerCase(scanner.Text())

			fmt.Printf("Enter expense date (YYYY-MM-DD): ")
			if !scanner.Scan() {
				return expenseData
			}
			startDate, err := time.Parse("2006-01-02", scanner.Text())
			if err != nil {
				fmt.Println("Invalid date format. Please use YYYY-MM-DD format")
				continue
			}
			if startDate.Before(time.Now()) {
				fmt.Println("Start date cannot be in the past")
				continue
			}
			expense.Date = startDate
			createdExpense := CreateExpenses(expense)[0]
			expenseData.Expenses = append(expenseData.Expenses, createdExpense)
			expensesAllocation := SeedExpensesAllocation(scanner, state, createdExpense)
			expenseData.ExpenseAllocation = append(expenseData.ExpenseAllocation, expensesAllocation...)

		case "2":
			fmt.Println("Added Expense Successfully")
			return expenseData
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}

	}

}

func SeedExpensesAllocation(scanner *bufio.Scanner, state domain.State, expenses domain.Expense) []domain.ExpenseAllocation {
	var allocations []domain.ExpenseAllocation
	var allocation domain.ExpenseAllocation
	categories := category.GetCategories(state)

	var categoriesOption []string

	for _, cat := range categories {
		categoriesOption = append(categoriesOption, cat.Name)
	}

	for {
		choices := utils.Menu(scanner, "Expenses Allocation Menu", "Create Expenses Allocation", "Exit")
		switch choices {
		case "1":

			if len(categories) == 0 {
				fmt.Println("No valid categories exist.")
				continue
			}
			categoriesChoice := utils.Menu(scanner, "List of Categories", categoriesOption...)

			categoryChoice, catErr := strconv.Atoi(categoriesChoice)
			if catErr != nil || categoryChoice < 1 || categoryChoice > len(categories) {
				fmt.Println("Invalid Selection")
				continue
			}
			selectedCategory := categories[categoryChoice-1]
			allocation.CategoryID = selectedCategory.ID

			allocation.ExpenseID = expenses.ID

			fmt.Printf("Enter Allocation Amount in Kobo: ")
			if !scanner.Scan() {
				return allocations
			}
			amount, err := strconv.ParseInt(scanner.Text(), 10, 64)
			if err != nil {
				fmt.Println("Invalid Interger")
				continue
			}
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

		case "2":
			fmt.Println("Expense Allocation Created:")
			return CreateExpenseAllocations(allocations...)
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}
	}
}
