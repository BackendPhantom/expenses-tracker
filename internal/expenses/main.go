package expenses

import (
	"bufio"
	"expensetracker/internal/category"
	"expensetracker/internal/domain"
	"expensetracker/internal/storage"
	"expensetracker/internal/utils"
	"fmt"
	"os"
	"strconv"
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

func SeedRecurringExpense() []domain.RecurringExpense {
	scanner := bufio.NewScanner(os.Stdin)
	var recurringExpenses []domain.RecurringExpense
	for {
		choice := utils.Menu("Recurring Expense Menu", "Add RecurringExpense", "Finish")
		switch choice {
		case "1":
			var recurringExpense domain.RecurringExpense
			state, err := storage.LoadState()
			if err != nil {
				panic(err)
			}
			categories := category.GetCategories(state)
			if len(categories) == 0 {
				fmt.Println("No categories avaliable. Create a category first")
			}
			var categoryOption []string
			for _, cat := range categories {
				categoryOption = append(categoryOption, cat.Name)
			}
			categoryChoice := utils.Menu("List of Categories", categoryOption...)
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
				isActiveChoice := utils.Menu("Active Menu", "True", "False")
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
					freqChoice := utils.Menu("Frequency Choice Menu", "Daily", "Weekly", "Monthly", "Yearly")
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

func SeedExpenses() []domain.Expense {
	scanner := bufio.NewScanner(os.Stdin)

	var expenses []domain.Expense

	for {
		choice := utils.Menu("Expense Menu", "Add Expense", "Exit")
		switch choice {
		case "1":
			var expense domain.Expense
			state, err := storage.LoadState()
			if err != nil {
				panic(err)
			}
			recurringExpense := GetRecurringExpenses(state)
			if len(recurringExpense) == 0 {
				fmt.Println("No recurring Expense.")
			}
			var recurringExpenseOption []string
			for _, recExp := range recurringExpense {
				recurringExpenseOption = append(recurringExpenseOption, recExp.ID.String())
			}
			recurringExpeneChoice := utils.Menu("List of recurring expense", recurringExpenseOption...)
			choice, err := strconv.Atoi(recurringExpeneChoice)
			if err != nil || choice < 1 || choice > len(recurringExpense) {
				fmt.Println("Invalid Selection")
				continue
			}
			selectedRecurringExpense := recurringExpense[choice-1]
			expense.RecurringExpenseID = &selectedRecurringExpense.ID

			fmt.Printf("Enter Expense Amount in Kobo: ")
			if !scanner.Scan() {
				return expenses
			}
			expense.AmountSubunit, err = strconv.ParseInt(scanner.Text(), 10, 64)
			if err != nil {
				fmt.Println("Invalid Interger")
				continue
			}

			fmt.Printf("Enter Expense Description: ")
			if !scanner.Scan() {
				return expenses
			}
			expense.ExpenseDescription = utils.StringToLowerCase(scanner.Text())

			fmt.Printf("Enter expense date (YYYY-MM-DD): ")
			if !scanner.Scan() {
				return expenses
			}
			startDate, err := time.Parse("2006-01-02", scanner.Text())
			if err != nil {
				fmt.Println("Invalid date format. Please use YYYY-MM-DD format")
				continue
			}
			expense.Date = startDate
			expenses = append(expenses, expense)
		case "2":
			fmt.Println("Added Expense Successfully")
			return CreateExpenses(expenses...)
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}

	}

}

func SeedExpensesAllocation() []domain.ExpenseAllocation {
	scanner := bufio.NewScanner(os.Stdin)
	var allocations []domain.ExpenseAllocation

	for {
		choices := utils.Menu("Expenses Allocation Menu", "Add Expenses", "Exit")
		switch choices {
		case "1":
			var allocation domain.ExpenseAllocation
			state, err := storage.LoadState()
			if err != nil {
				panic(err)
			}
			categories := category.GetCategories(state)
			expenses := GetExpenses(state)

			if len(categories) == 0 || len(expenses) == 0 {
				fmt.Println("No valid categoriesor expenses")
			}

			var expensesOption []string
			var categoriesOption []string

			for _, exp := range expenses {
				expensesOption = append(expensesOption, exp.ID.String())
			}
			expensesChoice := utils.Menu("List of Expense", expensesOption...)
			expenseChoice, expErr := strconv.Atoi(expensesChoice)
			if expErr != nil || expenseChoice < 1 || expenseChoice > len(expenses) {
				fmt.Println("Invalid Selection")
				continue
			}
			selectedExpense := expenses[expenseChoice-1]

			for _, cat := range categories {
				categoriesOption = append(categoriesOption, cat.Name)
			}
			categoriesChoice := utils.Menu("List of Categories", categoriesOption...)
			categoryChoice, catErr := strconv.Atoi(categoriesChoice)
			if catErr != nil || categoryChoice < 1 || categoryChoice > len(categories) {
				fmt.Println("Invalid Selection")
				continue
			}
			selectedCategory := categories[categoryChoice-1]

			allocation.ExpenseID = selectedExpense.ID
			allocation.CategoryID = &selectedCategory.ID

			fmt.Printf("Enter Allocation Amount in Kobo: ")
			if !scanner.Scan() {
				return allocations
			}
			allocation.AmountSubunit, err = strconv.ParseInt(scanner.Text(), 10, 64)
			if err != nil {
				fmt.Println("Invalid Interger")
				continue
			}
			allocations = append(allocations, allocation)
		case "2":
			fmt.Println("Added Allocations Successfully")
			return CreateExpenseAllocations(allocations...)
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}
	}
}
