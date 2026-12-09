package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	"github.com/anthropics/terraform-provider-anthropic/xpprovider"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"

	agentsCluster "github.com/mubarak-j/provider-anthropic/config/cluster/agents"
	agentsNamespaced "github.com/mubarak-j/provider-anthropic/config/namespaced/agents"
)

const (
	resourcePrefix = "anthropic"
	modulePath     = "github.com/mubarak-j/provider-anthropic"

	// TerraformProviderVersion must match TERRAFORM_PROVIDER_VERSION in the Makefile.
	TerraformProviderVersion = "0.1.0"
)

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

// GetProvider returns provider configuration
func GetProvider() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup("anthropic.crossplane.io"),
		// The Anthropic provider uses only the Plugin Framework, so no resource uses the SDK v2 or CLI mode.
		ujconfig.WithIncludeList([]string{}),
		ujconfig.WithTerraformPluginFrameworkIncludeList(ExternalNameConfigured()),
		ujconfig.WithTerraformPluginFrameworkProvider(xpprovider.GetProvider(TerraformProviderVersion)),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
			DeletionProtectionOff(),
		))

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		agentsCluster.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}

// GetProviderNamespaced returns the namespaced provider configuration
func GetProviderNamespaced() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup("anthropic.m.crossplane.io"),
		// The Anthropic provider uses only the Plugin Framework, so no resource uses the SDK v2 or CLI mode.
		ujconfig.WithIncludeList([]string{}),
		ujconfig.WithTerraformPluginFrameworkIncludeList(ExternalNameConfigured()),
		ujconfig.WithTerraformPluginFrameworkProvider(xpprovider.GetProvider(TerraformProviderVersion)),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
			DeletionProtectionOff(),
		),
		ujconfig.WithExampleManifestConfiguration(ujconfig.ExampleManifestConfiguration{
			ManagedResourceNamespace: "crossplane-system",
		}))

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		agentsNamespaced.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}
