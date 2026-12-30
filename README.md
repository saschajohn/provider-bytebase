# Provider Bytebase

`provider-bytebase` is a [Crossplane](https://crossplane.io/) provider for
[Bytebase](https://www.bytebase.com/). It is generated with
[Upjet](https://github.com/crossplane/upjet) from
[Bytebase Terraform provider 3.26.0](https://registry.terraform.io/providers/bytebase/bytebase/latest/docs).

## Versions

This provider has its own version numbers:

| provider-bytebase | Terraform provider | Tested with Bytebase |
|---|---|---|
| v0.2.x | 3.26.0 | 3.26.0, 3.23 with [limits](#older-bytebase-versions) |
| v0.1.x | 3.26.0 | 3.26.0 |

A new Terraform provider version increases the minor version, and fixes of this
provider increase the patch version. Breaking changes increase the minor version
before v1.0.0 and the major version afterwards.

## Getting started

Install the provider. Released packages are at
`ghcr.io/saschajohn/provider-bytebase`. Set the version in
`examples/install.yaml` to the latest release:

```console
kubectl apply -f examples/install.yaml
```

Create a [service account](https://docs.bytebase.com/integrations/api/authentication)
in Bytebase, copy `examples/cluster/providerconfig/secret.yaml.tmpl` and fill in
your credentials. Then apply the secret and a provider configuration:

| Scope of the managed resources | API groups | Provider configuration |
|---|---|---|
| Namespaced | `*.bytebase.m.crossplane.io` | `ProviderConfig` or `ClusterProviderConfig` in `examples/namespaced/providerconfig` |
| Cluster | `*.bytebase.crossplane.io` | `ProviderConfig` in `examples/cluster/providerconfig` |

The [examples](examples) directory has a manifest for each resource.

### Credentials

The secret contains a JSON object with these keys:

| Key | Description |
|---|---|
| `url` | URL of Bytebase. Required. |
| `service_account`, `service_key` | Email and key of a service account. |
| `workload_identity_email` | Email of a workload identity, used instead of a service account. |
| `workload_identity_token`, `workload_identity_token_file` | The OIDC token of the workload identity, or its path in the provider's container. Set exactly one. |
| `custom_header` | Optional list of `{"name": "...", "value": "..."}` headers sent with each request. |

## Resources

The external name (`crossplane.io/external-name` annotation) identifies the
resource in Bytebase. Set it to import an existing resource.

| Group prefix | Kind | External name |
|---|---|---|
| `environment` | `Environment` | ID, e.g. `prod` |
| `project` | `Project` | ID, e.g. `shop` |
| `project` | `DatabaseGroup` | ID; the project is set in `spec.forProvider` |
| `instance` | `Instance` | ID; a project-owned instance also needs `parent` |
| `instance` | `Database` | `instances/{instance}/databases/{database}` |
| `iam` | `User`, `Group` | Email |
| `iam` | `Role`, `IdentityProvider` | ID |
| `iam` | `ServiceAccount` | `serviceAccounts/{email}` |
| `iam` | `WorkloadIdentity` | `workloadIdentities/{email}` |
| `iam` | `IAMPolicy` | `projects/{project}` or `workspaces/{workspace}` |
| `policy` | `Policy` | `{parent}/policies/{type}`, with the type in lower case |
| `policy` | `ReviewConfig` | ID |
| `workspace` | `Setting` | `settings/{name}` |
| `workspace` | `Workspace` | `workspaces/{id}` |

External names that contain a slash are set by the provider on creation. All
others default to `metadata.name`.

## Behaviour to be aware of

- **Creating adopts.** If the resource already exists in Bytebase, including
  one that was deleted and archived, it is taken over and updated.
- **`Database`** manages a database Bytebase has already synced from an instance.
  It does not create one. Deleting it moves the database to the default project.
- **`IAMPolicy`** is authoritative: bindings that are not listed are removed.
- **`Workspace`** deletion does nothing in Bytebase.
- **`Setting`** deletion resets the setting, except for `AI` and `EXPORT`, which
  are kept. Deleting the `ENVIRONMENT` setting removes **all** environments.
  Resetting `WORKSPACE_PROFILE` fails without an Enterprise licence, and keeps
  `watermark` and `passwordRestriction` as they are. Leave
  `Delete` out of `spec.managementPolicies` to keep a setting.
- **`APP_IM`** credentials are checked by Bytebase when they are set, so the
  setting fails with placeholder values.
- **`DatabaseGroup`** can stay behind in the archived project if it is deleted
  at the same time as its project. Delete the group first.
- **Environments** are stored in a single Bytebase setting without version
  checks. The provider changes them one at a time, but changes made elsewhere at
  the same moment can get lost. Do not manage them with both `Environment` and
  the `ENVIRONMENT` setting.
- **Licences.** `Role`, `Group`, `IdentityProvider`, `DatabaseGroup` and some
  policies and settings need a Bytebase Enterprise licence. The error is shown in
  the conditions of the resource.
- **`Instance`** reads passwords, certificates and keys from Secrets, but not the
  host, port, user name or database. It is `Ready` even if Bytebase cannot
  connect to the database. See `instance-cnpg.yaml` in the examples for
  CloudNativePG.
- **Secret rotation.** A changed password of a user or an instance is applied at
  the next poll. A change made while the provider is not running is not noticed.
  To send the password of an instance again, change another field, such as its
  title. For a user, change the password once more.
  Bytebase never returns the secrets of an `IdentityProvider` or `Setting`, so a
  changed secret of these is only sent together with another change of the
  resource.
- **`--debug` logs secrets.** With this flag, Upjet logs the full difference of a
  resource, including passwords. Do not use it in production.

### Older Bytebase versions

Use the Bytebase version from the [version table](#versions) where possible. A
server can ignore fields it does not know without returning an error. These
limits are known for Bytebase 3.23:

- **Masking rules with `algorithm` do not mask.** The server stores the rule
  without its mask. The `Policy` then has `Synced=False` and the message
  `DATA IS NOT MASKED`, but can still be `Ready`. Provider v0.1.0 reports it as
  synced instead. Use `semanticType` in `globalMaskingPolicy.rules`.
- `sha256Mask` is not supported in semantic types either, and is reported in the
  same way.
- The `EXPORT` setting does not exist and is rejected.
- Approval rules with the source `REQUEST_ROLE` use `request.role` in their
  condition. `resource.role` is rejected.

## Developing

Clone with submodules, or run `make submodules`. `make generate` needs
`goimports` in the `PATH`:

```console
go install golang.org/x/tools/cmd/goimports@latest
```

| Command | Purpose |
|---|---|
| `make generate` | Regenerate the APIs, controllers and CRDs |
| `make test` | Run the unit tests |
| `make lint` | Run the linters |
| `make build` | Build the binary, image and package |
| `make run` | Run the provider against the current Kubernetes context |

Resource configuration is in `config/<group>` and applies to both scopes.
`config/external_name.go` selects the resources and how they are reconciled:

- All but one run in-process through the Terraform Plugin SDK. They need it
  because write-only arguments, such as the password of a user, require
  Terraform 1.11, while Upjet's CLI runtime is limited to 1.5 by its licence.
- `IAMPolicy` runs through the Terraform CLI, because the Terraform provider does
  not export its implementation.

### Updating the Terraform provider

Renovate opens a pull request that changes the version numbers for each release. Complete it, or do the whole update, as follows:

1. Set `TERRAFORM_PROVIDER_VERSION` in the `Makefile`, and the version in
   `package/crossplane.yaml` and at the top of this file. Renovate does this too.
   Add a row to the version table.
2. Update the Go module to the same release. Its path has no major version
   suffix, so use the commit of the release tag:
   `go get github.com/bytebase/terraform-provider-bytebase@<commit> && go mod tidy`.
   Check that this did not upgrade `terraform-plugin-sdk/v2`, or test it if so.
3. Run `make generate` and review the changes of `config/schema.json` and
   `package/crds`. New resources have to be added to `config/external_name.go`.
4. Once the changes are committed, `GITHUB_BASE_REF=main make schema-version-diff`
   lists the resources whose Terraform state version changed.
5. Run `make lint test build` and test against a Bytebase server of that version.

### Releasing

Run the **Release** workflow on `main` with the new version, for example
`gh workflow run release.yml -f version=v0.1.0`. It requires a successful CI run
of the same commit. It builds the package for amd64 and arm64, pushes it to the
GitHub container registry of the repository owner, and then creates the tag and
the GitHub release.

## Report a bug

Open an [issue](https://github.com/saschajohn/provider-bytebase/issues).
