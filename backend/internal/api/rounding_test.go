package api

import (
	"net/http"
	"testing"
)

func TestCalculateReturnsResultRoundedToRemoveFloatingPointNoise(t *testing.T) {
	response := callCalculateEndpoint(http.MethodPost, `{"operation":"add","a":0.1,"b":0.2}`)

	assertJSONResponse(t, response, http.StatusOK, map[string]any{"result": 0.3})
}
