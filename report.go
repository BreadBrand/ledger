// Package ledger has a TotalByCategory function that takes a
// slice of Transactions and returns a map of totals
// where the key is the category name and the value
// is the total for that key
package ledger

import (
	"errors"
	"fmt"
	"strings"
)

type Transaction struct {
	id          string
	amount      int
	category    string
	description string
}

var ErrEmptyCategory = errors.New("empty category")

func TotalByCategory(transactions []Transaction) (map[string]int, error) {
	totals := map[string]int{}
	for _, transaction := range transactions {
		if strings.TrimSpace(transaction.category) == "" {
			return nil, fmt.Errorf("transaction %s: %w", transaction.id, ErrEmptyCategory)
		}
		totals[transaction.category] += transaction.amount
	}
	return totals, nil
}
