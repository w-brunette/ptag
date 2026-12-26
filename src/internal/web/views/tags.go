package views

import tags "github.com/w-brunette/ptag/src/tags/api"

type Home struct {
	Model          string
	Step           int
	NFCUnavailable bool
}

type Profile struct{ tags.Profile }

type ContactResult struct{ Message string }

type Editor struct {
	Model string
	Tag   tags.Details
}

type Activity struct {
	Stats             tags.Activity
	Single, ShowLoans bool
}

type Detail struct {
	Tag      tags.Details
	URL      string
	Activity Activity
}

func NewDetail(tag tags.Details, url string, activity tags.Activity) Detail {
	return Detail{Tag: tag, URL: url, Activity: Activity{Stats: activity, Single: true, ShowLoans: SupportsLoans(tag.Model)}}
}

func SupportsLoans(model string) bool { return model == "produto" || model == "outro" }

type Snapshot struct{ Tag tags.Details }

type Loans struct {
	Ledger         tags.Ledger
	Movement       tags.Movement
	Message, Today string
}

type TagList struct {
	Session
	Items                          []tags.Item
	Plan                           tags.Plan
	RequestID, TagStatus, TagModel string
	Inventory                      Inventory
	IsInventory                    bool
}
