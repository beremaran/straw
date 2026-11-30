package proxytemplate

import (
	"errors"
	"strings"
	"testing"
)

func TestParseAcceptsAllowedTemplates(t *testing.T) {
	t.Parallel()

	for name, raw := range map[string]string{
		"empty":            "",
		"staticText":       "static-credential",
		"fieldAccess":      "{{.Username}}",
		"dotOnly":          "{{.}}",
		"lower":            "{{.Username | lower}}",
		"upper":            "{{.Password | upper}}",
		"chainedFunctions": "{{.Region | lower | upper}}",
		"literalArgument":  `{{"AbC" | lower}}`,
		"variableReuse":    "{{$x := .Username}}{{ $x | upper }}",
		"fieldChain":       "{{.User.Name | lower}}",
		"ifElse":           "{{if .Flag}}a{{else}}b{{end}}",
		// break and continue are control keywords, not functions: the parser
		// emits Break/Continue nodes that pass the allowlist default case.
		"breakInRange":    "{{range .Items}}{{break}}{{end}}",
		"continueInRange": "{{range .Items}}{{continue}}{{end}}",
		"rangeWithVars":   "{{range $i, $v := .Items}}{{ $v }}{{end}}",
		"withElse":        "{{with .Optional}}yes{{else}}no{{end}}",
		"nestedBranches":  "{{if .A}}{{if .B}}in{{else}}mid{{end}}{{else}}out{{end}}",
		"definedTemplate": `{{define "part"}}{{. | lower}}{{end}}{{template "part" .Segment}}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := Parse("test", raw); err != nil {
				t.Fatalf("Parse(%q) error = %v, want nil", raw, err)
			}
		})
	}
}

func TestParseRejectsUnsupportedFunctions(t *testing.T) {
	t.Parallel()

	for name, raw := range map[string]string{
		"print":           `{{print "x"}}`,
		"printf":          `{{printf "%s" .Username}}`,
		"len":             "{{len .Items}}",
		"index":           "{{index .Items 0}}",
		"and":             "{{and .A .B}}",
		"ifPipe":          "{{if len .A}}x{{end}}",
		"rangePipe":       "{{range print .Items}}x{{end}}",
		"withPipe":        "{{with print .A}}x{{end}}",
		"elseBranch":      `{{if .A}}ok{{else}}{{printf "x"}}{{end}}`,
		"definedTemplate": `{{define "part"}}{{print .}}{{end}}ok`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse("test", raw)
			if !errors.Is(err, ErrUnsupportedFunction) {
				t.Fatalf("Parse(%q) error = %v, want ErrUnsupportedFunction", raw, err)
			}
		})
	}
}

func TestParseReportsSyntaxErrors(t *testing.T) {
	t.Parallel()

	for name, raw := range map[string]string{
		"unbalancedAction": "{{.Username",
		"loneEnd":          "{{end}}",
		"bareOpen":         "{{",
		// The standard parser rejects unknown function identifiers at parse
		// time; the allowlist never sees them.
		"unknownFunction": `{{nosuchfn "x"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Parse("test", raw)
			if err == nil {
				t.Fatalf("Parse(%q) error = nil, want syntax error", raw)
			}
			if errors.Is(err, ErrUnsupportedFunction) {
				t.Fatalf("Parse(%q) error = %v, want a syntax error, not ErrUnsupportedFunction", raw, err)
			}
			if !strings.Contains(err.Error(), "parse proxy template") {
				t.Fatalf("Parse(%q) error = %q, want it wrapped with the parse prefix", raw, err)
			}
		})
	}
}

func TestExecuteRendersAllowedFunctions(t *testing.T) {
	t.Parallel()

	parsed, err := Parse("test", "{{.User}}:{{.Password | upper}}")
	if err != nil {
		t.Fatalf("Parse error = %v", err)
	}

	var rendered strings.Builder
	err = parsed.Execute(&rendered, map[string]string{"User": "alice", "Password": "secret"})
	if err != nil {
		t.Fatalf("Execute error = %v", err)
	}
	if got := rendered.String(); got != "alice:SECRET" {
		t.Fatalf("rendered credential = %q, want %q", got, "alice:SECRET")
	}
}

func TestExecuteFailsOnMissingKey(t *testing.T) {
	t.Parallel()

	parsed, err := Parse("test", "{{.Username}}")
	if err != nil {
		t.Fatalf("Parse error = %v, want parse to succeed for a plain field access", err)
	}

	var rendered strings.Builder
	err = parsed.Execute(&rendered, map[string]string{})
	if err == nil {
		t.Fatal("Execute with a missing key succeeded, want the missingkey=error failure")
	}
	if !strings.Contains(err.Error(), `no entry for key "Username"`) {
		t.Fatalf("Execute error = %q, want a missing-key error", err)
	}
}
