// Package validate enforces the buf.validate rules declared in the protos.
package validate

import (
	"context"

	"buf.build/go/protovalidate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/LiquidCats/paw/pkg/grpcx/middleware/internal"
)

// UnaryServerInterceptor rejects requests that break their protovalidate rules with InvalidArgument.
// Chain it after stamp.UnaryServerInterceptor so it validates the request rebuilt from the signed body.
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		msg, ok := req.(proto.Message)
		if !ok {
			return nil, status.Error(codes.Internal, "request is not a protobuf message")
		}

		if err := protovalidate.Validate(msg); err != nil {
			return nil, internal.ValidationStatus(err)
		}

		return next(ctx, req)
	}
}
