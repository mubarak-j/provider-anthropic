package config

import (
	"strings"
	"testing"
)

func TestCrossplaneDescriptions(t *testing.T) {
	r := GetProviderNamespaced().Resources["anthropic_beta_vault_credential"]
	docs := r.MetaResource.ArgumentDocs
	for _, k := range []string{"vault_id", "mcp_server_url", "refresh"} {
		if d := docs[k]; !strings.Contains(d, "Crossplane refuses the change") || strings.Contains(d, "re-creates") {
			t.Errorf("%s: %q does not describe the Crossplane behavior", k, d)
		}
	}
	if d := docs["token_wo_version"]; !strings.Contains(d, "tokenWoSecretRef") || strings.Contains(d, "Terraform") {
		t.Errorf("token_wo_version: %q", d)
	}
	for k, d := range docs {
		if !strings.HasPrefix(d, "- ") || strings.Contains(d, "(String") || strings.Contains(d, nestedSuffix) {
			t.Errorf("%s: %q is not clean", k, d)
		}
	}
	if d := r.TerraformResource.Schema["vault_id"].Description; d != "" {
		t.Errorf("vault_id schema description %q must be empty, so the text appears once", d)
	}

	if d := docs["deletion_protection"]; d != "" {
		t.Errorf("vault credential has no deletion_protection, got %q", d)
	}
	env := GetProviderNamespaced().Resources["anthropic_beta_environment"].MetaResource.ArgumentDocs["deletion_protection"]
	if !strings.Contains(env, "Defaults to false") || strings.Contains(env, "Defaults to true") {
		t.Errorf("deletion_protection: %q", env)
	}
}
