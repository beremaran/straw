package control

import (
	"sort"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/config"
	"github.com/beremaran/straw/server/internal/receipt"
)

type dispatchResult struct {
	status                     uint32
	headers                    []*strawpb.Header
	body                       []byte
	size                       uint64
	egressMs                   int64
	selectedFingerprintProfile string
	executedFingerprintProfile string
	responseUpload             *receipt.ResponseUpload
	responseReceiptID          string
	responseReceiptSHA256      string
}

type cachedSnapshot struct {
	config              config.Snapshot
	poolPolicies        map[string]config.ExecutorPool
	destinationPolicy   compiledDestinationPolicy
	injectionOperations []strawpb.InjectionOperation
}

func prepareCachedSnapshot(snapshot config.Snapshot) (*cachedSnapshot, error) {
	cloned := snapshot.Clone()
	pools := make(map[string]config.ExecutorPool, len(cloned.ExecutorPools))
	for _, pool := range cloned.ExecutorPools {
		pools[pool.ID] = pool
	}

	destinationPolicy, err := compileDestinationRules(cloned.DestinationRules)
	if err != nil {
		return nil, err
	}

	return &cachedSnapshot{
		config:              cloned,
		poolPolicies:        pools,
		destinationPolicy:   destinationPolicy,
		injectionOperations: prepareCachedInjectionOperations(cloned.InjectionPolicies),
	}, nil
}

func prepareCachedInjectionOperations(policies []config.InjectionPolicy) []strawpb.InjectionOperation {
	sorted := append([]config.InjectionPolicy(nil), policies...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })

	var operations []strawpb.InjectionOperation

	for _, policy := range sorted {
		if !policy.Enabled {
			continue
		}

		for _, operation := range policy.Operations {
			operations = append(operations, strawpb.InjectionOperation{
				Op:         injectionOperationType(operation.Op),
				HeaderName: operation.HeaderName,
				Value:      operation.PreparedValue(),
			})
		}
	}

	return operations
}
