package bybit_connector

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/bybit-exchange/bybit.go.api/handlers"
)

type errorTestTransport func(*http.Request) (*http.Response, error)

func (f errorTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAPIErrorPreservesHTTPStatus(t *testing.T) {
	for _, tc := range []struct {
		name, body, message string
		code                int64
	}{
		{"gateway error", `{"message":"Not Found"}`, "", 0},
		{"Bybit error", `{"retCode":10001,"retMsg":"invalid parameter"}`, "invalid parameter", 10001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := NewBybitHttpClient("", "", WithBaseURL("https://example.invalid"))
			client.HTTPClient = &http.Client{Transport: errorTestTransport(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			_, err := client.NewUtaBybitServiceNoParams().ListCard(context.Background())
			var apiErr *handlers.APIError
			if !errors.As(err, &apiErr) || apiErr.HTTPStatus != http.StatusNotFound ||
				apiErr.Code != tc.code || apiErr.Message != tc.message || !strings.Contains(err.Error(), "HTTP 404") {
				t.Fatalf("unexpected API error: %#v (%v)", apiErr, err)
			}
		})
	}
}
