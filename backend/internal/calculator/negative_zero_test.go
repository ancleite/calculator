package calculator

import (
	"math"
	"testing"
)

// A result of negative zero must be returned as plain zero: it would otherwise
// be written as -0 in the API response.
func TestNegativeZeroResultIsReturnedAsZero(t *testing.T) {
	negativeZero := math.Copysign(0, -1) // the literal -0.0 is positive zero in Go

	cases := []struct {
		name      string
		operation func(a, b float64) (float64, error)
		a, b      float64
	}{
		{"multiply: -1 * 0", Multiply, -1, 0},
		{"multiply: 0 * -5", Multiply, 0, -5},
		{"divide: 0 / -5", Divide, 0, -5},
		{"add: -0 + -0", Add, negativeZero, negativeZero},
		{"subtract: -0 - 0", Subtract, negativeZero, 0},
		{"multiply: tiny negative product that underflows", Multiply, -1e-200, 1e-200},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.operation(tc.a, tc.b)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != 0 || math.Signbit(got) {
				t.Errorf("(%g, %g): got %v, want 0 without a sign", tc.a, tc.b, got)
			}
		})
	}
}
