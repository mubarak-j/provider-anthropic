package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestDeletionProtectionOff(t *testing.T) {
	r := &ujconfig.Resource{TerraformResource: &schema.Resource{Schema: map[string]*schema.Schema{deletionProtection: {}}}}
	DeletionProtectionOff()(r)

	unset := map[string]any{}
	if err := r.TerraformConfigurationInjector(map[string]any{}, unset); err != nil || unset[deletionProtection] != false {
		t.Fatalf("unset: got %v, %v; want false", unset[deletionProtection], err)
	}
	set := map[string]any{deletionProtection: true}
	if err := r.TerraformConfigurationInjector(map[string]any{"deletionProtection": true}, set); err != nil || set[deletionProtection] != true {
		t.Fatalf("set: got %v, %v; want true", set[deletionProtection], err)
	}
	// A value from spec.initProvider is only in the merged Terraform map.
	initOnly := map[string]any{deletionProtection: true}
	if err := r.TerraformConfigurationInjector(map[string]any{}, initOnly); err != nil || initOnly[deletionProtection] != true {
		t.Fatalf("initProvider: got %v, %v; want true", initOnly[deletionProtection], err)
	}

	none := &ujconfig.Resource{TerraformResource: &schema.Resource{Schema: map[string]*schema.Schema{}}}
	DeletionProtectionOff()(none)
	if none.TerraformConfigurationInjector != nil {
		t.Fatal("resource without deletion_protection got an injector")
	}
}
