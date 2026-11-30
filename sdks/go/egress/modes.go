package egress

import (
	"strings"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

// enumProjection is a bidirectional mapping between the values of a generated proto enum and their REST string
// form.
type enumProjection[E ~int32] struct {
	toREST   map[E]string
	fromREST map[string]E
}

// projectEnum derives the REST string projection for a generated proto enum from its value-name map: every name
// carrying the given prefix projects to its lowercased suffix, and UNSPECIFIED is excluded. The generated map is
// the single source of truth, so adding an enum value in straw.proto extends both directions of the projection
// without touching any consumer.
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

// IngressModeREST maps every specified IngressMode to its REST string form.
var IngressModeREST = ingressModeProjection.toREST

// IngressModeFromREST maps REST strings back to their IngressMode value.
var IngressModeFromREST = ingressModeProjection.fromREST

// ExecutorTypeREST maps every specified ExecutorType to its REST string form.
var ExecutorTypeREST = executorTypeProjection.toREST

// ExecutorTypeFromREST maps REST strings back to their ExecutorType value.
var ExecutorTypeFromREST = executorTypeProjection.fromREST
