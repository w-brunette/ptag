package views

import (
	"slices"

	tags "github.com/w-brunette/ptag/src/tags/api"
)

type Inventory struct {
	Loans             []tags.Item
	Borrowed, Overdue int
}

func SummarizeLoans(items []tags.Item) Inventory {
	var result Inventory
	for _, item := range items {
		if !SupportsLoans(item.Model) {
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

func (a Dashboard) PendingLoans() []tags.Item {
	loans := SummarizeLoans(a.Items).Loans
	return slices.DeleteFunc(loans, func(item tags.Item) bool { return item.Borrower == "" })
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

type TagMetric struct {
	Status, Label string
	Count         int
}

func (a Dashboard) TagMetrics() []TagMetric { return tagMetrics(a.Items, a.Plan.Active) }
func (a TagList) TagMetrics() []TagMetric   { return tagMetrics(a.Items, a.Plan.Active) }

func tagMetrics(items []tags.Item, active bool) []TagMetric {
	var published, draft, paused, borrowed, late int
	var loanItems bool
	for _, item := range items {
		switch {
		case item.Paused:
			paused++
		case item.Revision > 0:
			published++
		default:
			draft++
		}
		if SupportsLoans(item.Model) {
			loanItems = true
			if item.Borrower != "" {
				borrowed++
				if item.Overdue {
					late++
				}
			}
		}
	}
	metrics := []TagMetric{
		{"", "Total de tags", len(items)},
		{"published", "Publicadas", published},
		{"draft", "Aguardando cadastro", draft},
		{"paused", "Em pausa", paused},
	}
	if active && loanItems {
		metrics = append(metrics, TagMetric{"borrowed", "Em uso", borrowed}, TagMetric{"late", "Em atraso", late})
	}
	return metrics
}

func (a Dashboard) ModelCounts() map[string]int {
	counts := make(map[string]int)
	for _, item := range a.Items {
		counts[item.Model]++
	}
	return counts
}

func (a Dashboard) LostTags() []tags.Item {
	var lost []tags.Item
	for _, item := range a.Items {
		if item.LostMode {
			lost = append(lost, item)
		}
	}
	return lost
}

type Inbox struct {
	Messages             []tags.Message
	Page, Previous, Next int
}
