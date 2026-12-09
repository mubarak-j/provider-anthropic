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
}
