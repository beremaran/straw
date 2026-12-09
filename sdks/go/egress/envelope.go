package egress

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func MarshalEnvelope(env *strawpb.Envelope) ([]byte, error) {
	if env == nil {
		return nil, errNilEnvelope
	}

	raw, err := proto.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("marshal envelope: %w", err)
	}

	return raw, nil
}

func UnmarshalEnvelope(raw []byte) (*strawpb.Envelope, error) {
	env := &strawpb.Envelope{}

	err := proto.Unmarshal(raw, env)
	if err != nil {
		return nil, fmt.Errorf("unmarshal envelope: %w", err)
	}

	return env, nil
}
