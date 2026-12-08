package grpc

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
)

func TestHandler_ErrToGRPC(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		err         error
		wantCode    codes.Code
		wantMessage string
	}{
		{
			name: "preserves_success",
		},
		{
			name:        "maps_cancellation",
			err:         fmt.Errorf("watch: %w", context.Canceled),
			wantCode:    codes.Canceled,
			wantMessage: context.Canceled.Error(),
		},
		{
			name:        "maps_deadline",
			err:         fmt.Errorf("watch: %w", context.DeadlineExceeded),
			wantCode:    codes.DeadlineExceeded,
			wantMessage: context.DeadlineExceeded.Error(),
		},
		{
			name:        "maps_invalid_argument",
			err:         fmt.Errorf("create: %w", apperror.ErrInvalidArgument),
			wantCode:    codes.InvalidArgument,
			wantMessage: apperror.ErrInvalidArgument.Error(),
		},
		{
			name:        "maps_missing_search",
			err:         fmt.Errorf("get: %w", apperror.ErrSearchNotFound),
			wantCode:    codes.NotFound,
			wantMessage: apperror.ErrSearchNotFound.Error(),
		},
		{
			name:        "maps_owner_mismatch",
			err:         fmt.Errorf("get: %w", apperror.ErrSearchOwnerMismatch),
			wantCode:    codes.PermissionDenied,
			wantMessage: apperror.ErrSearchOwnerMismatch.Error(),
		},
		{
			name:        "maps_incorrect_task",
			err:         fmt.Errorf("save: %w", apperror.ErrIncorrectTask),
			wantCode:    codes.Internal,
			wantMessage: "save: incorrect task",
		},
		{
			name:        "maps_unknown_error",
			err:         errors.New("unexpected failure"),
			wantCode:    codes.Internal,
			wantMessage: "unexpected failure",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				h        = newTestHandler(t, nil, nil, nil)
				searchID = uuid.MustParse(testSearchID)
			)

			err := h.errToGRPC(tc.err, "watch_search", uuid.MustParse(testUserID), &searchID)

			if tc.err == nil {
				assert.NoError(t, err)

				return
			}

			require.Error(t, err)
			assert.Equal(t, tc.wantCode, status.Code(err))
			assert.Equal(t, tc.wantMessage, status.Convert(err).Message())
		})
	}

	t.Run("preserves_grpc_status", func(t *testing.T) {
		t.Parallel()

		var (
			h       = newTestHandler(t, nil, nil, nil)
			grpcErr = status.Error(codes.Unavailable, "storage unavailable")
		)

		err := h.errToGRPC(grpcErr, "create_search", uuid.MustParse(testUserID), nil)

		assert.ErrorIs(t, err, grpcErr)
	})
}
