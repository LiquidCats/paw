package validate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LiquidCats/paw/pkg/grpcx/middleware/validate"
	pawv1 "github.com/LiquidCats/paw/pkg/paw/v1"
	commonv1 "github.com/LiquidCats/paw/pkg/paw/v1/common/v1"
)

func validRequest() *commonv1.CreateTowerRequest {
	return &commonv1.CreateTowerRequest{
		IssuedAtMs: 1746736509954,
		Params: &commonv1.CreateTowerParams{
			TowerName: "my tower",
			RootEmail: "root@example.com",
			RootAuthenticator: &commonv1.CreateTowerParams_Authenticator{
				AuthenticatorName: "key",
			},
		},
		Type: commonv1.ActivityType_ACTIVITY_TYPE_CREATE_TOWER,
	}
}

func TestUnaryServerInterceptor(t *testing.T) {
	tests := []struct {
		name     string
		mutate   func(r *commonv1.CreateTowerRequest)
		wantCode codes.Code
	}{
		{
			name:     "valid",
			mutate:   func(*commonv1.CreateTowerRequest) {},
			wantCode: codes.OK,
		},
		{
			name:     "bad email",
			mutate:   func(r *commonv1.CreateTowerRequest) { r.Params.RootEmail = "nope" },
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "missing params",
			mutate:   func(r *commonv1.CreateTowerRequest) { r.Params = nil },
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "tower id set on create",
			mutate:   func(r *commonv1.CreateTowerRequest) { r.TowerId = "0198c7a4-0000-7000-8000-000000000001" },
			wantCode: codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validRequest()
			tt.mutate(req)

			called := false
			next := func(context.Context, any) (any, error) {
				called = true
				return &pawv1.ActivityResponse{}, nil
			}

			_, err := validate.UnaryServerInterceptor()(context.Background(), req, nil, next)

			assert.Equal(t, tt.wantCode, status.Code(err))
			assert.Equal(t, tt.wantCode == codes.OK, called)
		})
	}
}

func TestUnaryServerInterceptorRejectsNonProtoRequest(t *testing.T) {
	next := func(context.Context, any) (any, error) {
		t.Error("handler must not be called")
		return nil, nil
	}

	_, err := validate.UnaryServerInterceptor()(t.Context(), "not a proto", nil, next)

	assert.Equal(t, codes.Internal, status.Code(err))
}
