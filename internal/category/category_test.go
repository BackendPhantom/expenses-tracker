package category


import (
	"bufio"
	"strings"
	"testing"

	"expensetracker/internal/domain"

	"github.com/google/uuid"
)

func TestSelectExistingCategory(t *testing.T) {
	categoryID := uuid.New()
	state := domain.State{Categories: []domain.Category{{ID: categoryID, Name: "food"}}}
	scanner := bufio.NewScanner(strings.NewReader("1\n"))

	selected, err := SelectExistingCategory(scanner, state)
	if err != nil {
		t.Fatalf("SelectExistingCategory() error = %v", err)
	}
	if selected == nil || selected.ID != categoryID {
		t.Fatalf("SelectExistingCategory() = %v, want category %s", selected, categoryID)
	}
}

func TestSelectExistingCategoryRequiresCategory(t *testing.T) {
	selected, err := SelectExistingCategory(bufio.NewScanner(strings.NewReader("")), domain.NewState())
	if err == nil {
		t.Fatal("SelectExistingCategory() error = nil, want an error when no active category exists")
	}
	if selected != nil {
		t.Fatalf("SelectExistingCategory() = %v, want nil", selected)
	}
}