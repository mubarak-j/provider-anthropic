package config

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestMissingID(t *testing.T) {
	notFound := missingID("vault_id")
	diag := func(sev tfprotov6.DiagnosticSeverity, detail string) []*tfprotov6.Diagnostic {
		return []*tfprotov6.Diagnostic{{Severity: sev, Summary: "Request to the Anthropic API failed", Detail: detail}}
	}
	cases := map[string]struct {
		diags []*tfprotov6.Diagnostic
		want  bool
	}{
		"MissingID":      {diags: diag(tfprotov6.DiagnosticSeverityError, "missing required vault_id parameter"), want: true},
		"OtherParameter": {diags: diag(tfprotov6.DiagnosticSeverityError, "missing required agent_id parameter")},
		"OtherError":     {diags: diag(tfprotov6.DiagnosticSeverityError, "401 Unauthorized")},
		"Warning":        {diags: diag(tfprotov6.DiagnosticSeverityWarning, "missing required vault_id parameter")},
		"None":           {},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := notFound(tc.diags); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
