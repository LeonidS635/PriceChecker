package domain

import "github.com/google/uuid"

type ResultError struct {
	Code    string
	Message string
}

type Result struct {
	SearchID uuid.UUID
	TaskID   uuid.UUID
	Offers   []Offer
	Error    *ResultError
}

type ResultPosition struct {
	Cursor string
	Offset uint64
}

type ResultRecord struct {
	Position ResultPosition
	Result   Result
}
