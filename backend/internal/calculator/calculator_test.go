package calculator

import (
	"errors"
	"math"
	"testing"
)

// floatTolerance absorbs floating-point rounding, such as 0.1 + 0.2 != 0.3.
const floatTolerance = 1e-9

type operationTestCase struct {
	name    string
	a, b    float64
	want    float64
	wantErr error
}

func runOperationTestCases(t *testing.T, operation func(a, b float64) (float64, error), cases []operationTestCase) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := operation(tc.a, tc.b)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("(%g, %g): got error %v, want %v", tc.a, tc.b, err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}
			// NaN fails every comparison, so it needs its own check.
			if math.IsNaN(got) || math.Abs(got-tc.want) > floatTolerance {
				t.Errorf("(%g, %g): got %g, want %g", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	runOperationTestCases(t, Add, []operationTestCase{
		{name: "positive numbers", a: 2, b: 3, want: 5},
		{name: "negative numbers", a: -2, b: -3, want: -5},
		{name: "mixed signs", a: -2, b: 3, want: 1},
		{name: "decimal numbers", a: 0.1, b: 0.2, want: 0.3},
		{name: "zero", a: 7, b: 0, want: 7},
		{name: "opposite numbers", a: 5, b: -5, want: 0},
		{name: "overflow", a: math.MaxFloat64, b: math.MaxFloat64, wantErr: ErrOverflow},
	})
}

func TestSubtract(t *testing.T) {
	runOperationTestCases(t, Subtract, []operationTestCase{
		{name: "positive numbers", a: 5, b: 3, want: 2},
		{name: "negative result", a: 3, b: 5, want: -2},
		{name: "negative numbers", a: -5, b: -3, want: -2},
		{name: "decimal numbers", a: 1.5, b: 0.25, want: 1.25},
		{name: "subtract zero", a: 7, b: 0, want: 7},
		{name: "subtract from zero", a: 0, b: 7, want: -7},
		{name: "overflow", a: -math.MaxFloat64, b: math.MaxFloat64, wantErr: ErrOverflow},
	})
}

func TestMultiply(t *testing.T) {
	runOperationTestCases(t, Multiply, []operationTestCase{
		{name: "positive numbers", a: 4, b: 3, want: 12},
		{name: "one negative number", a: -4, b: 3, want: -12},
		{name: "two negative numbers", a: -4, b: -3, want: 12},
		{name: "decimal numbers", a: 2.5, b: 0.4, want: 1},
		{name: "multiply by zero", a: 123.45, b: 0, want: 0},
		{name: "multiply by one", a: 123.45, b: 1, want: 123.45},
		{name: "overflow", a: math.MaxFloat64, b: 2, wantErr: ErrOverflow},
	})
}

func TestDivide(t *testing.T) {
	negativeZero := math.Copysign(0, -1) // the literal -0.0 is positive zero in Go

	runOperationTestCases(t, Divide, []operationTestCase{
		{name: "positive numbers", a: 12, b: 3, want: 4},
		{name: "one negative number", a: -12, b: 3, want: -4},
		{name: "two negative numbers", a: -12, b: -3, want: 4},
		{name: "decimal numbers", a: 7.5, b: 2.5, want: 3},
		{name: "non-terminating result", a: 1, b: 3, want: 0.3333333333333333},
		{name: "zero dividend", a: 0, b: 5, want: 0},
		{name: "division by zero", a: 10, b: 0, wantErr: ErrDivisionByZero},
		{name: "zero divided by zero", a: 0, b: 0, wantErr: ErrDivisionByZero},
		{name: "division by negative zero", a: 10, b: negativeZero, wantErr: ErrDivisionByZero},
		{name: "overflow", a: math.MaxFloat64, b: 0.5, wantErr: ErrOverflow},
	})
}
