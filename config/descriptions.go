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

// terraformReplaceNote matches each wording of the Terraform note on a field
// that forces replacement, such as "Cannot be updated in place: changing it
// replaces (destroys and re-creates) the resource."
var terraformReplaceNote = regexp.MustCompile(`Cannot [^.]*? in place: [^.]*?replaces \(destroys and re-creates\) the resource\.`)

const immutable = "Immutable after create."

// rewriteNotes swaps the Terraform replace notes for the Crossplane behavior.
func rewriteNotes(text string) string {
	return terraformReplaceNote.ReplaceAllStringFunc(text, func(note string) string {
		if strings.HasPrefix(note, "Cannot be added or removed") {
			return "You cannot add or remove it after create. " + refused
		}
		if strings.Contains(text, immutable) {
			return refused
		}
		return immutable + " " + refused
	})
}

// deletionProtectionDoc matches DeletionProtectionOff, which sends false when
// the spec leaves the field unset.
const deletionProtectionDoc = "If true, the provider refuses to delete the object. Defaults to false. Before you delete a protected resource, set this to false and wait for Synced to be true. To keep the object on delete, leave Delete out of managementPolicies."

// typePrefix matches the Terraform docs type label, such as "(String, Sensitive) ".
var typePrefix = regexp.MustCompile(`^\([^)]*\)\s*`)

// CrossplaneDescriptions gives each CRD field one clean description. Upjet joins
// the argument doc and the schema description, which hold the same text here,
// and cuts the argument doc up to its first "-". So a field with a schema
// description uses only that, and a kept argument doc gets a leading "- " and
// loses its type label. Two Terraform notes are rewritten: Crossplane
// refuses a change to an immutable field instead of replacing the resource,
// and a *_wo_version field resends the value of a *WoSecretRef field.
func CrossplaneDescriptions() ujconfig.ResourceOption {
	return func(r *ujconfig.Resource) {
		var docs map[string]string
		if r.MetaResource != nil {
			docs = r.MetaResource.ArgumentDocs
		}
		// Upjet keys argument docs by leaf name, so a doc can belong to another
		// field with the same leaf name, such as id or name. Keep a doc only for
		// leaf names whose fields have no schema description, such as objects.
		described := map[string]bool{}
		collectDescribed(r.TerraformResource, described)
		for k, v := range docs {
			if described[k] {
				delete(docs, k)
				continue
			}
			v = strings.TrimSpace(strings.ReplaceAll(typePrefix.ReplaceAllString(v, ""), nestedSuffix, ""))
			if v == "" {
				delete(docs, k)
				continue
			}
			docs[k] = "- " + rewriteNotes(v)
		}
		rewriteSchemaDescriptions(r.TerraformResource)
	}
}

func writeOnlyVersionDoc(field string) string {
	secretRef := name.NewFromSnake(strings.TrimSuffix(field, "_version")).LowerCamelComputed + "SecretRef"
	return fmt.Sprintf("Change this number to send the current value of %s to the API. A change to the secret alone sends nothing. The number itself is not sent to the API.", secretRef)
}

func rewriteSchemaDescriptions(res *schema.Resource) {
	if res == nil {
		return
	}
	for k, s := range res.Schema {
		s.Description = rewriteNotes(s.Description)
		if strings.HasSuffix(k, writeOnlyVersion) {
			s.Description = writeOnlyVersionDoc(k)
		}
		if k == deletionProtection {
			s.Description = deletionProtectionDoc
		}
		if child, ok := s.Elem.(*schema.Resource); ok {
			rewriteSchemaDescriptions(child)
		}
	}
}

func collectDescribed(res *schema.Resource, out map[string]bool) {
	if res == nil {
		return
	}
	for k, s := range res.Schema {
		if s.Description != "" {
			out[k] = true
		}
		if child, ok := s.Elem.(*schema.Resource); ok {
			collectDescribed(child, out)
		}
	}
}
