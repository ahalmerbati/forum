package utils

import (
	"fmt"
	"strconv"
)

// GetPort parses a slice of command-line arguments to determine and validate the server port
func GetPort(args []string) (string, error) {
	if len(args) > 1 {
		return "", fmt.Errorf("invalid length of arguments")
	}
	if len(args) == 0 {
		return ":8080", nil
	}

	return checkPort(args[0])
}

// checkPort validates that the provided port string is a numeric value within the allowed range
func checkPort(port string) (string, error) {
	portNum, err := strconv.Atoi(port)
	if err != nil {
		return "", fmt.Errorf("invalid port %q: must be a number", port)
	}

	if portNum < 1024 || portNum > 65535 {
		return "", fmt.Errorf("port %d out of range: must be between 1024-65535", portNum)
	}

	port = fmt.Sprintf(":%s", port)

	return port, nil
}
