package middleware

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
)

type bodyKey struct{}

// identifyingHeaders would let the tower link an activity to a client.
var identifyingHeaders = [...]string{"X-Forwarded-For", "X-Forwarded-Host", "X-Real-Ip", "Forwarded", "Authorization"}

// Anonymize keeps the raw body (the bytes the user signed) in the request context
// and strips everything that identifies the client before grpc-gateway sees the request.
func Anonymize(next http.Handler, maxBodyBytes int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "cannot read request body", http.StatusBadRequest)
			return
		}

		r.Body = io.NopCloser(bytes.NewReader(body))
		// grpc-gateway turns RemoteAddr and Host into x-forwarded-for / x-forwarded-host metadata.
		r.RemoteAddr = ""
		r.Host = ""
		for _, h := range identifyingHeaders {
			r.Header.Del(h)
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), bodyKey{}, body)))
	})
}

// Body returns the raw request body captured by Anonymize.
func Body(ctx context.Context) []byte {
	b, _ := ctx.Value(bodyKey{}).([]byte)
	return b
}
