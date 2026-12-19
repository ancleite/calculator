// Package calculator implements basic arithmetic on float64 values.
package calculator

import (
	"errors"
	"math"
	"strconv"
)

var (
	// ErrDivisionByZero is returned when the divisor is zero or negative zero.
	ErrDivisionByZero = errors.New("division by zero")
	// ErrOverflow is returned when the result is not a finite float64.
	ErrOverflow = errors.New("result exceeds the float64 range")
)

// Add returns a + b.
func Add(a, b float64) (float64, error) {
	return finalizeResult(a + b)
}

// Subtract returns a - b.
func Subtract(a, b float64) (float64, error) {
	return finalizeResult(a - b)
}

// Multiply returns a * b.
func Multiply(a, b float64) (float64, error) {
	return finalizeResult(a * b)
}

// Divide returns a / b.
func Divide(a, b float64) (float64, error) {
	if b == 0 { // also true for negative zero
		return 0, ErrDivisionByZero
	}
	return finalizeResult(a / b)
}

// significantDigits is the precision of every result. It is enough to remove
// floating-point noise, such as 0.1 + 0.2 = 0.30000000000000004, while keeping
// all the digits a result can reliably have.
const significantDigits = 16

// finalizeResult rejects results that are not finite numbers, turns negative
// zero into zero and rounds the others to significantDigits.
func finalizeResult(result float64) (float64, error) {
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return 0, ErrOverflow
	}
	if result == 0 { // also true for negative zero, which would be written as -0
		return 0, nil
	}
	return roundToSignificantDigits(result), nil
}

func roundToSignificantDigits(value float64) float64 {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'g', significantDigits, 64), 64)
	if err != nil {
		// The rounded value is outside the float64 range, which happens only
		// next to math.MaxFloat64. The exact value is still a valid result.
		return value
	}
	return rounded
}
