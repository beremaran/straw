package egress

import (
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestIngressModeProjectionIsExhaustive(t *testing.T) {
	t.Parallel()
	seen := make(map[string]strawpb.IngressMode)
	for name, number := range strawpb.IngressMode_value {
		mode := strawpb.IngressMode(number)
		rest, ok := IngressModeREST[mode]
		if name == "INGRESS_MODE_UNSPECIFIED" {
			if ok {
				t.Fatalf("UNSPECIFIED projects to %q, want no projection", rest)
			}

			continue
		}
		if !ok || rest == "" {
			t.Fatalf("%s has no REST projection", name)
		}
		if prev, dup := seen[rest]; dup {
			t.Fatalf("REST string %q projects both %v and %v", rest, prev, mode)
		}
		seen[rest] = mode
		back, ok := IngressModeFromREST[rest]
		if !ok || back != mode {
			t.Fatalf("%s -> %q does not round-trip (got %v, %v)", name, rest, back, ok)
		}
	}
}

func TestIngressModeProjectionPinsCurrentVocabulary(t *testing.T) {
	t.Parallel()
	vocabulary := map[string]strawpb.IngressMode{
		"rest":       strawpb.IngressMode_INGRESS_MODE_REST,
		"http_proxy": strawpb.IngressMode_INGRESS_MODE_HTTP_PROXY,
		"connect":    strawpb.IngressMode_INGRESS_MODE_CONNECT,
	}
	for rest, want := range vocabulary {
		if got, ok := IngressModeFromREST[rest]; !ok || got != want {
			t.Fatalf("IngressModeFromREST[%q] = %v, %v; want %v", rest, got, ok, want)
		}
	}
	if len(IngressModeREST) != len(vocabulary) {
		t.Fatalf("projection has %d entries, want %d: %v", len(IngressModeREST), len(vocabulary), IngressModeREST)
	}
}

func TestExecutorTypeProjectionIsExhaustive(t *testing.T) {
	t.Parallel()
	seen := make(map[string]strawpb.ExecutorType)
	for name, number := range strawpb.ExecutorType_value {
		executor := strawpb.ExecutorType(number)
		rest, ok := ExecutorTypeREST[executor]
		if name == "EXECUTOR_TYPE_UNSPECIFIED" {
			if ok {
				t.Fatalf("UNSPECIFIED projects to %q, want no projection", rest)
			}

			continue
		}
		if !ok || rest == "" {
			t.Fatalf("%s has no REST projection", name)
		}
		if prev, dup := seen[rest]; dup {
			t.Fatalf("REST string %q projects both %v and %v", rest, prev, executor)
		}
		seen[rest] = executor
		back, ok := ExecutorTypeFromREST[rest]
		if !ok || back != executor {
			t.Fatalf("%s -> %q does not round-trip (got %v, %v)", name, rest, back, ok)
		}
	}
}

func TestExecutorTypeProjectionPinsCurrentVocabulary(t *testing.T) {
	t.Parallel()
	const rest = "egress"
	if got, ok := ExecutorTypeFromREST[rest]; !ok || got != strawpb.ExecutorType_EXECUTOR_TYPE_EGRESS {
		t.Fatalf("ExecutorTypeFromREST[%q] = %v, %v; want EXECUTOR_TYPE_EGRESS", rest, got, ok)
	}
	if len(ExecutorTypeREST) != 1 {
		t.Fatalf("projection has %d entries, want 1: %v", len(ExecutorTypeREST), ExecutorTypeREST)
	}
}
