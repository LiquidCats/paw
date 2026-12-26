package stamp_test

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/LiquidCats/paw/pkg/grpcx/middleware/stamp"
	commonv1 "github.com/LiquidCats/paw/pkg/paw/v1/common/v1"
)

func header(t *testing.T, msg proto.Message) string {
	t.Helper()
	raw, err := protojson.Marshal(msg)
	require.NoError(t, err)
	return base64.RawURLEncoding.EncodeToString(raw)
}

func TestUnaryServerInterceptor(t *testing.T) {
	const body = `{"towerId":"signed",  "issuedAtMs":"1746736509954"}`

	apiKey := &commonv1.ApiKeyStamp{PublicKey: make([]byte, 1952), Signature: make([]byte, 3309)}
	webAuthn := &commonv1.WebAuthnStamp{
		CredentialId:      []byte("id"),
		AuthenticatorData: make([]byte, 37),
		ClientDataJson:    []byte("{}"),
		Signature:         make([]byte, 3309),
	}
	apiKeyHeader, webAuthnHeader := header(t, apiKey), header(t, webAuthn)
	shortKey := header(t, &commonv1.ApiKeyStamp{PublicKey: []byte("short"), Signature: make([]byte, 3309)})

	tests := []struct {
		name      string
		md        metadata.MD
		wantCode  codes.Code
		wantField string
		wantStamp *commonv1.Stamp
	}{
		{
			name:      "api key",
			md:        metadata.Pairs(stamp.MetadataAPIKey, apiKeyHeader, stamp.MetadataBody, body),
			wantStamp: &commonv1.Stamp{Kind: &commonv1.Stamp_ApiKey{ApiKey: apiKey}},
		},
		{
			name:      "webauthn",
			md:        metadata.Pairs(stamp.MetadataWebAuthn, webAuthnHeader, stamp.MetadataBody, body),
			wantStamp: &commonv1.Stamp{Kind: &commonv1.Stamp_Webauthn{Webauthn: webAuthn}},
		},
		{name: "no metadata", wantCode: codes.Unauthenticated},
		{name: "no stamp", md: metadata.Pairs(stamp.MetadataBody, body), wantCode: codes.Unauthenticated},
		{name: "no body", md: metadata.Pairs(stamp.MetadataAPIKey, apiKeyHeader), wantCode: codes.Unauthenticated},
		{
			name:     "both stamps",
			md:       metadata.Pairs(stamp.MetadataAPIKey, apiKeyHeader, stamp.MetadataWebAuthn, webAuthnHeader, stamp.MetadataBody, body),
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "repeated stamp",
			md:       metadata.Pairs(stamp.MetadataAPIKey, apiKeyHeader, stamp.MetadataAPIKey, apiKeyHeader, stamp.MetadataBody, body),
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "not base64url",
			md:       metadata.Pairs(stamp.MetadataAPIKey, "{}", stamp.MetadataBody, body),
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "webauthn stamp in api key header",
			md:       metadata.Pairs(stamp.MetadataAPIKey, webAuthnHeader, stamp.MetadataBody, body),
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "malformed webauthn stamp",
			md:       metadata.Pairs(stamp.MetadataWebAuthn, apiKeyHeader, stamp.MetadataBody, body),
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "repeated body",
			md:       metadata.Pairs(stamp.MetadataAPIKey, apiKeyHeader, stamp.MetadataBody, body, stamp.MetadataBody, body),
			wantCode: codes.Unauthenticated,
		},
		{
			name:      "empty body",
			md:        metadata.Pairs(stamp.MetadataAPIKey, apiKeyHeader, stamp.MetadataBody, ""),
			wantCode:  codes.InvalidArgument,
			wantField: "body",
		},
		{
			name:      "wrong key length",
			md:        metadata.Pairs(stamp.MetadataAPIKey, shortKey, stamp.MetadataBody, body),
			wantCode:  codes.InvalidArgument,
			wantField: "stamp.api_key.public_key",
		},
		{
			name:     "body of another method",
			md:       metadata.Pairs(stamp.MetadataAPIKey, apiKeyHeader, stamp.MetadataBody, `{"other":1}`),
			wantCode: codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := func(ctx context.Context, req any) (any, error) {
				called = true
				got, ok := stamp.FromContext(ctx)
				require.True(t, ok)
				assert.Equal(t, body, string(got.GetBody()))
				assert.True(t, proto.Equal(tt.wantStamp, got.GetStamp()))
				assert.Equal(t, "signed", req.(*commonv1.CreateTowerRequest).GetTowerId())
				return nil, nil
			}

			ctx := metadata.NewIncomingContext(t.Context(), tt.md)
			_, err := stamp.UnaryServerInterceptor()(ctx, &commonv1.CreateTowerRequest{TowerId: "gateway copy"}, nil, next)

			assert.Equal(t, tt.wantCode, status.Code(err))
			assert.Equal(t, tt.wantCode == codes.OK, called)
			if tt.wantField != "" {
				require.Len(t, status.Convert(err).Details(), 1)
				violations := status.Convert(err).Details()[0].(*errdetails.BadRequest).GetFieldViolations()
				require.Len(t, violations, 1)
				assert.Equal(t, tt.wantField, violations[0].GetField())
			}
		})
	}
}

func TestFromContextWithoutStamp(t *testing.T) {
	_, ok := stamp.FromContext(t.Context())
	assert.False(t, ok)
}
