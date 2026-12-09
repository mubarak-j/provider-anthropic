package clients

import (
	"context"
	"encoding/json"

	"github.com/anthropics/terraform-provider-anthropic/xpprovider"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/upjet/v2/pkg/terraform"

	namespacedv1beta1 "github.com/mubarak-j/provider-upjet-anthropic/apis/namespaced/v1beta1"
)

const (
	// error messages
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot unmarshal anthropic credentials as JSON"
)

// Keys of the credentials secret.
const (
	keyAPIKey         = "api_key"
	keyOrganizationID = "organization_id"
	keyWorkspaceID    = "workspace_id"
)

// credentialKeys are the keys of the credentials secret that the provider
// passes to the Terraform provider configuration. organization_id is the
// organization UUID, or "unchecked" to skip the organization check.
// workspace_id is a guard, not a header: it requires a key scoped to that
// workspace and refuses an organization-level key.
var credentialKeys = []string{keyAPIKey, keyOrganizationID, keyWorkspaceID}

// requiredCredentialKeys must be set. Without api_key, the Terraform provider
// falls back to credentials in the provider pod environment.
var requiredCredentialKeys = []string{keyAPIKey, keyOrganizationID}

// terraformConfiguration returns the Terraform provider configuration for the
// given credentials. It passes only the keys that the secret sets, so the
// Terraform provider can apply its own defaults.
func terraformConfiguration(creds map[string]string) (map[string]any, error) {
	for _, k := range requiredCredentialKeys {
		if creds[k] == "" {
			return nil, errors.Errorf("credentials must set %q", k)
		}
	}
	cfg := map[string]any{}
	for _, k := range credentialKeys {
		if v := creds[k]; v != "" {
			cfg[k] = v
		}
	}
	return cfg, nil
}

// TerraformSetupBuilder builds Terraform a terraform.SetupFn function which
// returns Terraform provider setup configuration
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: providerVersion,
			},
		}

		pcSpec, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, "cannot resolve provider config")
		}

		data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}
		creds := map[string]string{}
		if err := json.Unmarshal(data, &creds); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}

		if ps.Configuration, err = terraformConfiguration(creds); err != nil {
			return ps, err
		}
		// A new provider for each connection keeps the credentials of
		// different provider configurations apart. Its Configure call checks
		// the organization with one or two API requests, unless
		// organization_id is "unchecked".
		ps.FrameworkProvider = xpprovider.GetProvider(providerVersion)
		return ps, nil
	}
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	switch managed := mg.(type) {
	case resource.ModernManaged:
		return resolveModern(ctx, crClient, managed)
	default:
		return nil, errors.New("resource is not a managed resource")
	}
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		// This indicates a programming error, types are not properly generated
		return nil, errors.New(" is not an Object")
	}

	// Namespace will be ignored if the PC is a cluster-scoped type
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: mg.GetNamespace()}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	pcu := &namespacedv1beta1.ProviderConfigUsage{}
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
		if pcSpec.Credentials.SecretRef != nil {
			pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
		}
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, errors.New("unknown provider config type")
	}
	t := resource.NewProviderConfigUsageTracker(crClient, pcu)
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
