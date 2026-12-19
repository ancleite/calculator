package calculator

import (
	"math"
	"testing"
)

// Results are rounded to 16 significant digits, so floating-point noise such
// as 0.1 + 0.2 = 0.30000000000000004 never reaches the user. Unlike the other
// calculator tests, these compare results exactly, without a tolerance.
func TestResultsAreRoundedToSixteenSignificantDigits(t *testing.T) {
	cases := []struct {
		name      string
		operation func(a, b float64) (float64, error)
		a, b      float64
		want      float64
	}{
		{"add: 0.1 + 0.2", Add, 0.1, 0.2, 0.3},
		{"add: negative decimals", Add, -0.1, -0.2, -0.3},
		{"subtract: 0.3 - 0.1", Subtract, 0.3, 0.1, 0.2},
		{"multiply: 0.1 * 3", Multiply, 0.1, 3, 0.3},
		{"multiply: 0.1 * 0.2", Multiply, 0.1, 0.2, 0.02},
		{"divide: 10 / 3", Divide, 10, 3, 3.333333333333333},
		{"large number with more than 16 digits", Add, 123456789012345678, 0, 1.234567890123457e17},
		{"exact result is untouched", Divide, 10, 4, 2.5},
		{"result with 16 digits is untouched", Divide, 1, 3, 0.3333333333333333},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.operation(tc.a, tc.b)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("(%g, %g): got %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// Rounding to 16 digits would push the largest float64 values past the
// float64 range. They are valid results, so they must keep their exact value.
func TestLargestFloat64ResultIsNotTurnedIntoAnOverflow(t *testing.T) {
	got, err := Add(math.MaxFloat64, 0)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != math.MaxFloat64 {
		t.Errorf("got %v, want %v", got, math.MaxFloat64)
	}
}
