package models

type Price struct {
	Dollars uint32
	Cents   uint32
}

// Offer is a search result item returned by a site parser.
type Offer struct {
	PartNumber       string
	Description      *string
	Price            *Price
	QTY              *int32
	ConditionCode    *ConditionCode
	Warehouse        *string
	LeadTime         *string
	Interchangeable  []string
	OtherInformation []string
}
