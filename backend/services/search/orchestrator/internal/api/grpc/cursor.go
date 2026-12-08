package grpc

import (
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/signedtoken"
)

const (
	// "{searchID} {cursor} {offset}"
	cursorFormat     = "%s %s %d"
	cursorTokenLabel = "search-cursor"
)

func (h *Handler) encodeCursor(searchID uuid.UUID, position domain.ResultPosition) (string, error) {
	payload := fmt.Sprintf(cursorFormat, searchID.String(), position.Cursor, position.Offset)

	return signedtoken.Encode(h.cfg.CursorSigningKey, cursorTokenLabel, []byte(payload))
}

func (h *Handler) decodeCursor(searchID uuid.UUID, token string) (domain.ResultPosition, error) {
	payload, err := signedtoken.Decode(h.cfg.CursorSigningKey, cursorTokenLabel, token)
	if err != nil {
		return domain.ResultPosition{}, status.Errorf(codes.InvalidArgument, "invalid search cursor: %v", err)
	}

	var (
		tokenSearchID string
		position      domain.ResultPosition
	)
	if _, err := fmt.Sscanf(string(payload), cursorFormat, &tokenSearchID, &position.Cursor, &position.Offset); err != nil {
		return domain.ResultPosition{}, status.Errorf(codes.InvalidArgument, "invalid search cursor: parse payload: %v", err)
	}

	if tokenSearchID != searchID.String() {
		return domain.ResultPosition{}, status.Error(codes.InvalidArgument, "invalid search cursor: search_id does not match request")
	}

	return position, nil
}
