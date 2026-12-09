package config

import (
	"context"
	"strings"

	"github.com/pkg/errors"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// ExternalNameConfigs contains all external name configurations for this
// provider.
var ExternalNameConfigs = map[string]config.ExternalName{
	// The API assigns the ID. Import: <vault_id>
	"anthropic_beta_vault": fromProvider("vault_id"),
	// The API assigns the ID. Import: <environment_id>
	"anthropic_beta_environment": fromProvider("environment_id"),
	// The API assigns the ID. Import: <vault_id>/<credential_id>
	"anthropic_beta_vault_credential": vaultCredentialExternalName(),
	// The API assigns the ID. Import: <agent_id>
	"anthropic_beta_agent": fromProvider("agent_id"),
}

const vaultCredentialFormat = "<vault_id>/<credential_id>"

// vaultCredentialExternalName matches the Terraform import format
// <vault_id>/<credential_id>. The Terraform state id holds only the credential
// ID, so GetIDFn drops the vault ID.
func vaultCredentialExternalName() config.ExternalName {
	e := fromProvider("credential_id")
	e.GetIDFn = func(_ context.Context, externalName string, _ map[string]any, _ map[string]any) (string, error) {
		if externalName == "" {
			return "", nil
		}
		vault, id, ok := strings.Cut(externalName, "/")
		if !ok || vault == "" || id == "" {
			return "", errors.Errorf("external name %q must have the format %s", externalName, vaultCredentialFormat)
		}
		return id, nil
	}
	// An imported credential needs only the external name: fill vault_id from it
	// when the spec leaves vault_id empty.
	e.SetIdentifierArgumentFn = func(base map[string]any, externalName string) {
		if v, _ := base["vault_id"].(string); v != "" {
			return
		}
		if vault, _, ok := strings.Cut(externalName, "/"); ok && vault != "" {
			base["vault_id"] = vault
		}
	}
	e.GetExternalNameFn = func(tfstate map[string]any) (string, error) {
		vault, _ := tfstate["vault_id"].(string)
		id, _ := tfstate["id"].(string)
		if vault == "" || id == "" {
			return "", errors.Errorf("state must hold vault_id and id to build %s", vaultCredentialFormat)
		}
		return vault + "/" + id, nil
	}
	return e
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
