package web

import (
	"slices"

	"github.com/w-brunette/ptag/src/internal/tags"
)

type inventory struct {
	Loans             []tags.Item
	Borrowed, Overdue int
}

func summarizeLoans(items []tags.Item) inventory {
	var result inventory
	for _, item := range items {
		if item.Model != "produto" && item.Model != "outro" {
			continue
		}
		result.Loans = append(result.Loans, item)
		if item.Borrower != "" {
			result.Borrowed++
		}
		if item.Overdue {
			result.Overdue++
		}
	}
	// Keep the most urgent returns first, then the other loans, then available tags.
	slices.SortStableFunc(result.Loans, func(a, b tags.Item) int { return loanPriority(a) - loanPriority(b) })
	return result
}

func loanPriority(item tags.Item) int {
	switch {
	case item.Overdue:
		return 0
	case item.Borrower != "":
		return 1
	case item.LoansEnabled && !item.LoanUnavailable:
		return 2
	default:
		return 3
	}
}
