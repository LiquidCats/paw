package middleware_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LiquidCats/paw/internal/modules/gateway/internal/adapter/inbound/middleware"
)

func TestAnonymize(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		maxBytes   int64
		wantStatus int
	}{
		{name: "passes body through unchanged", body: `{"a":1,  "b" : "x"}`, maxBytes: 1024, wantStatus: http.StatusOK},
		{name: "empty body", body: "", maxBytes: 1024, wantStatus: http.StatusOK},
		{name: "body over limit", body: strings.Repeat("x", 11), maxBytes: 10, wantStatus: http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *http.Request
			var gotBody []byte
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r
				b, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				gotBody = b
			})

			req := httptest.NewRequest(http.MethodPost, "http://gw.example/v1/activities/create_tower", strings.NewReader(tt.body))
			req.RemoteAddr = "203.0.113.7:51234"
			req.Header.Set("X-Forwarded-For", "198.51.100.1")
			req.Header.Set("X-Forwarded-Host", "evil.example")
			req.Header.Set("X-Real-IP", "198.51.100.1")
			req.Header.Set("Forwarded", "for=198.51.100.1")
			req.Header.Set("Authorization", "Bearer secret")
			req.Header.Set("X-Stamp", "stamp")
			rec := httptest.NewRecorder()

			middleware.Anonymize(next, tt.maxBytes).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantStatus != http.StatusOK {
				assert.Nil(t, got, "next handler must not run")
				return
			}

			require.NotNil(t, got)
			assert.Equal(t, tt.body, string(gotBody))
			assert.Equal(t, tt.body, string(middleware.Body(got.Context())))
			assert.Empty(t, got.RemoteAddr)
			assert.Empty(t, got.Host)
			for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Real-Ip", "Forwarded", "Authorization"} {
				assert.Empty(t, got.Header.Values(h), h)
			}
			assert.Equal(t, "stamp", got.Header.Get("X-Stamp"))
		})
	}
}
