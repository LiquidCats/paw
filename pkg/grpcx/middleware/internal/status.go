package internal

import (
	"errors"

	"buf.build/go/protovalidate"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ValidationStatus(err error) error {
	if err == nil {
		return nil
	}

	validationErr, ok := errors.AsType[*protovalidate.ValidationError](err)
	if !ok {
		return status.Error(codes.Internal, "validation failed")
	}

	details := &errdetails.BadRequest{}

	for _, v := range validationErr.ToProto().GetViolations() {
		details.FieldViolations = append(
			details.FieldViolations,
			&errdetails.BadRequest_FieldViolation{
				Field:       protovalidate.FieldPathString(v.GetField()),
				Description: v.GetMessage(),
			},
		)
	}

	st := status.New(codes.InvalidArgument, "invalid request")

	enriched, err := st.WithDetails(details)
	if err != nil {
		return st.Err()
	}

	return enriched.Err()
}
