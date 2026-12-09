# Provider Anthropic

`provider-upjet-anthropic` is a [Crossplane](https://crossplane.io/) v2 provider for the Claude Platform. [Upjet](https://github.com/crossplane/upjet) generates it from the Anthropic Terraform provider [`anthropics/anthropic`](https://github.com/anthropics/terraform-provider-anthropic).

This provider is in early development. Every kind is `v1alpha1`, and the API can change.

## Resources

| Kind | API group | Terraform resource |
| --- | --- | --- |
| `Vault` | `agents.anthropic.m.crossplane.io` | `anthropic_beta_vault` |

Every managed resource is namespaced. The provider does not support legacy cluster-scoped managed resources.

## Credentials

The provider reads credentials from a Kubernetes secret that holds JSON:

```json
{
  "api_key": "sk-ant-...",
  "organization_id": "00000000-0000-0000-0000-000000000000",
  "workspace_id": "wrkspc_..."
}
```

| Key | Required | Meaning |
| --- | --- | --- |
| `api_key` | Yes | The API key. The provider refuses a secret without it. |
| `organization_id` | Yes | The UUID of your organization. Set `unchecked` to skip the check that the key belongs to this organization. |
| `workspace_id` | No | The `wrkspc_...` ID of the workspace that the key is scoped to. It is a guard: if the key belongs to another workspace, the provider stops. |

The organization check costs one or two API requests on each reconcile. If these requests cause rate-limit errors, set `organization_id` to `unchecked`.

### Choose the key scope

Each group of resources needs a different key:

- Claude Managed Agents resources, such as `Vault`, need a key scoped to one workspace. An organization-level key fails with HTTP 400, and `workspace_id` does not fix it.
- Organization resources, such as workspaces and service accounts, need an organization-level key from an account with the Admin role.

If you manage both groups, create two secrets and two ProviderConfigs. Then set `providerConfigRef` on each managed resource.

### ProviderConfig

A `ClusterProviderConfig` serves managed resources in every namespace:

```yaml
apiVersion: anthropic.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: anthropic-creds
      namespace: crossplane-system
      key: credentials
```

A namespaced `ProviderConfig` serves managed resources in its own namespace only. The provider always reads its secret from that namespace. The CRD still requires `secretRef.namespace`, so set it to the same namespace.

If a managed resource does not set `providerConfigRef`, it uses the `ClusterProviderConfig` named `default`.

## Deletion

The Terraform provider protects many resources from deletion by default. If you do not set `deletionProtection`, this provider sends `false`. Thus a delete of the managed resource deletes the Anthropic object.

To protect an object, set `deletionProtection: true`. To delete a protected object, do these steps in this order:

1. Set `deletionProtection: false`.
2. Wait until the managed resource is `Synced`.
3. Delete the managed resource.

If you delete the managed resource while protection is on, the delete stops with an error. Crossplane does not apply updates during a delete, so turning protection off does not release it. To release it, remove `Delete` from `managementPolicies`. The managed resource goes away, and the Anthropic object stays.

If you want to keep the Anthropic object after a delete of the managed resource, leave `Delete` out of `managementPolicies`. Namespaced managed resources do not have `deletionPolicy`.

## Developing

Generate the APIs, controllers, and CRDs:

```console
make generate
```

Run the provider out of the cluster against the cluster in your current kubeconfig:

```console
make run
```

Build the provider:

```console
make build
```

## Report a bug

To report a bug or ask for a feature, open an [issue](https://github.com/mubarak-j/provider-upjet-anthropic/issues).
