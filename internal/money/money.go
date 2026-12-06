// Package money provides exact decimal amounts for Pix, in centavos.
package money

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var amountPattern = regexp.MustCompile(`^[0-9]{1,10}\.[0-9]{2}$`)

// Parse converts a Pix amount to centavos without floating point arithmetic.
func Parse(value string) (int64, error) {
	if !amountPattern.MatchString(value) {
		return 0, errors.New("invalid decimal amount")
	}
	amount, err := strconv.ParseInt(strings.ReplaceAll(value, ".", ""), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse amount: %w", err)
	}
	return amount, nil
}

// Format converts nonnegative centavos to a decimal amount.
func Format(value int64) string {
	return fmt.Sprintf("%d.%02d", value/100, value%100)
}
