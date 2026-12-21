package ledger

import (
	"errors"
	"maps"
	"strings"
	"testing"
)

func TestTotalByCategory(t *testing.T) {
	tests := []struct {
		name  string
		input []Transaction
		want  map[string]int
	}{
		{
			name: "sums by category",
			input: []Transaction{
				{id: "t1", amount: 1250, category: "food", description: ""},
				{id: "t2", amount: 3000, category: "gas", description: ""},
				{id: "t3", amount: 10000, category: "shopping", description: ""},
				{id: "t4", amount: 6687, category: "food", description: ""},
			},
			want: map[string]int{
				"food":     7937,
				"gas":      3000,
				"shopping": 10000,
			},
		},
		{
			name:  "empty input returns an empty map, no error",
			input: []Transaction{},
			want:  map[string]int{},
		},
		{
			name:  "nil input returns an empty map, no error",
			input: nil,
			want:  map[string]int{},
		},
		{
			name: "refunds lower the total",
			input: []Transaction{
				{id: "t1", amount: 1250, category: "food", description: ""},
				{id: "t2", amount: 3000, category: "gas", description: ""},
				{id: "t3", amount: 10000, category: "shopping", description: ""},
				{id: "t4", amount: 6687, category: "food", description: ""},
				{id: "t5", amount: -5000, category: "shopping", description: ""},
			},
			want: map[string]int{
				"food":     7937,
				"gas":      3000,
				"shopping": 5000,
			},
		},
		{
			name: "category that nets to zero stays in the map",
			input: []Transaction{
				{id: "t1", amount: 1250, category: "food", description: ""},
				{id: "t2", amount: 3000, category: "gas", description: ""},
				{id: "t3", amount: 10000, category: "shopping", description: ""},
				{id: "t4", amount: 6687, category: "food", description: ""},
				{id: "t5", amount: -10000, category: "shopping", description: ""},
			},
			want: map[string]int{
				"food":     7937,
				"gas":      3000,
				"shopping": 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			totals, err := TotalByCategory(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !maps.Equal(totals, tt.want) {
				t.Errorf("expected %v, but got %v", tt.want, totals)
			}
		})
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
		t.Errorf("expected error to contain %s", "t5")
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
