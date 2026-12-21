package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const (
	bodyNotJSONObject      = "request body must be a valid JSON object"
	missingRequiredFields  = "operation, a and b are required"
	operationNotString     = "operation must be a string"
	operandNotFiniteNumber = "a and b must be finite numbers"
	unknownOperation       = "operation must be one of: add, subtract, multiply, divide, power, percent, sqrt"
	divisionByZero         = "division by zero"
	resultOutOfRange       = "result is out of range"
	methodNotAllowed       = "method not allowed"
)

func callCalculateEndpoint(method, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/api/calculate", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	CalculateEndpointHandler().ServeHTTP(recorder, request)
	return recorder
}

// assertJSONResponse compares the whole body, so extra fields or leaked
// internal details make the test fail.
func assertJSONResponse(t *testing.T, response *httptest.ResponseRecorder, wantStatus int, wantBody map[string]any) {
	t.Helper()

	if response.Code != wantStatus {
		t.Errorf("status: got %d, want %d", response.Code, wantStatus)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type: got %q, want %q", got, "application/json")
	}

	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not a JSON object: %v (%q)", err, response.Body.String())
	}
	if !reflect.DeepEqual(body, wantBody) {
		t.Errorf("body: got %v, want %v", body, wantBody)
	}
}

func TestCalculateReturnsResult(t *testing.T) {
	cases := []struct {
		name string
		body string
		want float64
	}{
		{name: "add", body: `{"operation":"add","a":10,"b":5}`, want: 15},
		{name: "subtract", body: `{"operation":"subtract","a":10,"b":5}`, want: 5},
		{name: "multiply", body: `{"operation":"multiply","a":10,"b":5}`, want: 50},
		{name: "divide", body: `{"operation":"divide","a":10,"b":4}`, want: 2.5},
		{name: "negative and decimal operands", body: `{"operation":"add","a":-1.5,"b":-2.25}`, want: -3.75},
		{name: "zero is not a missing operand", body: `{"operation":"add","a":0,"b":0}`, want: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertJSONResponse(t, callCalculateEndpoint(http.MethodPost, tc.body), http.StatusOK, map[string]any{"result": tc.want})
		})
	}
}

func TestCalculateReturnsErrorResponse(t *testing.T) {
	const badRequest, unprocessableEntity = http.StatusBadRequest, http.StatusUnprocessableEntity

	cases := []struct {
		name        string
		body        string
		wantStatus  int
		wantMessage string
	}{
		{"empty body", ``, badRequest, bodyNotJSONObject},
		{"malformed JSON", `{"operation":"add",`, badRequest, bodyNotJSONObject},
		{"JSON array", `[1,2]`, badRequest, bodyNotJSONObject},
		{"data after the object", `{"operation":"add","a":1,"b":2}{}`, badRequest, bodyNotJSONObject},
		{"NaN literal", `{"operation":"add","a":NaN,"b":2}`, badRequest, bodyNotJSONObject},
		{"Infinity literal", `{"operation":"add","a":1,"b":Infinity}`, badRequest, bodyNotJSONObject},

		{"empty object", `{}`, badRequest, missingRequiredFields},
		{"missing operation", `{"a":1,"b":2}`, badRequest, missingRequiredFields},
		{"missing a", `{"operation":"add","b":2}`, badRequest, missingRequiredFields},
		{"missing b", `{"operation":"add","a":1}`, badRequest, missingRequiredFields},
		{"null operand", `{"operation":"add","a":null,"b":2}`, badRequest, missingRequiredFields},

		{"numeric operation", `{"operation":1,"a":1,"b":2}`, badRequest, operationNotString},
		{"string operand", `{"operation":"add","a":"1","b":2}`, badRequest, operandNotFiniteNumber},
		{"boolean operand", `{"operation":"add","a":1,"b":true}`, badRequest, operandNotFiniteNumber},
		{"object operand", `{"operation":"add","a":{},"b":2}`, badRequest, operandNotFiniteNumber},
		{"NaN string", `{"operation":"add","a":"NaN","b":2}`, badRequest, operandNotFiniteNumber},
		{"operand above float64 range", `{"operation":"add","a":1e400,"b":2}`, badRequest, operandNotFiniteNumber},
		{"operand below float64 range", `{"operation":"add","a":1,"b":-1e400}`, badRequest, operandNotFiniteNumber},

		{"unknown operation", `{"operation":"modulo","a":1,"b":2}`, badRequest, unknownOperation},
		{"empty operation", `{"operation":"","a":1,"b":2}`, badRequest, unknownOperation},

		{"division by zero", `{"operation":"divide","a":1,"b":0}`, unprocessableEntity, divisionByZero},
		{"division by negative zero", `{"operation":"divide","a":1,"b":-0}`, unprocessableEntity, divisionByZero},
		{"result overflow", `{"operation":"multiply","a":1e308,"b":10}`, unprocessableEntity, resultOutOfRange},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertJSONResponse(t, callCalculateEndpoint(http.MethodPost, tc.body), tc.wantStatus, map[string]any{"error": tc.wantMessage})
		})
	}
}

func TestCalculateRejectsUnsupportedMethods(t *testing.T) {
	methods := []string{http.MethodGet, http.MethodPut, http.MethodPatch, http.MethodDelete}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			response := callCalculateEndpoint(method, "")

			assertJSONResponse(t, response, http.StatusMethodNotAllowed, map[string]any{"error": methodNotAllowed})
			if got := response.Header().Get("Allow"); got != http.MethodPost {
				t.Errorf("Allow: got %q, want %q", got, http.MethodPost)
			}
		})
	}
}
