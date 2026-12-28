package errorsx

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidActivity = status.New(codes.InvalidArgument, "invalid activity")
	// ErrActivityRejected: the policer did not approve the activity.
	ErrActivityRejected = status.New(codes.PermissionDenied, "activity rejected")
	// ErrNotarizationFailed: the notary could not apply the activity.
	ErrNotarizationFailed = status.New(codes.FailedPrecondition, "notarization failed")

	ErrPersistTowerVersion = status.New(codes.Internal, "persist tower version failed")
	ErrUnmarshalTower      = status.New(codes.Internal, "unmarshal tower version failed")
)
