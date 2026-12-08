package domain

type Price struct {
	Dollars uint32
	Cents   uint32
}

type Offer struct {
	PartNumber       string
	Description      *string
	Price            *Price
	QTY              *int32
	ConditionCode    *int32
	Warehouse        *string
	LeadTime         *string
	Interchangeable  []string
	OtherInformation []string
}
