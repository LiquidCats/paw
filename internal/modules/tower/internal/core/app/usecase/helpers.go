package usecase

import (
	"github.com/rotisserie/eris"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	commonv1 "github.com/LiquidCats/paw/pkg/paw/v1/common/v1"
)

func toResultFromJson[R proto.Message](b []byte) (*commonv1.Result, error) {
	result := &commonv1.Result{}
	if err := setKindFromJson[R](result, b); err != nil {
		return nil, eris.Wrap(err, "activity result")
	}

	return result, nil
}

func toParamsFromJson[P proto.Message](b []byte) (*commonv1.Params, error) {
	params := &commonv1.Params{}
	if err := setKindFromJson[P](params, b); err != nil {
		return nil, eris.Wrap(err, "activity params")
	}

	return params, nil
}

// setKindFromJson parses b as K and sets it on the dst "kind" oneof field of type K.
func setKindFromJson[K proto.Message](dst proto.Message, b []byte) error {
	var zero K
	kind := zero.ProtoReflect().New()
	name := kind.Descriptor().FullName()

	if err := protojson.Unmarshal(b, kind.Interface()); err != nil {
		return eris.Wrapf(err, "unmarshal %s", name)
	}

	msg := dst.ProtoReflect()
	fields := msg.Descriptor().Oneofs().ByName("kind").Fields()
	for i := range fields.Len() {
		if field := fields.Get(i); field.Message().FullName() == name {
			msg.Set(field, protoreflect.ValueOfMessage(kind))

			return nil
		}
	}

	return eris.Errorf("%s has no kind for %s", msg.Descriptor().FullName(), name)
}
