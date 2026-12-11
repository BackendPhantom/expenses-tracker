package budget

import "github.com/google/uuid"
import "expensetracker/internal/domain"
import "expensetracker/internal/storage"
import "expensetracker/internal/category"
import "expensetracker/internal/utils"
import "time"

import "bufio"
import "os"
import "fmt"
import "strconv"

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

func GetBudget(state domain.State)[]domain.Budget{
	return state.Budgets
}

func SeedBudget() []domain.Budget {
	scanner := bufio.NewScanner(os.Stdin)
	var budgets []domain.Budget
	for {
		choice := utils.Menu("Budet Menu", "Add Budget", "Finish")
		switch choice {
		case "1":
			var budget domain.Budget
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

			categoryChoice := utils.Menu("List of Category", categoryOption...)
			choice, err := strconv.Atoi(categoryChoice)
			if err != nil || choice < 1 || choice > len(categories) {
				fmt.Println("Invalid Selection")
				continue
			}
			selectedCategory := categories[choice-1]
			categoryID := selectedCategory.ID
			budget.CategoryId = &categoryID

			fmt.Printf("Enter amount in KOBO: ")
			if !scanner.Scan() {
				return budgets
			}
			budget.AmountSubunit, _ = strconv.ParseInt(scanner.Text(), 10, 64)

			fmt.Printf("Enter Budget Description: ")
			if !scanner.Scan() {
				return budgets
			}
			budget.BudgetDescription = scanner.Text()

			fmt.Printf("Select budget period: ")
			for {
				periodChoice := utils.Menu("Budget Period", "Daily", "Weekly", "Monthly", "Yearly")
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
			budget.CreatedAt = time.Now()
			budget.UpdatedAt = time.Now()

			fmt.Print("Enter budget start date (YYYY-MM-DD): ")
			if !scanner.Scan() {
				return budgets
			}
			startDate, err := time.Parse("2006-01-02", scanner.Text())
			if err != nil {
				fmt.Println("Invalid date format. Pleae use YYYY-MM-DD")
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