package config

import (
	"context"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	ujresource "github.com/crossplane/upjet/v2/pkg/resource"
	"github.com/crossplane/upjet/v2/pkg/types/name"
	"github.com/pkg/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// oneOf is a group of sibling fields under parent, of which a configuration
// can set only one. If parent is a list, the rule applies to each item.
type oneOf struct {
	parent string
	fields []string
}

// oneOfGroups copies the ExactlyOneOf validators of the Terraform provider.
// Upjet never calls ValidateResourceConfig, so without this check the API keeps
// one field, drops the others, and the provider updates on every reconcile.
var oneOfGroups = map[string][]oneOf{
	"anthropic_beta_environment": {
		{parent: "config", fields: []string{"cloud", "self_hosted"}},
		{parent: "config.cloud.networking", fields: []string{"limited", "unrestricted"}},
	},
	"anthropic_beta_vault_credential": {
		{parent: "auth", fields: []string{"environment_variable", "mcp_oauth", "static_bearer"}},
		{parent: "auth.mcp_oauth.refresh.token_endpoint_auth", fields: []string{"client_secret_basic", "client_secret_post", "none"}},
		{parent: "auth.environment_variable.networking", fields: []string{"limited", "unrestricted"}},
	},
	"anthropic_beta_agent": {
		{parent: "execution_identity", fields: []string{"aws_role", "service_account"}},
		{parent: "multiagent", fields: []string{"coordinator", "multiagent_20261001"}},
		{parent: "multiagent.coordinator.agents", fields: []string{"advisor", "agent", "self"}},
		{parent: "multiagent.multiagent_20261001.advisor", fields: []string{"disabled", "enabled"}},
		{parent: "multiagent.multiagent_20261001.subagents", fields: []string{"disabled", "enabled"}},
		{parent: "multiagent.multiagent_20261001.subagents.enabled.predefined_agents", fields: []string{"agent", "self"}},
		{parent: "multiagent.multiagent_20261001.workflows", fields: []string{"disabled", "enabled"}},
		{parent: "multiagent.multiagent_20261001.workflows.enabled.predefined_agents", fields: []string{"agent", "self"}},
		{parent: "skills", fields: []string{"anthropic", "custom"}},
		{parent: "tools", fields: []string{"agent_toolset_20260401", "custom", "mcp_toolset"}},
		{parent: "tools.agent_toolset_20260401.configs", fields: []string{"bash", "edit", "glob", "grep", "read", "web_fetch", "web_search", "write"}},
		{parent: "tools.agent_toolset_20260401.configs.web_fetch.url_sources.client_tool_results", fields: []string{"all", "except", "none", "only"}},
		{parent: "tools.agent_toolset_20260401.configs.web_fetch.url_sources.server_tool_results", fields: []string{"all", "except", "none", "only"}},
	},
}

// OnlyOneOf adds an initializer that refuses a spec that sets more than one
// field of a group in oneOfGroups. The error shows in the Synced condition and
// no API call is made. A resource that is being deleted is not checked, so a
// bad spec never blocks its delete.
func OnlyOneOf() ujconfig.ResourceOption {
	return func(r *ujconfig.Resource) {
		groups, ok := oneOfGroups[r.Name]
		if !ok {
			return
		}
		r.InitializerFns = append(r.InitializerFns, func(client.Client) managed.Initializer {
			return managed.InitializerFn(func(_ context.Context, mg xpresource.Managed) error {
				tr, ok := mg.(ujresource.Terraformed)
				if !ok || meta.WasDeleted(mg) {
					return nil
				}
				params, err := tr.GetMergedParameters(true)
				if err != nil {
					return err
				}
				return checkOneOf(params, groups)
			})
		})
	}
}

func checkOneOf(params map[string]any, groups []oneOf) error {
	for _, g := range groups {
		for _, obj := range objectsAt(params, strings.Split(g.parent, ".")) {
			var set []string
			for _, f := range g.fields {
				if obj[f] != nil {
					set = append(set, name.NewFromSnake(f).LowerCamelComputed)
				}
			}
			if len(set) > 1 {
				return errors.Errorf("%s: set only one of %s", camelPath(g.parent), strings.Join(set, ", "))
			}
		}
	}
	return nil
}

// objectsAt returns every object at path, and steps into each list item.
func objectsAt(v any, path []string) []map[string]any {
	switch t := v.(type) {
	case []any:
		out := make([]map[string]any, 0, len(t))
		for _, item := range t {
			out = append(out, objectsAt(item, path)...)
		}
		return out
	case map[string]any:
		if len(path) == 0 {
			return []map[string]any{t}
		}
		return objectsAt(t[path[0]], path[1:])
	}
	return nil
}

func camelPath(p string) string {
	parts := strings.Split(p, ".")
	for i, s := range parts {
		parts[i] = name.NewFromSnake(s).LowerCamelComputed
	}
	return strings.Join(parts, ".")
}
