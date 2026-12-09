# AGENTS.md

`provider-upjet-anthropic` is a Crossplane provider for the Claude Platform. Upjet generates it from Anthropic's Terraform provider `anthropics/anthropic`. These rules record decisions that the code and configuration do not show.

## Crossplane v2 only

- Generate every managed resource as a namespaced kind in a `.m.` API group, for example `agents.anthropic.m.crossplane.io`.
- Provider configuration uses `ProviderConfig` and `ClusterProviderConfig` in `anthropic.m.crossplane.io`.
- `cmd/generator/main.go` runs only the namespaced Upjet pipeline, because `pipeline.Run` always adds legacy cluster-scoped kinds. Keep it that way.
- Namespaced kinds have no `deletionPolicy`. To keep the external object on delete, leave `Delete` out of `managementPolicies`.
- Before a kind gets a second API version, add the storage-version and lifecycle hooks of `pipeline.Run` back to the generator.

## Generated code

Files with the `zz_` prefix, `package/crds/`, and `examples-generated/` are generated. Change `config/` and run `make generate`.

## Terraform provider and fork

- The provider runs the Terraform provider in-process through the Plugin Framework. The SDK v2 include list stays empty.
- The constructor lives in an `internal` package, so `go.mod` replaces the module with the fork `mubarak-j/terraform-provider-anthropic`. The fork adds only the `xpprovider` package.
- In the fork, each upstream tag `vX.Y.Z` gets a branch `upjet-vX.Y.Z` and a tag `vX.Y.Z-xp.N`. Keep fork patches to new files, so a rebase never conflicts.
- A version bump changes three values in one commit: `TERRAFORM_PROVIDER_VERSION` in the `Makefile`, the `replace` in `go.mod`, and `TerraformProviderVersion` in `config/provider.go`.
- `TERRAFORM_VERSION` stays at 1.5.7, because later versions use the BSL license. This version shows write-only attributes as sensitive attributes with a `_wo` suffix.

## Resource conventions

- API groups: `agents` for Claude Managed Agents, `org` for organization admin resources.
- Kind names drop the `anthropic_` and `beta_` prefixes: `anthropic_beta_vault` becomes `Vault`.
- If a GA resource and a `beta_` resource cover the same object, ship only the GA one.
- New kinds start at `v1alpha1`.
- The external name must match the Terraform import ID format. Put the format in a comment in `config/external_name.go`.
- If the API assigns the ID, use `fromProvider("<id_param>")`, not `config.IdentifierFromProvider`. Before the resource exists, the Anthropic SDK answers a read with "missing required <id_param> parameter", and `fromProvider` treats that as not found.
- The Terraform provider defaults `deletion_protection` to `true`. If the field is unset in both `forProvider` and `initProvider`, `DeletionProtectionOff` in `config/deletion_protection.go` sends `false`, so deletes work.
- A resource with `deletionProtection: true` cannot be deleted through Crossplane once its delete starts. Set it to `false` and wait for `Synced` before you delete. To release a stuck resource, remove `Delete` from `managementPolicies`, which keeps the external object.
- The credentials secret holds JSON with `api_key`, `organization_id`, and optional `workspace_id`. `internal/clients/anthropic.go` passes only these keys and refuses a secret without `api_key` or `organization_id`.
- Claude Managed Agents resources need a key scoped to one workspace. Organization resources need an organization-level key with the Admin role. Thus one ProviderConfig cannot serve both, so each needs its own ProviderConfig.
- `workspace_id` is a guard, not the `anthropic-workspace-id` header. It requires a key for that workspace and refuses an organization-level key.
- `organization_id` is the organization UUID, or `unchecked` to skip the organization check. The check costs one or two API requests on each reconcile.

## Local testing

The local kubeconfig holds work clusters. If you run `kubectl` or `make run`, first set `KUBECONFIG` to a file that holds only the `colima` context.

A build and unit tests never call the Terraform provider `Configure` function. A resource is done only after it creates, updates, and deletes on the local cluster against the real API.

The publish workflow needs `packages: write`, because the repository's default workflow token is read-only.

## Planning documents

If `docs/roadmap.md` exists, read it before you add a resource. It holds the resource order and the recipe for each resource. It is not tracked in git, so do not stage it.
