package usecase

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

type CreateSearchInput struct {
	UserID      uuid.UUID
	PartNumbers []string
	SiteIDs     []sites.ID
}

func (u *UseCase) CreateSearch(ctx context.Context, in CreateSearchInput) (domain.Search, error) {
	in = u.normalizeCreateSearchInput(in)

	if err := u.validateCreateSearchInput(in); err != nil {
		return domain.Search{}, fmt.Errorf("create search: %w: %w", apperror.ErrInvalidArgument, err)
	}

	search := domain.Search{
		ID:       uuid.New(),
		UserID:   in.UserID,
		Deadline: time.Now().Add(u.cfg.SearchLifetime).Truncate(time.Millisecond),
		Tasks:    make([]domain.Task, 0, len(in.PartNumbers)*len(in.SiteIDs)),
	}
	for _, part := range in.PartNumbers {
		for _, site := range in.SiteIDs {
			search.Tasks = append(search.Tasks, domain.Task{
				ID:         uuid.New(),
				PartNumber: part,
				SiteID:     site,
			})
		}
	}

	if err := u.store.CreateSearch(ctx, search); err != nil {
		return domain.Search{}, err
	}

	return search, nil
}

func (u *UseCase) GetSearch(ctx context.Context, searchID uuid.UUID, userID *uuid.UUID) (domain.Search, error) {
	search, err := u.store.GetSearch(ctx, searchID)
	if err != nil {
		return domain.Search{}, err
	}

	if userID != nil && search.UserID != *userID {
		return domain.Search{}, fmt.Errorf("get search: %w", apperror.ErrSearchOwnerMismatch)
	}

	return search, nil
}

func (u *UseCase) normalizeCreateSearchInput(in CreateSearchInput) CreateSearchInput {
	var (
		partNumbers = make([]string, 0, len(in.PartNumbers))
		siteIDs     = make([]sites.ID, 0, len(in.SiteIDs))

		seenParts = make(map[string]struct{})
		seenSites = make(map[sites.ID]struct{})
	)

	for _, raw := range in.PartNumbers {
		part := strings.TrimSpace(raw)
		if part == "" {
			continue
		}

		key := strings.ToUpper(part)
		if _, exists := seenParts[key]; exists {
			continue
		}
		seenParts[key] = struct{}{}

		partNumbers = append(partNumbers, part)
	}

	for _, site := range in.SiteIDs {
		if _, exists := seenSites[site]; exists {
			continue
		}
		seenSites[site] = struct{}{}

		siteIDs = append(siteIDs, site)
	}

	return CreateSearchInput{
		UserID:      in.UserID,
		PartNumbers: partNumbers,
		SiteIDs:     siteIDs,
	}
}

func (u *UseCase) validateCreateSearchInput(in CreateSearchInput) error {
	if in.UserID == uuid.Nil {
		return fmt.Errorf("user ID is required")
	}

	if len(in.PartNumbers) == 0 {
		return fmt.Errorf("part numbers are required")
	}

	if len(in.PartNumbers) > u.cfg.MaxParts {
		return fmt.Errorf("too many part numbers: %d > %d", len(in.PartNumbers), u.cfg.MaxParts)
	}

	for i, part := range in.PartNumbers {
		if len(part) > u.cfg.MaxPartNumberLen {
			return fmt.Errorf("part number %d is too long", i+1)
		}
	}

	if len(in.SiteIDs) == 0 {
		return fmt.Errorf("site IDs are required")
	}

	for _, siteID := range in.SiteIDs {
		if !slices.Contains(u.cfg.EnabledSites, siteID) {
			return fmt.Errorf("invalid site ID: %d", siteID)
		}
	}

	return nil
}
