package utils

import (
	"fmt"
	"strconv"
)

// GetPort takes os.Args[1:] and returns the port number as a string. 
// It returns an error if the length of arguments is invalid.
func GetPort(args []string) (string, error) {
	var port string
	switch {
	case len(args) > 1:
		return "", fmt.Errorf("\nERROR: invalid length of arguments")

	case len(args) == 1:
		var err error
		port, err = checkPort(args[0])
		if err != nil {
			return "", err
		}
	default:
		port = ":8080"
	}
	return port, nil
}

// checkPort takes the port number and returns the validated port number as a string.
// It returns an error if the port number is non-numeric or not within the range 1024-65535.
func checkPort(port string) (string, error) {
	portNum, err := strconv.Atoi(port)
	if err != nil {
		return "", fmt.Errorf("\nERROR: port number cannot be non-numeric")
	}

	if portNum < 1024 || portNum > 65535 {
		return "", fmt.Errorf("\nERROR: chosen port number has to between 1024 and 65535")
	}

	port = fmt.Sprintf(":%s", port)

	return port, nil
}
