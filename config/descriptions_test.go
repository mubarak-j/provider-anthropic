package config

import (
	"strings"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

func TestCrossplaneDescriptions(t *testing.T) {
	r := GetProviderNamespaced().Resources["anthropic_beta_vault_credential"]
	desc := func(p string) string { return ujconfig.GetSchema(r.TerraformResource, p).Description }
	for _, p := range []string{vaultIDParam, "auth.static_bearer.mcp_server_url"} {
		if d := desc(p); !strings.Contains(d, "Crossplane refuses the change") || strings.Contains(d, "re-creates") {
			t.Errorf("%s: %q does not describe the Crossplane behavior", p, d)
		}
	}
	// refresh is an object with no schema description, so its argument doc stays.
	if d := r.MetaResource.ArgumentDocs["refresh"]; !strings.HasPrefix(d, "- ") || !strings.Contains(d, "Crossplane refuses the change") {
		t.Errorf("refresh: %q", d)
	}
	if d := desc("auth.static_bearer.token_wo_version"); !strings.Contains(d, "tokenWoSecretRef") || strings.Contains(d, "Terraform") {
		t.Errorf("token_wo_version: %q", d)
	}
	if d := desc("auth.environment_variable.networking.limited.allowed_hosts"); !strings.Contains(d, "IPv4") {
		t.Errorf("allowed_hosts lost its own description: %q", d)
	}
	for k, d := range r.MetaResource.ArgumentDocs {
		if !strings.HasPrefix(d, "- ") || strings.Contains(d, "(String") || strings.Contains(d, nestedSuffix) {
			t.Errorf("%s: %q is not clean", k, d)
		}
	}
	env := GetProviderNamespaced().Resources["anthropic_beta_environment"]
	if d := env.TerraformResource.Schema["deletion_protection"].Description; !strings.Contains(d, "Defaults to false") {
		t.Errorf("deletion_protection: %q", d)
	}
}

// A leaf name used by fields with different descriptions, such as id or name,
// must not give one field the text of another.
func TestSharedLeafNamesKeepOwnDescription(t *testing.T) {
	r := GetProviderNamespaced().Resources["anthropic_beta_agent"]
	for _, p := range []string{"model.id", "tools.custom.name", "tools.custom.description", "skills.custom.version"} {
		leaf := p[strings.LastIndex(p, ".")+1:]
		if _, ok := r.MetaResource.ArgumentDocs[leaf]; ok {
			t.Errorf("%s: shared leaf %q must not have an argument doc", p, leaf)
		}
		if d := ujconfig.GetSchema(r.TerraformResource, p).Description; d == "" {
			t.Errorf("%s: empty description", p)
		}
	}
}

func TestRewriteNotes(t *testing.T) {
	cases := map[string]struct {
		in, want string
	}{
		"Changing": {
			in:   "URL.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
			want: "URL.\nImmutable after create. " + refused,
		},
		"ConfiguringADifferentValue": {
			in:   "Name.\nCannot be updated in place: configuring a different value replaces (destroys and re-creates) the resource.",
			want: "Name.\nImmutable after create. " + refused,
		},
		"AddOrRemove": {
			in:   "Refresh.\nCannot be added or removed in place: configuring or removing it replaces (destroys and re-creates) the resource.",
			want: "Refresh.\nYou cannot add or remove it after create. " + refused,
		},
		"AlreadySaysImmutable": {
			in:   "Name of the environment variable. Immutable after create.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
			want: "Name of the environment variable. Immutable after create.\n" + refused,
		},
		"NoNote": {in: "Plain text.", want: "Plain text."},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := rewriteNotes(tc.in); got != tc.want {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestSecretNameSaysImmutableOnce(t *testing.T) {
	r := GetProviderNamespaced().Resources["anthropic_beta_vault_credential"]
	d := ujconfig.GetSchema(r.TerraformResource, "auth.environment_variable.secret_name").Description
	if n := strings.Count(d, "Immutable after create"); n != 1 {
		t.Fatalf("%q says it %d times", d, n)
	}
}
