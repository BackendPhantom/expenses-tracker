package category

import "expensetracker/internal/domain"
import "expensetracker/internal/utils"
import "github.com/google/uuid"
import "time"
import "bufio"
import "fmt"
import "os"

func CreateCategorys(categories... domain.Category) []domain.Category{
	created := make([]domain.Category, 0, len(categories))

	for _, cat := range categories{
	cat.ID = uuid.New()
	cat.CreatedAt = time.Now()

	created = append(created, cat)
	}
	
	return created
}

func GetCategories(state domain.State)[]domain.Category {
	return state.Categories
}

func SeedCategory() []domain.Category {
	scanner := bufio.NewScanner(os.Stdin)
	var categories []domain.Category
	for {
		choice := utils.Menu("Category Menu", "Add Category", "Finish")
		switch choice {
		case "1":
			var category domain.Category
			fmt.Print("Enter category name: ")
			if !scanner.Scan() {
				return categories
			}
			category.Name = utils.StringToLowerCase(scanner.Text())

			fmt.Print("Enter Description: ")
			if !scanner.Scan() {
				return categories
			}
			category.Description = utils.StringToLowerCase(scanner.Text())
			fmt.Println("Is this category active. \n Yes/No: ")
			isActiveChoice := utils.Menu("Is Active Choice","Yes", "No")
			switch isActiveChoice{
			case "1":
				category.IsArchived = true
			case "2":
				category.IsArchived = false
			default:
				fmt.Println("Invalid Option")
			}
			categories = append(categories, category)
			fmt.Println("Category Created Successfully")

		case "2":
			fmt.Println("Fininshed collectng category.")
			return CreateCategorys(categories...)
		default:
			fmt.Println("Invalid option. Try Again")
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}
	}

}
