# Roadmap and paved road

This document plans the first resources of `provider-anthropic` and records the decisions that every later resource follows. The "paved road" is the fixed recipe that you use to add a resource.

The Terraform provider is `anthropics/anthropic` v0.1.0. It is in beta and it has 33 resources. This provider loads it in-process through the fork `mubarak-j/terraform-provider-anthropic`, tag `v0.1.0-xp.1`.

## Decisions

These decisions apply to every resource. A change to one of them breaks installed resources, so change them only before the first release.

| Topic | Decision | Reason |
| --- | --- | --- |
| Execution mode | Plugin Framework only. The SDK v2 include list stays empty. | The Terraform provider uses only the Plugin Framework. |
| API groups | One short group per product area: `agents` for Claude Managed Agents, `org` for organization admin resources. Later groups are `bedrock` and `claudetag`. | A group per area keeps kinds short and lets each area move to `v1beta1` on its own schedule. |
| Kind names | Drop the `anthropic_` and `beta_` prefixes. `anthropic_beta_vault` becomes `Vault`. | The API version already shows the maturity. |
| Beta and GA twins | If a GA resource and a `beta_` resource cover the same object, ship only the GA one. This applies to `skill` and `rbac_group`. | Two kinds for one object confuse users. |
| API version | Start every kind at `v1alpha1`. If a kind passes the end-to-end test and its Terraform resource leaves beta, move it to `v1beta1`. | The beta Terraform schemas will change. |
| Scope | Generate cluster-scoped and namespaced kinds, as the template does. Document the namespaced kinds as the default. | Crossplane v2 prefers namespaced managed resources. |
| Deletion protection | If a resource does not set `deletion_protection`, `DeletionProtectionOff` in `config/deletion_protection.go` sends `false`. | The Terraform provider defaults it to `true`, and then every delete fails. Crossplane controls deletion with `deletionPolicy`. |
| Credentials | The secret holds JSON with `api_key` and optional `workspace_id`. `internal/clients/anthropic.go` passes only these keys. | An organization-scoped key needs `workspace_id` for calls outside the Admin API. |
| External names | If the API assigns the ID, use `config.IdentifierFromProvider`. If the import ID has two parts, write a custom external name that matches the Terraform import format. | The external name must match `terraform import` exactly, or import and observe-only mode fail. |

## Wave 1: the first seven resources

Each resource in wave 1 adds one new pattern to the paved road. Build them in this order. A later resource depends on the patterns of the earlier ones.

| Order | Terraform resource | Kind | New pattern | Key scope |
| --- | --- | --- | --- | --- |
| 1 | `anthropic_beta_vault` | `agents/Vault` | The base recipe: ID from the API, `metadata` map, deletion protection, `betas` list. Done in the pilot PR. | Workspace |
| 2 | `anthropic_beta_environment` | `agents/Environment` | Deep nested objects (`config.cloud.networking.limited`). This tests Upjet support for Plugin Framework nested attributes. | Workspace |
| 3 | `anthropic_beta_vault_credential` | `agents/VaultCredential` | A cross-resource reference (`vaultIdRef`), secret inputs from a Kubernetes secret, write-only attributes (`*_wo`), and a two-part import ID. | Workspace |
| 4 | `anthropic_beta_agent` | `agents/Agent` | Lists of nested objects (`tools`, `skills`, `mcp_servers`), a computed `version`, and a model block. | Workspace |
| 5 | `anthropic_workspace` | `org/Workspace` | The Admin API, an organization-scoped key, archive on delete, and the `data_residency` block. | Organization |
| 6 | `anthropic_service_account` | `org/ServiceAccount` | Admin API resource with computed actor IDs. | Organization |
| 7 | `anthropic_workspace_service_account` | `org/WorkspaceServiceAccount` | An association resource with two references (`workspaceIdRef`, `serviceAccountIdRef`) and a composite ID. | Organization |

The first four resources work with a workspace-scoped key. Thus you can test them before you have an organization-scoped key. Resources 5 to 7 need a key from a service account with the Admin role.

`anthropic_beta_memory_store` is the first resource of wave 2. It uses only patterns from wave 1. If one person can add it from this document alone, the paved road is complete.

## The recipe for one resource

Do these steps for each resource:

