package egress

import (
	"fmt"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/fingerprint"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/natsx"
)

const chrome120FingerprintProfile = "chrome_120"

// Identity holds the stable identity a worker registers with.
type Identity = sdkegress.Identity

// Worker is the SDK-owned assignment runtime used by the official worker.
type Worker = sdkegress.Worker

// SupportedFingerprintProfiles returns the exact named profiles executable by
// the official Egress worker.
func SupportedFingerprintProfiles() []string {
	return fingerprint.Names()
}

// NewWorker builds the official worker assignment runtime on sdk/egress.
func NewWorker(conn *natsx.Connection, id Identity, executor *Executor, sessionID string, maxConcurrency uint32) (*Worker, error) {
	worker, err := sdkegress.NewWorker(sdkegress.WorkerOptions{
		Conn:           conn,
		Identity:       sdkegress.Identity(id),
		Executor:       executor,
		BodyRefs:       bodyRefAdapter{executor: executor},
		Tunnels:        tunnelAdapter{executor: executor},
		SessionID:      sessionID,
		MaxConcurrency: maxConcurrency,
		SupportedModes: []strawpb.RequestMode{strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP, strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL},
	})
	if err != nil {
		return nil, fmt.Errorf("sdk new worker: %w", err)
	}

	return worker, nil
}
