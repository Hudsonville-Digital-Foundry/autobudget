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

// CentsOf is Cents for a field that can be left blank.
func CentsOf(dollars *numeric.Decimal) *int64 {
	if dollars == nil {
		return nil
	}
	cents := Cents(*dollars)

	return &cents
}

// Rate turns a percent, as people type it (6.875), into thousandths of a percent.
func Rate(percent numeric.Decimal) int64 {
	rate, _ := strconv.ParseInt(percent.Mul(numeric.FromInt(1000)).Round(0).String(), 10, 64)

	return rate
}

// RateOf is Rate for a field that can be left blank.
func RateOf(percent *numeric.Decimal) *int64 {
	if percent == nil {
		return nil
	}
	rate := Rate(*percent)

	return &rate
}

// Percent turns thousandths of a percent back into a percent.
func Percent(rate int64) numeric.Decimal {
	return numeric.New(rate, 3)
}
