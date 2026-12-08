# Architecture

The provider serves one package, `pulumiservice`, with two namespaces built in different ways:

| Namespace | Built from | Refreshed by |
|---|---|---|
| `pulumiservice:api:*` | The Pulumi Cloud OpenAPI spec plus `metadata.json`, at runtime | The `refresh-api-spec` workflow |
| `pulumiservice:index:*` | Hand-written Go code that calls Pulumi Cloud, partly through the Cloud SDK | Renovate, for the Cloud SDK |

`MakeProvider` in `provider/pkg/provider/provider.go` puts the two together.

## `api` namespace

`api` resources aren't written by hand. At startup the provider reads two files embedded from `provider/pkg/cloud/`, and `provider/pkg/rest` turns them into the schema and the CRUD handlers:

- `spec.json`: the public Pulumi Cloud OpenAPI spec, from `https://api.pulumi.com/api/openapi/pulumi-spec.json`.
- `metadata.json`: which spec operations make up each resource, plus everything the spec can't say, such as the resource's ID format, renamed properties and descriptions.

Nothing is generated at build time: rebuilding the provider picks up a change to either file.

### Refreshing the spec

Run `go generate` in `provider/pkg/cloud`. It downloads `spec.json`, then runs `provider/tools/scaffold-metadata`, which derives resources from the spec and merges them into `metadata.json`.

The [`refresh-api-spec`](./.github/workflows/pulumiservice-refresh-api-spec.yml) workflow does the same, rebuilds the provider and SDKs, and opens a PR with a changelog fragment for each new resource. It's started by hand; see [RELEASING.md](./RELEASING.md) for running it as part of a release.

### Which `metadata.json` fields are generated

The scaffolder treats each field in a resource entry in one of three ways:

- **Regenerated on every run.** `operations`, and `attachment` for resources that add and remove members of a list. Hand edits to these are lost.
- **Seeded, then hand-edited.** The scaffolder writes these only when they're absent, so an edited value stays: `token`, `idFormat`, `outputsExclude`, `deleteBeforeReplace`, `requireImport`, `updateEnvelope`, and the `emitOnCreate` and `unordered` flags under `fields`. For `renames`, it adds newly derived keys and keeps existing ones. When a kept `token` or `idFormat` differs from what it would derive now, it prints an `INFO` line.
- **Hand-written only.** `description`, `examples`, `aliases`, `outputs`, and the other `fields` flags, such as `forceNew`, `secret` and `autoName`.

Two settings sit outside the resource entries. The top-level `_excluded` list names tokens the scaffolder must not derive. Module names such as `insights` come from `moduleAliases` in the scaffolder's source.

## `index` namespace

`index` resources and functions are Go types in `provider/pkg/resources/` and `provider/pkg/functions/`, served through the `infer` framework of `pulumi-go-provider`. Their schema comes from the Go structs and their `Annotate` methods. They call Pulumi Cloud through the client in `provider/pkg/pulumiapi/`, which uses request and response types from the Cloud SDK (`github.com/pulumi/pulumi-cloud-sdk/go`) where it has them.

Renovate updates the Cloud SDK in its own `Pulumi Cloud SDK` group (see `renovate.json5`). SDK releases come several times a week and can change which RBAC scopes and permissions the provider accepts.

### Compatibility rule

`index` resources expose types the provider owns, never Cloud SDK types. An input, output or function result is a provider struct, a primitive or a map, and the code converts between it and the SDK type. That way a Cloud SDK update can change the provider's internals but not the schema, so it can't break a user's program.
