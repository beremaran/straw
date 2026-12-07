package egress

import (
	"strings"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

type enumProjection[E ~int32] struct {
	toREST   map[E]string
	fromREST map[string]E
}

func projectEnum[E ~int32](valueNames map[string]int32, prefix string) enumProjection[E] {
	projection := enumProjection[E]{
		toREST:   make(map[E]string, len(valueNames)),
		fromREST: make(map[string]E, len(valueNames)),
	}
	for name, number := range valueNames {
		suffix, ok := strings.CutPrefix(name, prefix)
		if !ok || suffix == "UNSPECIFIED" {
			continue
		}
		rest := strings.ToLower(suffix)
		projection.toREST[E(number)] = rest
		projection.fromREST[rest] = E(number)
	}

	return projection
}

var (
	ingressModeProjection  = projectEnum[strawpb.IngressMode](strawpb.IngressMode_value, "INGRESS_MODE_")
	executorTypeProjection = projectEnum[strawpb.ExecutorType](strawpb.ExecutorType_value, "EXECUTOR_TYPE_")
)

var IngressModeREST = ingressModeProjection.toREST

var IngressModeFromREST = ingressModeProjection.fromREST

var ExecutorTypeREST = executorTypeProjection.toREST

var ExecutorTypeFromREST = executorTypeProjection.fromREST
