package actions

import (
	"strconv"

	"go.laravel.com/numeric"
)

// Cents turns dollars, as people type them, into cents.
func Cents(dollars numeric.Decimal) int64 {
	cents, _ := strconv.ParseInt(dollars.Mul(numeric.FromInt(100)).Round(0).String(), 10, 64)

	return cents
}

// Dollars turns cents back into dollars.
func Dollars(cents int64) numeric.Decimal {
	return numeric.New(cents, 2)
}
