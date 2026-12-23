package domain

import "time"

type Tag struct {
	ProtectionActive bool
	LoansEnabled     bool
	ID               string
	Paused           bool
	AccessUntil      time.Time
	Revision         int
}

func (t Tag) UnavailableAt(now time.Time) string {
	switch {
	case t.Paused:
		return "paused"
	case t.Revision == 0:
		return "unpublished"
	case !now.Before(t.AccessUntil):
		return "expired"
	default:
		return ""
	}
}

type Field struct {
	Label  string
	Kind   string
	Value  string
	Public bool
}

type Revision struct {
	Photo       []byte
	Description string
	Fields      []Field
}

func (r Revision) PublicFields() []Field {
	var fields []Field
	for _, f := range r.Fields {
		if f.Public {
			fields = append(fields, f)
		}
	}
	return fields
}

func ValidModel(model string) bool { return model == "pet" || model == "produto" || model == "outro" }
