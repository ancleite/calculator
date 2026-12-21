package api

import (
	"net/http"
	"testing"
)

const (
	missingOperand  = "operation and a are required"
	undefinedResult = "result is undefined"
)

func TestCalculateAdvancedOperationsReturnResult(t *testing.T) {
	cases := []struct {
		name string
		body string
		want float64
	}{
		{"power", `{"operation":"power","a":2,"b":10}`, 1024},
		{"power with a decimal exponent", `{"operation":"power","a":4,"b":0.5}`, 2},
		{"percent: b percent of a", `{"operation":"percent","a":200,"b":10}`, 20},
		{"square root uses only a", `{"operation":"sqrt","a":16}`, 4},
		{"square root ignores b", `{"operation":"sqrt","a":16,"b":99}`, 4},
		{"square root is rounded", `{"operation":"sqrt","a":2}`, 1.414213562373095},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertJSONResponse(t, callCalculateEndpoint(http.MethodPost, tc.body), http.StatusOK, map[string]any{"result": tc.want})
		})
	}
}

func TestCalculateAdvancedOperationsReturnErrors(t *testing.T) {
	cases := []struct {
		name        string
		body        string
		wantStatus  int
		wantMessage string
	}{
		{"square root without a", `{"operation":"sqrt"}`, http.StatusBadRequest, missingOperand},
		{"square root with a null a", `{"operation":"sqrt","a":null}`, http.StatusBadRequest, missingOperand},
		{"square root with a text a", `{"operation":"sqrt","a":"16"}`, http.StatusBadRequest, operandNotFiniteNumber},
		{"power without b", `{"operation":"power","a":2}`, http.StatusBadRequest, missingRequiredFields},
		{"percent without b", `{"operation":"percent","a":200}`, http.StatusBadRequest, missingRequiredFields},
		{"square root of a negative number", `{"operation":"sqrt","a":-4}`, http.StatusUnprocessableEntity, undefinedResult},
		{"negative base with a fractional exponent", `{"operation":"power","a":-8,"b":0.5}`, http.StatusUnprocessableEntity, undefinedResult},
		{"zero to a negative power", `{"operation":"power","a":0,"b":-1}`, http.StatusUnprocessableEntity, divisionByZero},
		{"power overflow", `{"operation":"power","a":10,"b":400}`, http.StatusUnprocessableEntity, resultOutOfRange},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertJSONResponse(t, callCalculateEndpoint(http.MethodPost, tc.body), tc.wantStatus, map[string]any{"error": tc.wantMessage})
		})
	}
}
