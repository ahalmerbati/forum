package utils

import (
	"fmt"

	"github.com/gofrs/uuid"
)

// GenerateUUID generates a new random UUID for use as a session cookie value.
// It returns the UUID as a string or an error if generation fails.
func GenerateUUID() (string, error) {
	token, err := uuid.NewV4()
	if err != nil {
		return "", fmt.Errorf("unable to generate a UUID for the session")
	}
	return token.String(), nil
}
