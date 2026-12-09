package config

import (
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

const deletionProtection = "deletion_protection"

// DeletionProtectionOff sets deletion_protection to false when a managed
// resource does not set it. The Terraform provider defaults it to true, which
// makes every delete fail. To keep the external object, leave Delete out of
// managementPolicies.
func DeletionProtectionOff() ujconfig.ResourceOption {
	return func(r *ujconfig.Resource) {
		if _, ok := r.TerraformResource.Schema[deletionProtection]; !ok {
			return
		}
		r.TerraformConfigurationInjector = func(jsonMap map[string]any, tfMap map[string]any) error {
			if _, ok := jsonMap["deletionProtection"]; !ok {
				tfMap[deletionProtection] = false
			}
			return nil
		}
	}
}
