package workflow

import (
	"context"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
)

type GetSearchUseCase interface {
	// GetSearch loads a search; nil userID skips the ownership check.
	GetSearch(ctx context.Context, searchID uuid.UUID, userID *uuid.UUID) (domain.Search, error)
}

type GetSearch struct {
	usecase GetSearchUseCase
}

func NewGetSearch(uc GetSearchUseCase) *GetSearch {
	return &GetSearch{usecase: uc}
}

type GetSearchInput struct {
	SearchID uuid.UUID
	UserID   uuid.UUID
}

func (s *GetSearch) GetSearch(ctx context.Context, in GetSearchInput) (domain.Search, error) {
	return s.usecase.GetSearch(ctx, in.SearchID, &in.UserID)
}
