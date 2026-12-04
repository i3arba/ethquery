package rpc

import (
	"fmt"
	"math/big"
	"strings"
)

// ParseQuantity turns a hex value into a decimal string
// E.g.: Takes a 0x1952a75 block number
// Converts into 26552949
func ParseQuantity(s string) (string, error) {
	// We don't need to check if it is an empty string before
	// because the prefix validation covers it.

	// Check if the input is a valid hex value
	body, err := inputValidation(s)
	if err != nil {
		// if not, return an error.
		return "", fmt.Errorf("not a hex value: %w", err)
	}

	num, ok := new(big.Int).SetString(body, 16)
	if !ok {
		return "", fmt.Errorf("invalid qunatity: %q", s)
	}

	return num.String(), nil
}

func inputValidation(s string) (string, error) {
	// Checks if the input is a hex value
	if !strings.HasPrefix(s, "0x") {
		// If it doesn't, return an error.
		return "", fmt.Errorf("input has no prefix: %q", s)
	}

	// if yes, slice the `0x` out to check the other characters
	body := s[2:]
	// Checks if the body is empty
	if len(body) == 0 {
		// If yes, return an error.
		return "", fmt.Errorf("input has an empty body: %q", s)
	}

	for i := 0; i < len(body); i++ {
		c := body[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return "", fmt.Errorf("input body has an invalid value: %q", body)
		}
	}

	return body, nil
}
