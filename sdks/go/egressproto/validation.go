package egressproto

import (
	"errors"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

var errAssignRequestInvalid = errors.New("invalid assign request")

func ValidateAssignRequest(m *strawpb.AssignRequest) error {
	if m == nil {
		return errAssignRequestInvalid
	}

	if _, ok := strawpb.RequestMode_name[int32(m.GetMode())]; !ok {
		return errAssignRequestInvalid
	}

	return nil
}
