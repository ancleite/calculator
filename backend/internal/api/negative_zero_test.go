package api

import (
	"net/http"
	"strings"
	"testing"
)

// The body is compared as text because JSON decoders read -0 and 0 as equal.
func TestCalculateReturnsZeroWithoutSignWhenResultIsNegativeZero(t *testing.T) {
	response := callCalculateEndpoint(http.MethodPost, `{"operation":"multiply","a":-1,"b":0}`)

	if response.Code != http.StatusOK {
		t.Errorf("status: got %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := strings.TrimSpace(response.Body.String()), `{"result":0}`; got != want {
		t.Errorf("body: got %s, want %s", got, want)
	}
}
