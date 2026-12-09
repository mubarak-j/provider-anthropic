package agents

import (
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

const shortGroup = "agents"

// Configure configures the Claude Managed Agents resources.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("anthropic_beta_vault", func(r *ujconfig.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "Vault"
	})
	p.AddResourceConfigurator("anthropic_beta_environment", func(r *ujconfig.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "Environment"
	})
	p.AddResourceConfigurator("anthropic_beta_vault_credential", func(r *ujconfig.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "VaultCredential"
		r.References["vault_id"] = ujconfig.Reference{TerraformName: "anthropic_beta_vault"}
		plain(r, "auth.static_bearer.mcp_server_url", "auth.mcp_oauth.mcp_server_url", "auth.mcp_oauth.refresh.token_endpoint")
	})
	p.AddResourceConfigurator("anthropic_beta_agent", func(r *ujconfig.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "Agent"
		plain(r, "mcp_servers.url.url")
	})
}

// plain clears Sensitive on URL fields that the schema marks sensitive, so they
// stay plain strings and do not become secret references in the CRD.
func plain(r *ujconfig.Resource, fieldpaths ...string) {
	for _, p := range fieldpaths {
		ujconfig.GetSchema(r.TerraformResource, p).Sensitive = false
	}
}
