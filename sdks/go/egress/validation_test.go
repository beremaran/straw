package egress

import (
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestValidateAssignRequestRejectsUnknownMode(t *testing.T) {
	if ValidateAssignRequest(&strawpb.AssignRequest{Mode: strawpb.RequestMode(99)}) == nil {
		t.Fatal("unknown request mode passed executable validation")
	}
}
