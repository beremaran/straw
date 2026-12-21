package control

import (
	"errors"
	"testing"

	"github.com/beremaran/straw/server/internal/config"
)

func TestPrepareRuntimeSnapshotRejectsConfigValidNonExecutablePool(t *testing.T) {
	t.Parallel()

	snapshot := adminTestSnapshot()
	snapshot.ExecutorPools[0].ExecutorType = "http"

	if _, err := config.PrepareSnapshot(snapshot); err != nil {
		t.Fatalf("config.PrepareSnapshot() error = %v, want config-valid snapshot", err)
	}

	if _, err := prepareRuntimeSnapshot(snapshot); !errors.Is(err, config.ErrInvalidSnapshot) {
		t.Fatalf("prepareRuntimeSnapshot() error = %v, want ErrInvalidSnapshot", err)
	}
}
