package bearer

import "strings"

// Extract returns the token from an Authorization header (Bearer scheme).
func Extract(header string) (string, error) {
	if header == "" {
		return "", ErrMissing
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", ErrInvalidScheme
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	if token == "" {
		return "", ErrEmptyToken
	}
	return token, nil
}
