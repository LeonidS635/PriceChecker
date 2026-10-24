package models

// Offer is a search result item returned by a site parser.
type Offer struct {
	PartNumber       string
	Description      string
	Price            float32
	QTY              int
	Condition        Condition
	Warehouse        string
	LeadTime         string
	Interchangeable  []string
	OtherInformation []string
}
