package config

import (
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// ExternalNameConfigs contains all external name configurations for this
// provider.
var ExternalNameConfigs = map[string]config.ExternalName{
	// The API assigns the ID. Import: <vault_id>
	"anthropic_beta_vault": fromProvider("vault_id"),
}

// fromProvider is config.IdentifierFromProvider for a resource whose API
// assigns the ID. Before the resource exists, Upjet reads it with an empty ID,
// and the Anthropic SDK refuses with "missing required <idParam> parameter"
// instead of reporting not found. fromProvider treats that error as not found.
func fromProvider(idParam string) config.ExternalName {
	e := config.IdentifierFromProvider
	e.IsNotFoundDiagnosticFn = missingID(idParam)
	return e
}

func missingID(idParam string) func([]*tfprotov6.Diagnostic) bool {
	want := "missing required " + idParam + " parameter"
	return func(diags []*tfprotov6.Diagnostic) bool {
		for _, d := range diags {
			if d.Severity == tfprotov6.DiagnosticSeverityError && strings.Contains(d.Summary+" "+d.Detail, want) {
				return true
			}
		}
		return false
	}
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs and sets the version of those resources to v1beta1
// assuming they will be tested.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}
