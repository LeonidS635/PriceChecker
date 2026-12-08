package signedtoken

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

// Encode returns a signed Base64URL token bound to label.
func Encode(key []byte, label string, payload []byte) (string, error) {
	mac, err := signature(key, label, payload)
	if err != nil {
		return "", err
	}

	data := make([]byte, 0, len(payload)+sha256.Size)
	data = append(data, payload...)
	data = append(data, mac...)

	return base64.RawURLEncoding.EncodeToString(data), nil
}

// Decode verifies the token and returns its payload.
func Decode(key []byte, label, token string) ([]byte, error) {
	if strings.ContainsAny(token, "\r\n") {
		return nil, fmt.Errorf("%w: contains CR or LF characters", errInvalidToken)
	}

	data, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil {
		return nil, fmt.Errorf("%w: decode base64url: %w", errInvalidToken, err)
	}
	if len(data) < sha256.Size {
		return nil, fmt.Errorf("%w: decoded token has %d bytes, need at least %d for signature", errInvalidToken, len(data), sha256.Size)
	}

	payload, mac := data[:len(data)-sha256.Size], data[len(data)-sha256.Size:]

	expected, err := signature(key, label, payload)
	if err != nil {
		return nil, err
	}
	if !hmac.Equal(mac, expected) {
		return nil, fmt.Errorf("%w: signature mismatch", errInvalidToken)
	}

	return payload, nil
}

func signature(key []byte, label string, payload []byte) ([]byte, error) {
	if len(key) == 0 {
		return nil, errInvalidKey
	}

	if label == "" || strings.ContainsRune(label, '\x00') {
		return nil, errInvalidLabel
	}

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(label))
	mac.Write([]byte{0})
	mac.Write(payload)

	return mac.Sum(nil), nil
}
