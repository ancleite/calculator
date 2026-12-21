package calculator

import (
	"math"
	"testing"
)

func TestPower(t *testing.T) {
	runOperationTestCases(t, Power, []operationTestCase{
		{name: "positive integers", a: 2, b: 10, want: 1024},
		{name: "exponent zero", a: 5, b: 0, want: 1},
		{name: "exponent one", a: 5, b: 1, want: 5},
		{name: "negative exponent", a: 2, b: -2, want: 0.25},
		{name: "decimal exponent", a: 9, b: 0.5, want: 3},
		{name: "negative base with an odd exponent", a: -2, b: 3, want: -8},
		{name: "negative base with an even exponent", a: -2, b: 2, want: 4},
		{name: "zero base", a: 0, b: 5, want: 0},
		{name: "zero to the power of zero is one", a: 0, b: 0, want: 1},
		{name: "result too small for float64 becomes zero", a: 10, b: -400, want: 0},
		{name: "zero to a negative power", a: 0, b: -1, wantErr: ErrDivisionByZero},
		{name: "negative base with a fractional exponent", a: -8, b: 0.5, wantErr: ErrUndefinedResult},
		{name: "overflow", a: 10, b: 400, wantErr: ErrOverflow},
		{name: "negative overflow", a: -10, b: 401, wantErr: ErrOverflow},
	})
}

// PercentOf(base, percent) is percent% of base: the first argument is the
// number the percentage is taken from.
func TestPercentOf(t *testing.T) {
	runOperationTestCases(t, PercentOf, []operationTestCase{
		{name: "10% of 200", a: 200, b: 10, want: 20},
		{name: "decimal percentage", a: 80, b: 12.5, want: 10},
		{name: "0%", a: 50, b: 0, want: 0},
		{name: "100%", a: 1000, b: 100, want: 1000},
		{name: "more than 100%", a: 200, b: 150, want: 300},
		{name: "negative base", a: -200, b: 10, want: -20},
		{name: "negative percentage", a: 200, b: -10, want: -20},
		{name: "zero base", a: 0, b: 50, want: 0},
		{name: "overflow", a: 1e308, b: 1e5, wantErr: ErrOverflow},
	})
}

func TestSquareRoot(t *testing.T) {
	squareRoot := func(value, _ float64) (float64, error) { return SquareRoot(value) }

	runOperationTestCases(t, squareRoot, []operationTestCase{
		{name: "perfect square", a: 16, want: 4},
		{name: "zero", a: 0, want: 0},
		{name: "decimal", a: 0.25, want: 0.5},
		{name: "small number", a: 1e-4, want: 0.01},
		{name: "large number", a: 1e300, want: 1e150},
		{name: "negative number", a: -4, wantErr: ErrUndefinedResult},
	})
}

// Like the basic operations, the advanced ones round to 16 significant digits
// and never return negative zero. These comparisons are exact.
func TestAdvancedOperationResultsAreRoundedAndHaveNoNegativeZero(t *testing.T) {
	negativeZero := math.Copysign(0, -1)

	cases := []struct {
		name string
		got  func() (float64, error)
		want float64
	}{
		{"power: 1.1 ^ 2", func() (float64, error) { return Power(1.1, 2) }, 1.21},
		{"power: 2 ^ 0.5", func() (float64, error) { return Power(2, 0.5) }, 1.414213562373095},
		{"power: -0 ^ 3", func() (float64, error) { return Power(negativeZero, 3) }, 0},
		{"percent: 10% of 0.3", func() (float64, error) { return PercentOf(0.3, 10) }, 0.03},
		{"percent: 150% of 1e308 stays valid", func() (float64, error) { return PercentOf(1e308, 150) }, 1.5e308},
		{"percent: -0", func() (float64, error) { return PercentOf(negativeZero, 50) }, 0},
		{"sqrt: 2", func() (float64, error) { return SquareRoot(2) }, 1.414213562373095},
		{"sqrt: -0", func() (float64, error) { return SquareRoot(negativeZero) }, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.got()

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want || math.Signbit(got) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
