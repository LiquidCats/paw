package encoding

import (
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

var marshaler = protojson.MarshalOptions{
	UseProtoNames:     true,
	EmitDefaultValues: true,
}

type Marshaler struct {
}

func (m *Marshaler) Marshal(msg proto.Message) ([]byte, error) {
	return marshaler.Marshal(msg)
}

var unmarshaler = protojson.UnmarshalOptions{
	DiscardUnknown: true,
}

func (m *Marshaler) Unmarshal(data []byte, msg proto.Message) error {
	return unmarshaler.Unmarshal(data, msg)
}