1. Read the resource schema in `config/schema.json` and its page under `docs/resources` in the Terraform provider.
2. Add the external name to `config/external_name.go`. Put the import format in a comment.
3. Add the resource to `Configure` in `config/cluster/<group>/config.go` and `config/namespaced/<group>/config.go`. Set `ShortGroup` and `Kind`.
4. Add references for fields that hold the ID of another resource, for example `r.References["vault_id"] = ujconfig.Reference{TerraformName: "anthropic_beta_vault"}`.
5. Run `make generate`.
6. Review the generated CRD in `package/crds`. Make sure that secret fields became `SecretKeySelector` fields and that no field is missing.
7. Write an example in `examples/namespaced/<group>/v1alpha1/<kind>.yaml`. Set `deletionPolicy` and the annotations that Uptest reads.
8. Test the resource on the local cluster, as the next section describes.
9. Open one PR for each resource. Put the test output in the PR.

## Local test loop with Colima

Your kubeconfig also holds other clusters. `make run` and `kubectl` use the current context. Point `KUBECONFIG` at a file that holds only the Colima context, so no command can reach another cluster.

### One-time setup

```sh
colima start --kubernetes --cpu 4 --memory 8
kubectl config view --minify --flatten --context colima > ~/.kube/colima.yaml
export KUBECONFIG=~/.kube/colima.yaml
helm repo add crossplane-stable https://charts.crossplane.io/stable
helm install crossplane crossplane-stable/crossplane -n crossplane-system --create-namespace --wait
```

Create the credentials secret and the default provider configuration. Replace the key value with your key.

```sh
kubectl -n crossplane-system create secret generic example-creds --from-literal=credentials='{"api_key":"sk-ant-..."}'
kubectl apply -f examples/namespaced/providerconfig/clusterproviderconfig.yaml
```

### Each change

1. Run `make generate`.
2. Apply the CRDs: `kubectl apply -f package/crds`.
3. Run the provider out of the cluster in a second terminal: `make run`.
4. Apply the example: `kubectl apply -f examples/namespaced/agents/v1alpha1/vault.yaml`.
5. Wait until the resource is ready: `kubectl -n crossplane-system wait vault.agents.anthropic.m.crossplane.io --all --for condition=Ready --timeout 5m`.
6. Make sure that the object exists in the Claude Console.
7. Change a field in the example, apply it again, and make sure that the change reaches the Console.
8. Delete the resource and make sure that it goes away in the Console.

Steps 7 and 8 test update and delete. Most provider bugs show up in these two steps, not in create.

### Automated end-to-end tests

The template runs Uptest through `make e2e`, which creates its own kind cluster and installs the provider as a package. CI uses this target. The `UPTEST_CLOUD_CREDENTIALS` secret holds the same JSON as the local secret. Use a dedicated workspace with a spend limit for these tests.

## Later waves

| Wave | Resources | Notes |
| --- | --- | --- |
| 2 | `beta_memory_store`, `beta_memory`, `skill`, `beta_deployment` | `skill` has a `file.source` field that reads a local file. In a cluster, only `file.content` works, so remove `source` from the CRD. |
| 3 | `rbac_group`, `rbac_group_member`, `rbac_role`, `rbac_role_permission`, `workspace_member`, `spend_limit`, `effective_spend_limit` | Organization admin resources. |
| 4 | `federation_issuer`, `federation_rule`, `federation_rule_workspace`, `external_key`, `compliance_settings`, `beta_organization_webhook`, `beta_telemetry_destination` | Security and compliance resources. Test these in a separate organization. |
| 5 | `beta_bedrock_*`, `beta_claude_tag_*`, `beta_tunnel`, `beta_tunnel_certificate` | These need AWS, Slack, or network setup outside the Claude Platform. |

## Open risks

- The schema comes from Terraform 1.5.7. This version does not know write-only attributes. They appear as normal sensitive attributes with a `_wo` suffix. Test resource 3 before you rely on secret inputs.
- Upjet support for deep Plugin Framework nested attributes is not proven for this provider. Resource 2 tests it.
- If a resource sets `deletionProtection` only in `initProvider`, `DeletionProtectionOff` does not see it and sends `false`.
- Some resources archive instead of delete. Make sure that an archived object does not make Crossplane create it again.
- The Terraform provider is in beta. Each new version can rename or remove fields. The `check-diff` CI job reports these changes.
