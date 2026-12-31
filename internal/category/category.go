package category

import (
	"bufio"
	"expensetracker/internal/domain"

	// "expensetracker/internal/storage"
	"expensetracker/internal/utils"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

func CreateCategorys(categories ...domain.Category) []domain.Category {
	created := make([]domain.Category, 0, len(categories))

	for _, cat := range categories {
		cat.ID = uuid.New()
		cat.CreatedAt = time.Now()
		cat.UpdatedAt = time.Now()

		created = append(created, cat)
	}

	return created
}

func GetCategories(state domain.State, archivedCat ...bool) []domain.Category {
	showArchived := false
	if len(archivedCat) > 0 {
		showArchived = archivedCat[0]
	}
	activeCategories := make([]domain.Category, 0)

	for _, cat := range state.Categories {
		if len(strings.TrimSpace(cat.Name)) == 0 {
			continue
		}
		if !showArchived && cat.IsArchived {
			continue
		}
		cat.Name = utils.StringToTitleCase(cat.Name)
		activeCategories = append(activeCategories, cat)
	}

	return activeCategories
}

func SelectExistingCategory(scanner *bufio.Scanner, state domain.State) (*domain.Category, error) {
	categories := GetCategories(state)
	if len(categories) == 0 {
		return nil, fmt.Errorf("no active categories available; create a category before allocating an expense")
	}

	categoryOptions := make([]string, 0, len(categories))
	for _, cat := range categories {
		categoryOptions = append(categoryOptions, cat.Name)
	}

	selection := utils.Menu(scanner, "List of Categories", categoryOptions...)
	choice, err := strconv.Atoi(selection)
	if err != nil || choice < 1 || choice > len(categories) {
		return nil, fmt.Errorf("invalid category selection")
	}

	selectedCategory := categories[choice-1]
	return &selectedCategory, nil
}

func SelectOrCreateAllocationCategory(scanner *bufio.Scanner, state domain.State) (domain.State, *domain.Category, error) {

	for {
		categories := GetCategories(state)

		var categoriesOption []string

		for _, cat := range categories {
			categoriesOption = append(categoriesOption, cat.Name)
		}

		categoriesOption = append(categoriesOption, "Not Available")

		categoriesChoice := utils.Menu(
			scanner,
			"List of Categories",
			categoriesOption...,
		)

		categoryChoice, err := strconv.Atoi(categoriesChoice)

		if err != nil || categoryChoice < 1 || categoryChoice > len(categoriesOption) {
			fmt.Println("Invalid Selection")
			continue
		}

		// A valid category was selected.
		if categoryChoice <= len(categories) {
			selectedCategory := categories[categoryChoice-1]
			return state, &selectedCategory, nil
		}

		// The user selected "Not Available".
		createCategoryChoice := utils.Menu(
			scanner,
			"Create Category",
			"Yes",
			"No",
		)

		switch createCategoryChoice {
		case "1":
			newCategory := SeedCategory(scanner, state)

			if len(newCategory) == 0 {
				fmt.Println("No category was created.")
				continue
			}

			updatedState := state
			updatedState.Categories = append(updatedState.Categories, newCategory...)

			// if err := storage.File(updatedState); err != nil {
			// 	return state, nil, fmt.Errorf("failed to save category: %w", err)
			// }

			state = updatedState

			fmt.Println("New Category Created Successfully")

			// Loop again so the user can select the newly created category.

		case "2":
			return state, nil, nil

		default:
			fmt.Println("Invalid option. Try Again")
		}
	}
}

func SeedCategory(scanner *bufio.Scanner, state domain.State) []domain.Category {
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
			fmt.Println("Is this category active? \n Yes/No: ")
			for {
				isArchivedChoice := utils.Menu(scanner, "Is Category Active?", "Yes", "No")
				switch isArchivedChoice {
				case "1":
					category.IsArchived = false
				case "2":
					category.IsArchived = true
				default:
					fmt.Println("Invalid Selection")
					continue
				}
				break
			}

			categories = append(categories, category)
			if err := utils.ValidateCategoryName(state, categories...); err != nil {
				fmt.Println(err)
				categories = categories[:len(categories)-1] // Remove the last added category
				continue
			}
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

func EditCategory(scanner *bufio.Scanner, state domain.State) domain.Category {
	categories := GetCategories(state, true)
	var category domain.Category
	var categoriesOption []string
	for _, categorys := range categories {
		categoriesOption = append(categoriesOption, categorys.Name)
	}

	editChoice := utils.Menu(scanner, "Edit Categories", categoriesOption...)
	choice, err := strconv.Atoi(editChoice)
	if err != nil || choice < 1 || choice > len(categories) {
		fmt.Println("Invalid Selection")
		return category
	}
	selectedCategory := categories[choice-1]
	fmt.Print("Enter new category name: ")
	if scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name != "" {
			selectedCategory.Name = utils.StringToLowerCase(name)
		}
	}

	fmt.Print("Enter Description: ")
	if scanner.Scan() {
		desc := strings.TrimSpace(scanner.Text())
		if desc != "" {
			selectedCategory.Description = utils.StringToLowerCase(desc)
		}
	}

	isArchiveChoice := utils.Menu(scanner, "Is Archived Choice", "True", "False")
	switch isArchiveChoice {
	case "1":
		selectedCategory.IsArchived = true
	case "2":
		selectedCategory.IsArchived = false
	default:
		fmt.Println("Invalid option. Try Again")
	}

	return selectedCategory
}
