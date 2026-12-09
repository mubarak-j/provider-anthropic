package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// The schema marks these URL fields sensitive, which would make them secret
// references in the CRD. They hold URLs, not secrets.
func TestURLFieldsArePlain(t *testing.T) {
	pc := GetProviderNamespaced()
	fields := map[string][]string{
		"anthropic_beta_vault_credential": {
			"auth.static_bearer.mcp_server_url",
			"auth.mcp_oauth.mcp_server_url",
			"auth.mcp_oauth.refresh.token_endpoint",
		},
		"anthropic_beta_agent": {"mcp_servers.url.url"},
	}
	for name, paths := range fields {
		r, ok := pc.Resources[name]
		if !ok {
			t.Fatalf("resource %s is not configured", name)
		}
		for _, p := range paths {
			s := ujconfig.GetSchema(r.TerraformResource, p)
			if s == nil {
				t.Fatalf("%s: field %s not found", name, p)
			}
			if s.Sensitive {
				t.Errorf("%s: field %s is sensitive", name, p)
			}
		}
	}
}
