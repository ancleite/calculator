package calculator

import (
	"math"
	"testing"
)

// JSON cannot represent NaN, so no operation may return it.
func TestOperationsRejectNaNResults(t *testing.T) {
	positiveInfinity := math.Inf(1)

	operations := []struct {
		name    string
		operate func(a, b float64) (float64, error)
		a, b    float64
	}{
		{name: "add: +Inf + -Inf", operate: Add, a: positiveInfinity, b: -positiveInfinity},
		{name: "subtract: +Inf - +Inf", operate: Subtract, a: positiveInfinity, b: positiveInfinity},
		{name: "multiply: +Inf * 0", operate: Multiply, a: positiveInfinity, b: 0},
		{name: "divide: +Inf / +Inf", operate: Divide, a: positiveInfinity, b: positiveInfinity},
	}

	for _, op := range operations {
		runOperationTestCases(t, op.operate, []operationTestCase{
			{name: op.name, a: op.a, b: op.b, wantErr: ErrOverflow},
		})
	}
}
