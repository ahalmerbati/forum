package utils

import (
	"fmt"
	"net/mail"
	"strings"
)

// ValidateUsername ensures the username is between 4-20 characters
// and contains only printable ASCII characters
func ValidateUsername(username string) error {
	if len(username) < 4 || len(username) > 20 {
		return fmt.Errorf("length of username must be between 4 and 20 characters")
	}

	for i := 0; i < len(username); i++ {
		char := username[i]
		if char < 32 || char > 126 {
			return fmt.Errorf("username can only contain printable ASCII characters")
		}
	}
	return nil
}

// ValidateEmail ensures the email is a valid RFC 5322 address
// with no display name (e.g. "Johnny Lawerence <john@example.com> is rejected")
func ValidateEmail(email string) error {
	address, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("invalid email format")
	}

	if address.Address != email {
		return fmt.Errorf("email must not contain a display name or extra characters")
	}
	return nil
}

// ValidatePassword ensures the password is between 8-20 printable ASCII characters
// and contains at least one special character
func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 20 {
		return fmt.Errorf("password length must be between 8 and 20 characters")
	}

	var (
		hasSpecial   = false
		hasLowercase = false
		hasUppercase = false
	)

	for i := 0; i < len(password); i++ {
		char := password[i]
		if char < 32 || char > 126 {
			return fmt.Errorf("password can only contain printable ASCII characters")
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

// ValidatePost ensures that the post is not empty and must contain both a title and content
func ValidatePost(title, content string) error {
	t := strings.TrimSpace(title)
	c := strings.TrimSpace(content)
	if len(t) == 0 || len(c) == 0 {
		return fmt.Errorf("the post must have both a title and content to display")
	}

	if len(t) > 40 {
		return fmt.Errorf("title length is %d: title cannot exceed 40 characters", len(t))
	}

	if len(c) > 500 {
		return fmt.Errorf("content length is %d: content cannot exceed 500 characters", len(c))
	}
	return nil
}
