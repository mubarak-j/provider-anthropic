package config

import (
	"sort"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// SkipLateInitOfChoiceParents skips late-initialization of every object that
// holds an empty object, such as config.cloud.networking with unrestricted {}.
// Upjet's late-initializer drops pointers to empty structs, so it would copy
// the parent with no choice selected, and the spec would never match the API.
// Remove this option if Upjet stops dropping them (crossplane/upjet#497).
func SkipLateInitOfChoiceParents() ujconfig.ResourceOption {
	return func(r *ujconfig.Resource) {
		parents := map[string]bool{}
		choiceParents(r.TerraformResource, "", parents)
		for p := range parents {
			r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, p)
		}
		sort.Strings(r.LateInitializer.IgnoredFields)
	}
}

func choiceParents(res *schema.Resource, path string, out map[string]bool) {
	if res == nil {
		return
	}
	for name, s := range res.Schema {
		child, ok := s.Elem.(*schema.Resource)
		if !ok {
			continue
		}
		if len(child.Schema) == 0 && path != "" {
			out[path] = true
		}
		p := name
		if path != "" {
			p = path + "." + name
		}
		choiceParents(child, p, out)
	}
}
