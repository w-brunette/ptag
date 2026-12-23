package web

import (
	"slices"

	tags "github.com/w-brunette/ptag/src/tags/api"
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

type tagMetric struct {
	Status, Label string
	Count         int
}

func (a accountView) TagMetrics() []tagMetric {
	var published, draft, paused, borrowed, late int
	var loanItems bool
	for _, item := range a.Items {
		switch {
		case item.Paused:
			paused++
		case item.Revision > 0:
			published++
		default:
			draft++
		}
		if item.Model == "produto" || item.Model == "outro" {
			loanItems = true
			if item.Borrower != "" {
				borrowed++
				if item.Overdue {
					late++
				}
			}
		}
	}
	metrics := []tagMetric{
		{"", "Total de tags", len(a.Items)},
		{"published", "Publicadas", published},
		{"draft", "Aguardando cadastro", draft},
		{"paused", "Em pausa", paused},
	}
	if a.Plan.Active && loanItems {
		metrics = append(metrics, tagMetric{"borrowed", "Em uso", borrowed}, tagMetric{"late", "Em atraso", late})
	}
	return metrics
}
