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
	})
	p.AddResourceConfigurator("anthropic_beta_agent", func(r *ujconfig.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "Agent"
	})
}
