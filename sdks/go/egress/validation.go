package egress

import (
	"errors"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

var errAssignRequestInvalid = errors.New("invalid assign request")

// ValidateAssignRequest checks fields required for assignment execution.
func ValidateAssignRequest(m *strawpb.AssignRequest) error {
	if m == nil {
		return errAssignRequestInvalid
	}

	if _, ok := strawpb.RequestMode_name[int32(m.GetMode())]; !ok {
		return errAssignRequestInvalid
	}

	return nil
}
