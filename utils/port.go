package utils

import (
	"fmt"
	"strconv"
)

// GetPort parses a slice of arguments to determine the server port.
// It defaults to ":8080" if no arguments are provided
func GetPort(args []string) (string, error) {
	if len(args) > 1 {
		return "", fmt.Errorf("invalid length of arguments")
	}
	if len(args) == 0 {
		return ":8080", nil
	}

	return checkPort(args[0])
}

// checkPort validates that the port is a number within a restricted range
func checkPort(port string) (string, error) {
	portNum, err := strconv.Atoi(port)
	if err != nil {
		return "", fmt.Errorf("invalid port %q: must be a number", port)
	}

	// Ports 0-1023 are system reserved
	// Ports 1024 - 49151 are registered ports for use
	if portNum < 1024 || portNum > 65535 {
		return "", fmt.Errorf("port %d out of range: must be between 1024-65535", portNum)
	}

	port = fmt.Sprintf(":%s", port)

	return port, nil
}
