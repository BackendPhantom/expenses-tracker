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

func HasBudgetForCategoryAndPeriod(
	frequency domain.BudgetPeriod,
	categoryID *uuid.UUID,
	startDate time.Time,
	endDate *time.Time,
	budgetSets ...[]domain.Budget,
) bool {
	for _, budgets := range budgetSets {
		for _, budget := range budgets {
			if budget.BudgetPeriod != frequency || !sameCategory(budget.CategoryId, categoryID) {
				continue
			}

			if budget.EndDate != nil && startDate.After(*budget.EndDate) {
				continue
			}
			if endDate != nil && budget.StartDate.After(*endDate) {
				continue
			}
			return true
		}
	}
	return false
}

func sameCategory(first, second *uuid.UUID) bool {
	if first == nil || second == nil {
		return first == nil && second == nil
	}
	return *first == *second
}

func CalculateBudgetEndDate(startDate time.Time, period domain.BudgetPeriod) (time.Time, error) {
	switch period {
	case domain.Weekly:
		return startDate.AddDate(0, 0, 7), nil
	case domain.Monthly:
		return startDate.AddDate(0, 1, 0), nil
	case domain.Yearly:
		return startDate.AddDate(1, 0, 0), nil
	default:
		return time.Time{}, fmt.Errorf("invalid budget period: %s", period)
	}
}

func SeedBudget(scanner *bufio.Scanner, state domain.State) (domain.State, []domain.Budget) {
	var budgets []domain.Budget
	for {
		choice := utils.Menu(scanner, "Budet Menu", "Add Budget", "Finish")
		switch choice {
		case "1":
			var budget domain.Budget
			fmt.Printf("Enter Budget Name: ")
			if !scanner.Scan() {
				return state, budgets
			}
			if len(strings.TrimSpace(scanner.Text())) == 0 {
				fmt.Println("Budget name cannot be empty")
				continue
			}
			budget.Name = utils.StringToLowerCase(scanner.Text())

			hasCategory := utils.Menu(
				scanner,
				"Budget Has Category",
				"True",
				"False",
			)
			var categoryID *uuid.UUID

			switch hasCategory {
			case "1":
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
					categoryID = &selectedCategory.ID
				}
			case "2":
			default:
				fmt.Println("Invalid Option. Try again")
				continue
			}
			budget.CategoryId = categoryID

			for {
				periodChoice := utils.Menu(scanner, "Budget Period", "Weekly", "Monthly", "Yearly")
				switch periodChoice {
				case "1":
					budget.BudgetPeriod = domain.Weekly
				case "2":
					budget.BudgetPeriod = domain.Monthly
				case "3":
					budget.BudgetPeriod = domain.Yearly
				default:
					fmt.Println("Invalid budget period")
					continue
				}
				break
			}

			fmt.Printf("Enter amount in naira: ")
			if !scanner.Scan() {
				return state, budgets
			}

			amountNaira, err := strconv.ParseFloat(scanner.Text(), 64)
			decimaPlaces := amountNaira * 100

			if err != nil || amountNaira <= 0 || decimaPlaces != math.Trunc(decimaPlaces) {
				fmt.Println("Invalid amount. Please enter a valid number.")
				continue
			}
			budget.AmountSubunit = utils.SavetoKobo(amountNaira)

			fmt.Printf("Enter Budget Description: ")
			if !scanner.Scan() {
				return state, budgets
			}
			if len(strings.TrimSpace(scanner.Text())) == 0 {
				fmt.Println("Budget description cannot be empty")
				continue
			}
			budget.BudgetDescription = utils.StringToLowerCase(scanner.Text())

			fmt.Print("Enter budget start date (YYYY-MM-DD): ")
			if !scanner.Scan() {
				return state, budgets
			}
			startDate, err := time.ParseInLocation("2006-01-02", scanner.Text(), time.Local)
			if err != nil {
				fmt.Println("Invalid date format. Pleae use YYYY-MM-DD")
				continue
			}
			endDate, err := CalculateBudgetEndDate(startDate, budget.BudgetPeriod)
			if err != nil {
				fmt.Println(err)
				continue
			}
			if HasBudgetForCategoryAndPeriod(
				budget.BudgetPeriod,
				budget.CategoryId,
				startDate,
				&endDate,
				state.Budgets,
				budgets,
			) {
				fmt.Println("A budget for this category and period already overlaps these dates")
				continue
			}

			budget.StartDate = startDate
			budget.EndDate = &endDate

			budgets = append(budgets, budget)
			fmt.Println("Budget Created Successfully")

		case "2":
			fmt.Println("Fininshed collectng budget.")
			return state, CreateBudgets(budgets...)
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}

	}
}

func SeedBudgetSummary(state domain.State) []domain.BudgetSummary {

	allocationData := make(map[uuid.UUID]int64)

	var summaries []domain.BudgetSummary

	for _, allocation := range state.Allocations {
		if allocation.CategoryID != nil {
			allocationData[*allocation.CategoryID] += allocation.AmountSubunit

		}
	}

	for _, budget := range state.Budgets {
		var summary domain.BudgetSummary

		spent := allocationData[*budget.CategoryId]
		remaining := budget.AmountSubunit - spent
		percentageSpent := 0.0
		if budget.AmountSubunit > 0 {
			percentageSpent = (float64(spent) / float64(budget.AmountSubunit)) * 100
		}
		summary.BudgetID = budget.ID
		summary.PeriodStartDate = budget.StartDate
		summary.PeriodEndDate = *budget.EndDate
		summary.AmountSubunitLimit = budget.AmountSubunit
		summary.AmountSubunitSpent = spent
		summary.AmountSubunitRemaining = remaining
		summary.PercentageSpent = percentageSpent

		summaries = append(summaries, summary)
	}
	return summaries
}
