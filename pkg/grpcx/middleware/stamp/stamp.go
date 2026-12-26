// Package stamp hands the signed request body and its stamp to gRPC handlers.
package stamp

import (
	"context"
	"encoding/base64"

	"buf.build/go/protovalidate"
	"github.com/rotisserie/eris"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/LiquidCats/paw/pkg/grpcx/middleware/internal"
	commonv1 "github.com/LiquidCats/paw/pkg/paw/v1/common/v1"
)

// Each stamp header is unpadded base64url of the JSON form of its message:
// ApiKeyStamp in X-Stamp, WebAuthnStamp in X-Stamp-WebAuthn.
const (
	HeaderAPIKey   = "x-stamp"
	HeaderWebAuthn = "x-stamp-webauthn"

	MetadataWebAuthn = "x-stamp-webauthn"
	MetadataAPIKey   = "x-stamp"
	MetadataBody     = "x-paw-body-bin"
)

type stampedBodyKey struct{}

// UnaryServerInterceptor requires exactly one well-formed stamp and the signed body, and
// exposes both through FromContext. It does NOT verify the signature: only the policy
// engine enclave can decide that, so handlers must not treat the caller as authenticated.
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)

		bodies := md.Get(MetadataBody)
		if len(bodies) != 1 {
			return nil, status.Error(codes.Unauthenticated, "signed body required")
		}

		s, err := parse(md.Get(MetadataAPIKey), md.Get(MetadataWebAuthn))
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		stamped := &commonv1.StampedBody{Body: []byte(bodies[0]), Stamp: s}
		if err = protovalidate.Validate(stamped); err != nil {
			return nil, internal.ValidationStatus(err)
		}

		// Trust only what was signed: rebuild the request from the signed bytes,
		// discarding the message the gateway decoded.
		signed := req.(proto.Message).ProtoReflect().New().Interface() // nolint:errcheck
		if err = protojson.Unmarshal(stamped.GetBody(), signed); err != nil {
			return nil, status.Error(codes.InvalidArgument, "signed body does not match method")
		}

		return next(context.WithValue(ctx, stampedBodyKey{}, stamped), signed)
	}
}

// FromContext returns the stamped body stored by UnaryServerInterceptor.
func FromContext(ctx context.Context) (*commonv1.StampedBody, bool) {
	s, ok := ctx.Value(stampedBodyKey{}).(*commonv1.StampedBody)
	return s, ok
}

func parse(apiKey, webAuthn []string) (*commonv1.Stamp, error) {
	switch {
	case len(apiKey) == 1 && len(webAuthn) == 0:
		s := &commonv1.ApiKeyStamp{}
		if err := decode(apiKey[0], s); err != nil {
			return nil, err
		}
		return &commonv1.Stamp{Kind: &commonv1.Stamp_ApiKey{ApiKey: s}}, nil
	case len(apiKey) == 0 && len(webAuthn) == 1:
		s := &commonv1.WebAuthnStamp{}
		if err := decode(webAuthn[0], s); err != nil {
			return nil, err
		}
		return &commonv1.Stamp{Kind: &commonv1.Stamp_Webauthn{Webauthn: s}}, nil
	default:
		return nil, eris.New("exactly one stamp required")
	}
}

func decode(header string, msg proto.Message) error {
	raw, err := base64.RawURLEncoding.DecodeString(header)
	if err != nil {
		return eris.New("malformed stamp")
	}
	if err = protojson.Unmarshal(raw, msg); err != nil {
		return eris.New("malformed stamp json")
	}
	return nil
}
