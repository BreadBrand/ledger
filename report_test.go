package ledger

import (
	"errors"
	"maps"
	"strings"
	"testing"
)

// same category is added together, differnt ones stay separate
func TestTotalByCategory(t *testing.T) {
	transactions := []Transaction{
		{id: "t1", amount: 1250, category: "food", description: ""},
		{id: "t2", amount: 3000, category: "gas", description: ""},
		{id: "t3", amount: 10000, category: "shopping", description: ""},
		{id: "t4", amount: 6687, category: "food", description: ""},
	}

	totals, err := TotalByCategory(transactions)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	want := map[string]int{
		"food":     7937,
		"gas":      3000,
		"shopping": 10000,
	}

	if !maps.Equal(totals, want) {
		t.Errorf("got %v, want %v", totals, want)
	}
}

// nil or empty input returns an empty map, no Error
func TestEmptyInputReturnsEmptyMap(t *testing.T) {
	emptyTransactions := []Transaction{}
	totals, err := TotalByCategory(emptyTransactions)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	want := map[string]int{}
	if !maps.Equal(totals, want) {
		t.Errorf("got %v, want %v", totals, want)
	}
	totals2, err2 := TotalByCategory(nil)
	if err2 != nil {
		t.Errorf("unexpected error: %v", err2)
	}
	if !maps.Equal(totals2, want) {
		t.Errorf("got %v, want %v", totals2, want)
	}
}

// refunds (negative amounts) lower the total
func TestRefundsLowersTheTotal(t *testing.T) {
	transactions := []Transaction{
		{id: "t1", amount: 1250, category: "food", description: ""},
		{id: "t2", amount: 3000, category: "gas", description: ""},
		{id: "t3", amount: 10000, category: "shopping", description: ""},
		{id: "t4", amount: 6687, category: "food", description: ""},
		{id: "t5", amount: -5000, category: "shopping", description: ""},
	}

	totals, err := TotalByCategory(transactions)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	want := map[string]int{
		"food":     7937,
		"gas":      3000,
		"shopping": 5000,
	}

	if !maps.Equal(totals, want) {
		t.Errorf("got %v, want %v", totals, want)
	}
}

// category that nets to zero stays in the map
func TestCategoryAtZeroStaysInMap(t *testing.T) {
	transactions := []Transaction{
		{id: "t1", amount: 1250, category: "food", description: ""},
		{id: "t2", amount: 3000, category: "gas", description: ""},
		{id: "t3", amount: 10000, category: "shopping", description: ""},
		{id: "t4", amount: 6687, category: "food", description: ""},
		{id: "t5", amount: -10000, category: "shopping", description: ""},
	}
	totals, err := TotalByCategory(transactions)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	want := map[string]int{
		"food":     7937,
		"gas":      3000,
		"shopping": 0,
	}

	if !maps.Equal(totals, want) {
		t.Errorf("got %v, want %v", totals, want)
	}
}

// empty category returns an error that includes the transaction ID
func TestEmptyCategoryReturnsError(t *testing.T) {
	transactions := []Transaction{
		{id: "t1", amount: 1250, category: "food", description: ""},
		{id: "t2", amount: 3000, category: "gas", description: ""},
		{id: "t3", amount: 10000, category: "shopping", description: ""},
		{id: "t4", amount: 6687, category: "food", description: ""},
		{id: "t5", amount: 10000, description: ""},
	}

	_, err := TotalByCategory(transactions)
	if err == nil {
		t.Fatal("Expected an error but got nil")
	}

	if !strings.Contains(err.Error(), "t5") {
		t.Errorf("expected error to container %s", "t5")
	}
}

// category that is only spaces counts as empty
func TestSpaceOnlyCategoryCountsAsEmpty(t *testing.T) {
	transactions := []Transaction{
		{id: "t1", amount: 1250, category: "food", description: ""},
		{id: "t2", amount: 3000, category: "gas", description: ""},
		{id: "t3", amount: 10000, category: "shopping", description: ""},
		{id: "t4", amount: 6687, category: "food", description: ""},
		{id: "t5", amount: 10000, category: "  ", description: ""},
	}

	_, err := TotalByCategory(transactions)
	if err == nil {
		t.Fatal("Expected an error but got nil")
	}
}

// error can be matched with errors.Is
func TestEmptyCategoryErrorMatchesErrorsIs(t *testing.T) {
	transactions := []Transaction{
		{id: "t1", amount: 1250, category: "food", description: ""},
		{id: "t2", amount: 3000, category: "gas", description: ""},
		{id: "t3", amount: 10000, category: "shopping", description: ""},
		{id: "t4", amount: 6687, category: "food", description: ""},
		{id: "t5", amount: 10000, description: ""},
	}
	_, err := TotalByCategory(transactions)
	if err == nil {
		t.Fatal("Expected an error but got nil")
	}
	if !errors.Is(err, ErrEmptyCategory) {
		t.Fatalf("got %v, want ErrEmptyCategory", err)
	}
}

// on error, the returned map is nil
func TestOnErrorReturnNilMap(t *testing.T) {
	transactions := []Transaction{
		{id: "t1", amount: 1250, category: "food", description: ""},
		{id: "t2", amount: 3000, description: ""},
	}

	totals, err := TotalByCategory(transactions)
	if err == nil {
		t.Fatal("Expected an error but got nil")
	}
	if totals != nil {
		t.Errorf("got %v, wanted nil map", totals)
	}
}
