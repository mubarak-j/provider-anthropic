package config

import (
	"slices"
	"testing"
)

func TestSkipLateInitOfChoiceParents(t *testing.T) {
	pc := GetProviderNamespaced()
	cases := map[string][]string{
		"anthropic_beta_environment":      {"config", "config.cloud.networking"},
		"anthropic_beta_vault_credential": {"auth.environment_variable.networking", "auth.mcp_oauth.refresh.token_endpoint_auth"},
		"anthropic_beta_vault":            nil,
	}
	for name, want := range cases {
		if got := pc.Resources[name].LateInitializer.IgnoredFields; !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
	agent := pc.Resources["anthropic_beta_agent"].LateInitializer.IgnoredFields
	for _, want := range []string{
		"execution_identity",
		"multiagent.multiagent_20261001.advisor",
		"multiagent.multiagent_20261001.subagents",
		"multiagent.multiagent_20261001.workflows",
	} {
		if !slices.Contains(agent, want) {
			t.Errorf("agent: %v does not contain %s", agent, want)
		}
	}
	if slices.Contains(agent, "model") || slices.Contains(agent, "tools") {
		t.Errorf("agent: %v skips a field with no empty object", agent)
	}
}
