package grpc

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/signedtoken"
)

func TestHandler_EncodeCursor(t *testing.T) {
	t.Parallel()

	var (
		h        = newTestHandler(t, nil, nil, nil)
		position = domain.ResultPosition{Cursor: "1700000000000-1", Offset: 2}
	)

	token, err := h.encodeCursor(uuid.MustParse(testSearchID), position)

	require.NoError(t, err)

	payload, err := signedtoken.Decode(h.cfg.CursorSigningKey, "search-cursor", token)

	require.NoError(t, err)
	assert.Equal(t, testSearchID+" 1700000000000-1 2", string(payload))
}

func TestHandler_DecodeCursor(t *testing.T) {
	t.Parallel()

	t.Run("reads_signed_payload", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name     string
			payload  string
			want     domain.ResultPosition
			wantCode codes.Code
		}{
			{
				name:    "returns_result_position",
				payload: testSearchID + " 1700000000000-1 2",
				want:    domain.ResultPosition{Cursor: "1700000000000-1", Offset: 2},
			},
			{
				name:     "rejects_another_search",
				payload:  "20000000-0000-0000-0000-000000000002 1700000000000-1 2",
				wantCode: codes.InvalidArgument,
			},
			{
				name:     "rejects_incomplete_payload",
				payload:  testSearchID + " 1700000000000-1",
				wantCode: codes.InvalidArgument,
			},
			{
				name:     "rejects_invalid_offset",
				payload:  testSearchID + " 1700000000000-1 invalid",
				wantCode: codes.InvalidArgument,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				h := newTestHandler(t, nil, nil, nil)
				token, err := signedtoken.Encode(h.cfg.CursorSigningKey, "search-cursor", []byte(tc.payload))
				require.NoError(t, err)

				got, err := h.decodeCursor(uuid.MustParse(testSearchID), token)

				assert.Equal(t, tc.wantCode, status.Code(err))
				assert.Equal(t, tc.want, got)
			})
		}
	})

	t.Run("maps_token_verification_error", func(t *testing.T) {
		t.Parallel()

		h := newTestHandler(t, nil, nil, nil)
		token, err := signedtoken.Encode([]byte("another-key"), "search-cursor", []byte(testSearchID+" 1700000000000-1 2"))
		require.NoError(t, err)

		got, err := h.decodeCursor(uuid.MustParse(testSearchID), token)

		assert.Equal(t, codes.InvalidArgument, status.Code(err))
		assert.Equal(t, domain.ResultPosition{}, got)
	})
}
