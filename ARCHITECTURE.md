# Architecture

The provider serves one package, `pulumiservice`, with two modules built in different ways:

| Module | Built from | Refreshed by |
|---|---|---|
| `pulumiservice:api:*` | The Pulumi Cloud OpenAPI spec plus `metadata.json`, at runtime | The `refresh-api-spec` workflow |
| `pulumiservice:index:*` | Hand-written Go code that calls Pulumi Cloud, partly through the Cloud SDK | Renovate, for the Cloud SDK |

`MakeProvider` in `provider/pkg/provider/provider.go` puts the two together.

## `api` module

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
- **Seeded, then hand-edited.** The scaffolder writes these only when they're absent, so an edited value stays: `token`, `idFormat`, `outputsExclude`, `deleteBeforeReplace`, `requireImport`, `updateEnvelope`, and the `emitOnCreate` and `unordered` flags under `fields`. For `renames`, it adds newly derived keys and keeps existing ones. When a kept `token` or `idFormat` differs from what it would derive now, it prints an `INFO` line. To turn off a seeded flag such as `deleteBeforeReplace`, set it to `false`; to clear `outputsExclude`, set it to `[]`. Deleting either brings it back on the next run.
- **Hand-written only.** `description`, `examples`, `aliases`, `outputs`, and the other `fields` flags, such as `forceNew`, `secret` and `autoName`.

Two settings sit outside the resource entries. The top-level `_excluded` list names tokens the scaffolder must not derive. Module names such as `insights` come from `moduleAliases` in the scaffolder's source.

`TestScaffoldMetadataIdempotent` fails when `metadata.json` differs from what the scaffolder would write from it and `spec.json`. After editing `metadata.json` by hand, run `go run ../../tools/scaffold-metadata -in spec.json -out metadata.json` in `provider/pkg/cloud`, which updates it without downloading the spec, and commit the result.

### Adding an `api` resource

Most `api` resources appear without anyone writing them: when the spec gains the operations for a resource, the scaffolder derives an entry, and `refresh-api-spec` adds a changelog fragment for it. Before its PR merges, for each new resource:

1. Add a YAML example under `examples/api/<name>/yaml/` and register it in `apiCases` in `examples/examples_api_test.go`. `TestEveryApiResourceHasExample` fails for a resource with no example, unless `resourceExampleWaivers` in `provider/pkg/cloud/example_coverage_test.go` lists it with a reason.
1. Fix its `metadata.json` entry where the derived values are wrong or missing, such as `idFormat`, `renames`, `outputs` or `description`.
1. Reword its changelog fragment if `Added the <token> resource.` doesn't say enough.

When the spec supports a resource that the scaffolder doesn't derive, write its entry in `metadata.json` by hand. The scaffolder keeps entries it didn't derive and lists them as orphans in its output. To stop the scaffolder from deriving a resource, add its token to `_excluded`.

## `index` module

`index` resources and functions are Go types in `provider/pkg/resources/` and `provider/pkg/functions/`, served through the `infer` framework of `pulumi-go-provider`. Their schema comes from the Go structs and their `Annotate` methods. They call Pulumi Cloud through the client in `provider/pkg/pulumiapi/`, which uses request and response types from the Cloud SDK (`github.com/pulumi/pulumi-cloud-sdk/go`) where it has them.

Renovate updates the Cloud SDK in its own `Pulumi Cloud SDK` group (see `renovate.json5`). SDK releases come several times a week. [Cloud SDK updates](#cloud-sdk-updates) covers what an update can change.

## Compatibility

Breaking changes to the `api` module ship in minor releases. Breaking changes to the `index` module wait for the next major version, apart from exceptions agreed case by case, which ship in a minor release. A major version needs a new Go module path and a `major-version` bump in `.ci-mgmt.yaml`, so `index` changes are batched for it: label each issue that needs a major version `vnext`, and add it to the list in [#1258](https://github.com/pulumi/pulumi-pulumiservice/issues/1258). The changelog lists breaking changes that ship in a minor release under Breaking Changes.

### `api` module

The `api` module is in preview, the equivalent of beta. It's generated from the Pulumi Cloud API itself, so it tracks what the API offers, and it's ready to use, but without the backward-compatibility guarantees of `index`. Until it's generally available, a minor release can change an `api` resource's token, module, inputs or outputs: when the spec changes, when the scaffolder's heuristics change, or when `metadata.json` is edited to rename a property or move a resource. The package README in `provider/pkg/provider/README.md`, which the Pulumi Registry shows, tells users this.

`api` resources carry no aliases to the `index` resources they overlap with, because their tokens and modules can still move.

### `index` module

`index` resources are the supported production interface. Their schema comes only from provider-owned types: an input, output or function result is a provider struct, a primitive, a provider enum or a map, never a Cloud SDK type. The RBAC scope enums are provider-owned too: `scripts/gen-rbac-scopes.sh` generates them from the Pulumi Cloud scope catalog, and the result is checked in and reviewed.

#### Cloud SDK updates

A Cloud SDK update can't change the schema, so it can't add, remove or retype an input or output. It can change behavior where the provider hands values to the SDK:

- **Scope validation.** The permission helpers check each scope against the SDK's `RbacPermission` enum before building a descriptor, so a scope the SDK drops fails the user's preview with an error naming it. `TestRbacScopesAreValidInCloudSDK` fails when the SDK drops a scope that a provider enum still offers. The deprecated helpers, such as `buildAllowPermissions`, take plain strings, so a dropped scope that isn't in an enum is caught only at the user's preview.
- **Built descriptors.** The helpers return descriptors from the SDK's builders as free-form maps. If the SDK changes how a descriptor serializes, a helper's output changes, and a role that uses it shows a diff. The tests in `role_permissions_test.go` and `policy_group_match_rules_test.go` compare against literal maps and would fail; the tests for `buildRolePermissions` don't.
- **Request and response bodies.** The client in `provider/pkg/pulumiapi/` sends and reads some bodies, such as deployment settings, roles and entity assignments, as SDK types. A renamed field or type fails to compile. A changed JSON tag or `omitempty` changes what's sent, and most unit tests build their expected body from the same SDK types, so only an integration test whose example sends that body would catch it.

Renovate merges Cloud SDK updates without a review once their checks pass. Those checks build the provider and run the unit tests and the integration tests against staging.
