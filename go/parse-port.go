package main
import "strings"
import "fmt"
import "errors"
import "strconv"

// ParsePort returns the port, or an error.
func ParsePort(s string) (int, error) {
	// Guard
	var clean = strings.TrimSpace(s)	

	// Convert
	var port, portError = strconv.Atoi(clean)

	if portError != nil  || port < 1 || port > 65535 {
		return 0, errors.New("invalid")
	}

	fmt.Printf("%q\n", clean)

	// Return
	return port, nil
}
