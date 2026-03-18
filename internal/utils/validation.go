package utils

import (
	"fmt"
	"net/mail"
	"strings"
)

// ValidateUsername checks if the username meets length requirements and consists of printable ASCII characters
func ValidateUsername(username string) error {
	if len(strings.TrimSpace(username)) == 0 {
		return fmt.Errorf("Username cannot be blank or whitespace only")
	}

	if len(username) < 4 || len(username) > 20 {
		return fmt.Errorf("Username must be between 4 and 20 characters")
	}

	for i := 0; i < len(username); i++ {
		char := username[i]
		if char < 32 || char > 126 {
			return fmt.Errorf("Username can only contain printable characters")
		}
	}
	return nil
}

// ValidateEmail verifies that the provided string is a valid email address without additional display names
func ValidateEmail(email string) error {
	address, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("Invalid email format")
	}

	if address.Address != email {
		return fmt.Errorf("Email must not contain a display name or extra characters")
	}
	return nil
}

// ValidatePassword enforces security rules including length, character variety, and special character requirements
func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 20 {
		return fmt.Errorf("Password length must be between 8 and 20 characters")
	}

	var (
		hasSpecial   = false
		hasLowercase = false
		hasUppercase = false
	)

	for i := 0; i < len(password); i++ {
		char := password[i]
		if char < 32 || char > 126 {
			return fmt.Errorf("Password can only contain printable characters")
		}

		if char >= 'a' && char <= 'z' {
			hasLowercase = true
		} else if char >= 'A' && char <= 'Z' {
			hasUppercase = true
		} else if char >= '0' && char <= '9' {
			continue
		} else {
			hasSpecial = true
		}
	}

	var missing []string

	if !hasUppercase {
		missing = append(missing, "one uppercase letter")
	}
	if !hasLowercase {
		missing = append(missing, "one lowercase letter")
	}
	if !hasSpecial {
		missing = append(missing, "one special character")
	}

	if len(missing) > 0 {
		return fmt.Errorf("password must contain: %s", strings.Join(missing, ", "))
	}

	return nil
}

// ValidatePost ensures that post titles and content are non-empty and stay within specified length limits
func ValidatePost(title, content string) error {
	t := strings.TrimSpace(title)
	c := strings.TrimSpace(content)
	if len(t) == 0 || len(c) == 0 {
		return fmt.Errorf("the post must have both a title and content to display")
	}

	if len(t) > 50 {
		return fmt.Errorf("title length is %d: title cannot exceed 50 characters", len(t))
	}

	if len(c) > 400 {
		return fmt.Errorf("content length is %d: content cannot exceed 400 characters", len(c))
	}
	return nil
}
