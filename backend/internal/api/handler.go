// Package api exposes the calculator over HTTP.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"sezzle/backend/internal/calculator"
)

const (
	msgBodyNotJSONObject      = "request body must be a valid JSON object"
	msgMissingRequiredFields  = "operation, a and b are required"
	msgMissingOperand         = "operation and a are required"
	msgOperationNotString     = "operation must be a string"
	msgOperandNotFiniteNumber = "a and b must be finite numbers"
	msgUnknownOperation       = "operation must be one of: add, subtract, multiply, divide, power, percent, sqrt"
	msgDivisionByZero         = "division by zero"
	msgUndefinedResult        = "result is undefined"
	msgResultOutOfRange       = "result is out of range"
	msgMethodNotAllowed       = "method not allowed"
	msgInternalError          = "internal server error"
)

type binaryOperation func(a, b float64) (float64, error)

// unaryOperation works on a single number, so requests for it need no b.
type unaryOperation func(a float64) (float64, error)

var binaryOperationsByName = map[string]binaryOperation{
	"add":      calculator.Add,
	"subtract": calculator.Subtract,
	"multiply": calculator.Multiply,
	"divide":   calculator.Divide,
	"power":    calculator.Power,
	"percent":  calculator.PercentOf,
}

var unaryOperationsByName = map[string]unaryOperation{
	"sqrt": calculator.SquareRoot,
}

// calculateRequest uses pointers so that a missing or null field (nil)
// can be told apart from a valid zero value.
type calculateRequest struct {
	Operation *string  `json:"operation"`
	A         *float64 `json:"a"`
	B         *float64 `json:"b"`
}

type calculateResponse struct {
	Result float64 `json:"result"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// CalculateEndpointHandler returns the HTTP handler for the calculate
// endpoint: it serves POST /api/calculate and answers other methods with 405.
func CalculateEndpointHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/calculate", handleCalculate)
	return mux
}

func handleCalculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, msgMethodNotAllowed)
		return
	}

	request, invalidReason := parseCalculateRequest(r.Body)
	if invalidReason != "" {
		writeError(w, http.StatusBadRequest, invalidReason)
		return
	}

	calculation, invalidReason := selectCalculation(request)
	if invalidReason != "" {
		writeError(w, http.StatusBadRequest, invalidReason)
		return
	}

	result, err := calculation()
	if err != nil {
		writeCalculationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, calculateResponse{Result: result})
}

// selectCalculation checks that the operation is supported and that its
// operands are present, and returns the calculator call to perform. Otherwise
// it returns a client-facing message describing why the request is invalid.
func selectCalculation(request calculateRequest) (calculation func() (float64, error), invalidReason string) {
	if request.Operation == nil {
		return nil, msgMissingRequiredFields
	}

	if operate, known := unaryOperationsByName[*request.Operation]; known {
		if request.A == nil {
			return nil, msgMissingOperand
		}
		return func() (float64, error) { return operate(*request.A) }, ""
	}

	if operate, known := binaryOperationsByName[*request.Operation]; known {
		if request.A == nil || request.B == nil {
			return nil, msgMissingRequiredFields
		}
		return func() (float64, error) { return operate(*request.A, *request.B) }, ""
	}

	return nil, msgUnknownOperation
}

// parseCalculateRequest parses the request body. It returns a client-facing
// message describing why the body cannot be read, or an empty string if it can.
func parseCalculateRequest(body io.Reader) (request calculateRequest, invalidReason string) {
	data, err := io.ReadAll(body)
	if err == nil {
		// Unmarshal, unlike Decoder, also rejects data after the JSON value.
		err = json.Unmarshal(data, &request)
	}

	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &typeErr) && typeErr.Field == "operation":
		return request, msgOperationNotString
	case errors.As(err, &typeErr) && (typeErr.Field == "a" || typeErr.Field == "b"):
		// Also covers numbers outside the float64 range, such as 1e400.
		return request, msgOperandNotFiniteNumber
	case err != nil:
		return request, msgBodyNotJSONObject
	}
	return request, ""
}

func writeCalculationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, calculator.ErrDivisionByZero):
		writeError(w, http.StatusUnprocessableEntity, msgDivisionByZero)
	case errors.Is(err, calculator.ErrUndefinedResult):
		writeError(w, http.StatusUnprocessableEntity, msgUndefinedResult)
	case errors.Is(err, calculator.ErrOverflow):
		writeError(w, http.StatusUnprocessableEntity, msgResultOutOfRange)
	default:
		writeError(w, http.StatusInternalServerError, msgInternalError)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status is already sent, so a failed write cannot be reported.
	_ = json.NewEncoder(w).Encode(body)
}
