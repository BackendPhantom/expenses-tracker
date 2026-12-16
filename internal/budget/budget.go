package budget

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

func CreateBudgets(budgets ...domain.Budget) []domain.Budget {
	created := make([]domain.Budget, 0, len(budgets))

	for _, bud := range budgets {
		bud.ID = uuid.New()
		bud.CreatedAt = time.Now()
		bud.UpdatedAt = time.Now()

		created = append(created, bud)
	}

	return created
}

func GetBudget(state domain.State) []domain.Budget {

	return state.Budgets
}

func HasCategory(budgets []domain.Budget, ferquency domain.BudgetPeriod, categoryID uuid.UUID) bool {
	for _, b := range budgets {
		if b.CategoryId != nil && *b.CategoryId == categoryID  && b.BudgetPeriod == ferquency{
			return true
		}
	}
	return false
}

func SeedBudget(scanner *bufio.Scanner, state domain.State) []domain.Budget {
	var budgets []domain.Budget
	var budget domain.Budget
	categories := category.GetCategories(state)
	var categoryOption []string
	for _, cat := range categories {
		categoryOption = append(categoryOption, cat.Name)
	}
	for {
		choice := utils.Menu(scanner, "Budet Menu", "Add Budget", "Finish")
		switch choice {
		case "1":
			fmt.Printf("Enter Budget Name: ")
			if !scanner.Scan() {
				return budgets
			}
			if len(strings.TrimSpace(scanner.Text())) == 0 {
				fmt.Println("Budget name cannot be empty")
				continue
			}
			budget.Name = utils.StringToLowerCase(scanner.Text())

			if len(categories) == 0 {
				fmt.Println("No categories avaliable. Create a category first")
				continue
			}

			categoryChoice := utils.Menu(scanner, "List of Category", categoryOption...)
			choice, err := strconv.Atoi(categoryChoice)
			if err != nil || choice < 1 || choice > len(categories) {
				fmt.Println("Invalid Selection")
				continue
			}
			selectedCategory := categories[choice-1]
			
			categoryID := selectedCategory.ID

			fmt.Printf("Select budget period: ")
			for {
				periodChoice := utils.Menu(scanner, "Budget Period", "Daily", "Weekly", "Monthly", "Yearly")
				switch periodChoice {
				case "1":
					budget.BudgetPeriod = domain.Daily

				case "2":
					budget.BudgetPeriod = domain.Weekly
				case "3":
					budget.BudgetPeriod = domain.Monthly
				case "4":
					budget.BudgetPeriod = domain.Yearly

				default:
					fmt.Println("Invalid budget period")
					continue
				}
				break
			}
			if HasCategory(state.Budgets, budget.BudgetPeriod, selectedCategory.ID) {
				fmt.Println("This category has a budget")
				continue
			}
			budget.CategoryId = &categoryID

			fmt.Printf("Enter amount in naira: ")
			if !scanner.Scan() {
				return budgets
			}

			amountNaira, err := strconv.ParseFloat(scanner.Text(), 10)
			decimaPlaces := amountNaira * 100

			if err != nil || decimaPlaces != math.Trunc(decimaPlaces) {
				fmt.Println("Invalid amount. Please enter a valid number.")
				continue
			}
			budget.AmountSubunit = utils.SavetoKobo(amountNaira)

			fmt.Printf("Enter Budget Description: ")
			if !scanner.Scan() {
				return budgets
			}
			if len(strings.TrimSpace(scanner.Text())) == 0 {
				fmt.Println("Budget description cannot be empty")
				continue
			}
			budget.BudgetDescription = utils.StringToLowerCase(scanner.Text())

			

			fmt.Print("Enter budget start date (YYYY-MM-DD): ")
			if !scanner.Scan() {
				return budgets
			}
			startDate, err := time.Parse("2006-01-02", scanner.Text())
			if err != nil {
				fmt.Println("Invalid date format. Pleae use YYYY-MM-DD")
				continue
			}
			if startDate.Before(time.Now()) {
				fmt.Println("Start date cannot be in the past")
				continue
			}
			budget.StartDate = startDate
			budget.EndDate = nil

			budgets = append(budgets, budget)
			fmt.Println("Budget Created Successfully")

		case "2":
			fmt.Println("Fininshed collectng budget.")
			return CreateBudgets(budgets...)
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}

	}
}
