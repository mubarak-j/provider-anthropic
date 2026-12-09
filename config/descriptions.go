package config

import (
	"fmt"
	"regexp"
	"strings"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/types/name"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	refused          = `Crossplane refuses the change with "diff contains fields that require resource replacement". To change it, delete the resource and create a new one.`
	writeOnlyVersion = "_wo_version"
	nestedSuffix     = "(see below for nested schema)"
)

// replaceNotes swaps the Terraform replace notes for the Crossplane behavior.
var replaceNotes = strings.NewReplacer(
	"Cannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
	"Immutable after create. "+refused,
	"Cannot be added or removed in place: configuring or removing it replaces (destroys and re-creates) the resource.",
	"You cannot add or remove it after create. "+refused,
)

// deletionProtectionDoc matches DeletionProtectionOff, which sends false when
// the spec leaves the field unset.
const deletionProtectionDoc = "If true, the provider refuses to delete the object. Defaults to false. Before you delete a protected resource, set this to false and wait for Synced to be true. To keep the object on delete, leave Delete out of managementPolicies."

// typePrefix matches the Terraform docs type label, such as "(String, Sensitive) ".
var typePrefix = regexp.MustCompile(`^\([^)]*\)\s*`)

// CrossplaneDescriptions gives each CRD field one clean description. Upjet joins
// the argument doc and the schema description, which hold the same text here,
// and cuts the argument doc up to its first "-". So each argument doc gets a
// leading "- " and loses its type label, and the schema description is cleared
// where an argument doc exists. Two Terraform notes are rewritten: Crossplane
// refuses a change to an immutable field instead of replacing the resource,
// and a *_wo_version field resends the value of a *WoSecretRef field.
func CrossplaneDescriptions() ujconfig.ResourceOption {
	return func(r *ujconfig.Resource) {
		var docs map[string]string
		if r.MetaResource != nil {
			docs = r.MetaResource.ArgumentDocs
		}
		for k, v := range docs {
			if strings.HasSuffix(k, writeOnlyVersion) {
				v = writeOnlyVersionDoc(k)
			}
			if k == deletionProtection {
				v = deletionProtectionDoc
			}
			v = strings.TrimSpace(strings.ReplaceAll(typePrefix.ReplaceAllString(v, ""), nestedSuffix, ""))
			if v == "" {
				delete(docs, k)
				continue
			}
			docs[k] = "- " + replaceNotes.Replace(v)
		}
		rewriteSchemaDescriptions(r.TerraformResource, docs)
	}
}

func writeOnlyVersionDoc(field string) string {
	secretRef := name.NewFromSnake(strings.TrimSuffix(field, "_version")).LowerCamelComputed + "SecretRef"
	return fmt.Sprintf("Change this number to send the current value of %s to the API. A change to the secret alone sends nothing. The number itself is not sent to the API.", secretRef)
}

func rewriteSchemaDescriptions(res *schema.Resource, docs map[string]string) {
	if res == nil {
		return
	}
	for k, s := range res.Schema {
		if _, ok := docs[k]; ok {
			s.Description = ""
		} else {
			s.Description = replaceNotes.Replace(s.Description)
		}
		if child, ok := s.Elem.(*schema.Resource); ok {
			rewriteSchemaDescriptions(child, docs)
		}
	}
}
