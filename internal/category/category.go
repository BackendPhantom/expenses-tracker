package category

import (
	"bufio"
	"expensetracker/internal/domain"
	"expensetracker/internal/utils"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func CreateCategorys(categories ...domain.Category) []domain.Category {
	created := make([]domain.Category, 0, len(categories))

	for _, cat := range categories {
		cat.ID = uuid.New()
		cat.CreatedAt = time.Now()

		created = append(created, cat)
	}

	return created
}

func GetCategories(state domain.State) []domain.Category {
	activeCategories := make([]domain.Category, 0)
	for _, cat := range state.Categories {
		if len(strings.TrimSpace(cat.Name)) == 0 {
			continue
		}
		cat.Name = utils.StringToTitleCase(cat.Name)
		activeCategories = append(activeCategories, cat)
	}
	
	return activeCategories
}

func SeedCategory(scanner *bufio.Scanner) []domain.Category {
	var categories []domain.Category
	for {
		choice := utils.Menu(scanner, "Category Menu", "Add Category", "Finish")
		switch choice {
		case "1":
			var category domain.Category
			fmt.Print("Enter category name: ")
			if !scanner.Scan() {
				return categories
			}
			if len(strings.TrimSpace(scanner.Text())) == 0 {
				fmt.Println("Category name cannot be empty")
				continue
			}
			category.Name = utils.StringToLowerCase(scanner.Text())

			fmt.Print("Enter Description: ")
			if !scanner.Scan() {
				return categories
			}
			if len(strings.TrimSpace(scanner.Text())) == 0 {
				fmt.Println("Category description cannot be empty")
				continue
			}
			category.Description = utils.StringToLowerCase(scanner.Text())
			fmt.Println("Is this category active. \n Yes/No: ")
			isActiveChoice := utils.Menu(scanner, "Is Active Choice", "Yes", "No")
			switch isActiveChoice {
			case "1":
				category.IsArchived = false
			case "2":
				category.IsArchived = true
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
