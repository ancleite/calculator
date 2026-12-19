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
	msgOperationNotString     = "operation must be a string"
	msgOperandNotFiniteNumber = "a and b must be finite numbers"
	msgUnknownOperation       = "operation must be one of: add, subtract, multiply, divide"
	msgDivisionByZero         = "division by zero"
	msgResultOutOfRange       = "result is out of range"
	msgMethodNotAllowed       = "method not allowed"
	msgInternalError          = "internal server error"
)

type binaryOperation func(a, b float64) (float64, error)

var operationsByName = map[string]binaryOperation{
	"add":      calculator.Add,
	"subtract": calculator.Subtract,
	"multiply": calculator.Multiply,
	"divide":   calculator.Divide,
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

	operate, known := operationsByName[*request.Operation]
	if !known {
		writeError(w, http.StatusBadRequest, msgUnknownOperation)
		return
	}

	result, err := operate(*request.A, *request.B)
	if err != nil {
		writeCalculationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, calculateResponse{Result: result})
}

// parseCalculateRequest parses and validates the request body. It returns a
// client-facing message describing why the request is invalid, or an empty
// string if it is valid.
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
	case request.Operation == nil || request.A == nil || request.B == nil:
		return request, msgMissingRequiredFields
	}
	return request, ""
}

func writeCalculationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, calculator.ErrDivisionByZero):
		writeError(w, http.StatusUnprocessableEntity, msgDivisionByZero)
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
