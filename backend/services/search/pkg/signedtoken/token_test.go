package signedtoken

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testSigningKey   = "test-secret"
	testTextToken    = "cGFnZT0yXeOfZ_Y9Bhr2XTTih7rTmSaNAKY6ozbHqvVPtkAGCxw"
	testEmptyToken   = "_s6-pbgJXz2hL9QFaAwfSk04rwifBL411q1ylZ4NZGc"
	testBinaryToken  = "AP-A-__4Iq58DLvuGTDehiHQkaRiPYgE82mJylU7-xFu3AJ_9Q"
	testUnicodeToken = "0YHRgtGA0LDQvdC40YbQsD0yGYu9JiPmCiJIX4BNS9Q-5RKyqaVtDOFiXR8vbPQDtcA"
)

func TestEncode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		key     []byte
		label   string
		payload []byte
		want    string
		wantErr error
	}{
		{
			name:    "encodes_text_payload",
			key:     []byte(testSigningKey),
			label:   "page-cursor",
			payload: []byte("page=2"),
			want:    testTextToken,
		},
		{
			name:    "encodes_nil_payload",
			key:     []byte(testSigningKey),
			label:   "page-cursor",
			payload: nil,
			want:    testEmptyToken,
		},
		{
			name:    "encodes_empty_payload",
			key:     []byte(testSigningKey),
			label:   "page-cursor",
			payload: []byte{},
			want:    testEmptyToken,
		},
		{
			name:    "encodes_binary_payload",
			key:     []byte(testSigningKey),
			label:   "page-cursor",
			payload: []byte{0, 255, 128, 251, 255},
			want:    testBinaryToken,
		},
		{
			name:    "encodes_unicode_label_and_payload",
			key:     []byte(testSigningKey),
			label:   "страница",
			payload: []byte("страница=2"),
			want:    testUnicodeToken,
		},
		{
			name:    "rejects_nil_key",
			key:     nil,
			label:   "page-cursor",
			payload: []byte("page=2"),
			wantErr: errInvalidKey,
		},
		{
			name:    "rejects_empty_key",
			key:     []byte{},
			label:   "page-cursor",
			payload: []byte("page=2"),
			wantErr: errInvalidKey,
		},
		{
			name:    "rejects_empty_label",
			key:     []byte(testSigningKey),
			label:   "",
			payload: []byte("page=2"),
			wantErr: errInvalidLabel,
		},
		{
			name:    "rejects_label_with_nul",
			key:     []byte(testSigningKey),
			label:   "page\x00cursor",
			payload: []byte("page=2"),
			wantErr: errInvalidLabel,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				key     = slices.Clone(tc.key)
				payload = slices.Clone(tc.payload)
			)

			got, err := Encode(key, tc.label, payload)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Empty(t, got)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDecode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		key     []byte
		label   string
		token   string
		want    []byte
		wantErr error
	}{
		{
			name:  "returns_text_payload",
			key:   []byte(testSigningKey),
			label: "page-cursor",
			token: testTextToken,
			want:  []byte("page=2"),
		},
		{
			name:  "returns_empty_payload",
			key:   []byte(testSigningKey),
			label: "page-cursor",
			token: testEmptyToken,
			want:  []byte{},
		},
		{
			name:  "returns_binary_payload",
			key:   []byte(testSigningKey),
			label: "page-cursor",
			token: testBinaryToken,
			want:  []byte{0, 255, 128, 251, 255},
		},
		{
			name:  "accepts_unicode_label_and_payload",
			key:   []byte(testSigningKey),
			label: "страница",
			token: testUnicodeToken,
			want:  []byte("страница=2"),
		},
		{
			name:    "rejects_nil_key",
			key:     nil,
			label:   "page-cursor",
			token:   testTextToken,
			wantErr: errInvalidKey,
		},
		{
			name:    "rejects_empty_key",
			key:     []byte{},
			label:   "page-cursor",
			token:   testTextToken,
			wantErr: errInvalidKey,
		},
		{
			name:    "rejects_empty_label",
			key:     []byte(testSigningKey),
			label:   "",
			token:   testTextToken,
			wantErr: errInvalidLabel,
		},
		{
			name:    "rejects_label_with_nul",
			key:     []byte(testSigningKey),
			label:   "page\x00cursor",
			token:   testTextToken,
			wantErr: errInvalidLabel,
		},
		{
			name:    "rejects_different_key",
			key:     []byte("another-secret"),
			label:   "page-cursor",
			token:   testTextToken,
			wantErr: errInvalidToken,
		},
		{
			name:    "rejects_different_label",
			key:     []byte(testSigningKey),
			label:   "download-link",
			token:   testTextToken,
			wantErr: errInvalidToken,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			key := slices.Clone(tc.key)

			got, err := Decode(key, tc.label, tc.token)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Nil(t, got)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDecode_InvalidTokens(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		token string
	}{
		{
			name:  "rejects_empty_token",
			token: "",
		},
		{
			name:  "rejects_invalid_base64_character",
			token: "!" + testTextToken,
		},
		{
			name:  "rejects_invalid_base64_length",
			token: "A",
		},
		{
			name:  "rejects_token_shorter_than_signature",
			token: base64.RawURLEncoding.EncodeToString(make([]byte, 31)),
		},
		{
			name:  "rejects_zero_signature",
			token: base64.RawURLEncoding.EncodeToString(make([]byte, 32)),
		},
		{
			name:  "rejects_padding",
			token: testTextToken + "=",
		},
		{
			name:  "rejects_standard_base64_plus",
			token: strings.ReplaceAll(testBinaryToken, "-", "+"),
		},
		{
			name:  "rejects_standard_base64_slash",
			token: strings.ReplaceAll(testBinaryToken, "_", "/"),
		},
		{
			name:  "rejects_carriage_return",
			token: testTextToken[:8] + "\r" + testTextToken[8:],
		},
		{
			name:  "rejects_line_feed",
			token: testTextToken[:8] + "\n" + testTextToken[8:],
		},
		{
			name:  "rejects_nonzero_trailing_bits",
			token: testTextToken[:len(testTextToken)-1] + "x",
		},
		{
			name:  "rejects_changed_payload",
			token: "cGFnZT0z" + testTextToken[8:], // "page=3" with the original signature.
		},
		{
			name:  "rejects_changed_signature",
			token: testTextToken[:len(testTextToken)-1] + "A",
		},
		{
			name:  "rejects_truncated_signature",
			token: testTextToken[:len(testTextToken)-3],
		},
		{
			name:  "rejects_appended_data",
			token: testTextToken + "A",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			key := []byte(testSigningKey)

			got, err := Decode(key, "page-cursor", tc.token)

			assert.ErrorIs(t, err, errInvalidToken)
			assert.Nil(t, got)
		})
	}
}
