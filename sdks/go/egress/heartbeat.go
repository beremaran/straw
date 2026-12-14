package egress

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func unmarshalRuntimeConfigSnapshot(data []byte) (*strawpb.RuntimeConfigSnapshot, error) {
	var snapshot strawpb.RuntimeConfigSnapshot

	err := protojson.Unmarshal(data, &snapshot)
	if err != nil {
		return nil, fmt.Errorf("unmarshal runtime config snapshot: %w", err)
	}

	return &snapshot, nil
}

func marshalRuntimeConfigAck(workerID string, configVersion uint64) ([]byte, error) {
	return (protojson.MarshalOptions{UseProtoNames: true}).Marshal(&strawpb.RuntimeConfigAck{
		WorkerId: workerID, ConfigVersion: configVersion, AckStatus: strawpb.RuntimeConfigAckStatus_RUNTIME_CONFIG_ACK_STATUS_APPLIED,
	})
}

func runHeartbeatLoop(ctx context.Context, conn NATSConn, id Identity, sessionID string, caps Capabilities, worker AssignmentServer, heartbeatInterval time.Duration, ready *atomic.Bool) bool {
	sendHeartbeat := func(hbCtx context.Context, draining bool) error {
		active := worker.ActiveRequests()
		if controller, ok := worker.(runtimeController); ok {
			draining = draining || controller.Draining()
		}

		return Heartbeat(hbCtx, conn, HeartbeatArgs{
			Identity:          id,
			SessionID:         sessionID,
			Health:            strawpb.WorkerHealth_WORKER_HEALTH_READY,
			ActiveRequests:    active,
			AvailableCapacity: capacityFromConcurrency(active, caps.MaxConcurrency),
			MaxConcurrency:    caps.MaxConcurrency,
			Draining:          draining,
		})
	}

	if errors.Is(sendHeartbeat(ctx, false), errHeartbeatRejected) {
		return true
	}

	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			setReady(ready, false)

			_ = sendHeartbeat(context.WithoutCancel(ctx), true)

			return false
		case <-ticker.C:
			if errors.Is(sendHeartbeat(ctx, false), errHeartbeatRejected) {
				return true
			}
		}
	}
}
