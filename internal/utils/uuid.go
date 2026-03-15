package utils

import (
	"fmt"

	"github.com/gofrs/uuid"
)

// GenerateUUID creates a unique version 4 UUID string to be used for secure session identification
func GenerateUUID() (string, error) {
	token, err := uuid.NewV4()
	if err != nil {
		return "", fmt.Errorf("unable to generate a UUID for the session")
	}
	return token.String(), nil
}
