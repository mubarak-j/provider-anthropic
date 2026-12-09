package config

import (
	"context"
	"strings"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/mubarak-j/provider-upjet-anthropic/apis/namespaced/agents/v1alpha1"
)

const (
	limited      = "limited"
	unrestricted = "unrestricted"
	custom       = "custom"
)

// withNetworking returns parameters with n at config.cloud.networking.
func withNetworking(n map[string]any) map[string]any {
	return map[string]any{"config": map[string]any{"cloud": map[string]any{"networking": n}}}
}

func TestCheckOneOf(t *testing.T) {
	networking := []oneOf{{parent: "config.cloud.networking", fields: []string{limited, unrestricted}}}
	tools := []oneOf{{parent: "tools", fields: []string{"agent_toolset_20260401", custom, "mcp_toolset"}}}
	empty := map[string]any{}
	cases := map[string]struct {
		groups  []oneOf
		params  map[string]any
		wantErr []string
	}{
		"Both": {
			groups:  networking,
			params:  withNetworking(map[string]any{limited: map[string]any{"allowed_hosts": []any{"a"}}, unrestricted: empty}),
			wantErr: []string{"config.cloud.networking", limited, unrestricted},
		},
		"EmptyObjectCounts": {
			groups:  networking,
			params:  withNetworking(map[string]any{limited: empty, unrestricted: empty}),
			wantErr: []string{limited, unrestricted},
		},
		"One":     {groups: networking, params: withNetworking(map[string]any{unrestricted: empty})},
		"None":    {groups: networking, params: map[string]any{"name": "x"}},
		"NilSkip": {groups: networking, params: withNetworking(map[string]any{limited: nil, unrestricted: empty})},
		"ListItemBoth": {
			groups:  tools,
			params:  map[string]any{"tools": []any{map[string]any{custom: empty}, map[string]any{custom: empty, "mcp_toolset": empty}}},
			wantErr: []string{"tools", custom, "mcpToolset"},
		},
		"ListItemsOneEach": {
			groups: tools,
			params: map[string]any{"tools": []any{map[string]any{custom: empty}, map[string]any{"mcp_toolset": empty}}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := checkOneOf(tc.params, tc.groups)
			if (err != nil) != (tc.wantErr != nil) {
				t.Fatalf("err = %v, want error with %v", err, tc.wantErr)
			}
			for _, w := range tc.wantErr {
				if !strings.Contains(err.Error(), w) {
					t.Fatalf("error %q does not contain %q", err, w)
				}
			}
		})
	}
}

func TestOnlyOneOfInitializer(t *testing.T) {
	r := GetProviderNamespaced().Resources["anthropic_beta_environment"]
	if len(r.InitializerFns) == 0 {
		t.Fatal("Environment has no initializer")
	}
	init := r.InitializerFns[len(r.InitializerFns)-1](nil)

	bad := &v1alpha1.Environment{}
	bad.Spec.ForProvider.Config = &v1alpha1.ConfigParameters{Cloud: &v1alpha1.CloudParameters{Networking: &v1alpha1.NetworkingParameters{
		Limited:      &v1alpha1.LimitedParameters{},
		Unrestricted: &v1alpha1.UnrestrictedParameters{},
	}}}
	if err := init.Initialize(context.Background(), bad); err == nil {
		t.Fatal("want an error for limited and unrestricted together")
	}

	// A bad spec must not block a delete.
	now := metav1.Now()
	bad.SetDeletionTimestamp(&now)
	if err := init.Initialize(context.Background(), bad); err != nil {
		t.Fatalf("deleted resource: got %v, want nil", err)
	}
}

// Every group must name fields that exist, so a schema rename fails here.
func TestOneOfGroupsExist(t *testing.T) {
	pc := GetProviderNamespaced()
	for name, groups := range oneOfGroups {
		r, ok := pc.Resources[name]
		if !ok {
			t.Fatalf("resource %s is not configured", name)
		}
		for _, g := range groups {
			for _, f := range g.fields {
				if ujconfig.GetSchema(r.TerraformResource, g.parent+"."+f) == nil {
					t.Errorf("%s: field %s.%s not found", name, g.parent, f)
				}
			}
		}
	}
}
