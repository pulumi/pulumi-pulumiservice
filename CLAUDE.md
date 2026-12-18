# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is the Pulumi Service Provider (PSP), a Pulumi provider built on top of the Pulumi Cloud REST API that allows managing Pulumi Cloud resources (Stacks, Environments, Teams, Tokens, Webhooks, Deployment Settings, etc.) using Pulumi programs.

The provider is written in Go and generates SDKs for multiple languages (Node.js/TypeScript, Python, Go, .NET, Java).

## Repository Structure

- `provider/` - Core provider implementation in Go
  - `provider/cmd/pulumi-resource-pulumiservice/` - Main provider binary and schema.json
  - `provider/pkg/provider/` - Provider server implementation (gRPC)
  - `provider/pkg/pulumiapi/` - HTTP client wrappers for Pulumi Cloud REST API
  - `provider/pkg/resources/` - Resource implementations (teams, stacks, webhooks, etc.)
  - `provider/pkg/util/` - Utility functions for property handling, diffs, secrets
- `sdk/` - Generated SDKs for each language (dotnet, go, java, nodejs, python)
- `examples/` - Example programs in various languages demonstrating provider usage

## Build Commands

### Essential Commands

```bash
# Restore/install build dependencies
make ensure

# Build provider binary only
make provider

# Build all SDKs (requires provider to be built first)
make build_sdks

# Build everything (provider + all SDKs)
make build

# Run provider tests
make test_provider

# Run linting (runs golangci-lint in provider, sdk, and examples directories)
make lint
```

### SDK-Specific Commands

```bash
make nodejs_sdk    # Build Node.js/TypeScript SDK
make python_sdk    # Build Python SDK
make go_sdk        # Build Go SDK
make dotnet_sdk    # Build .NET SDK
make java_sdk      # Build Java SDK
```

### Installation Commands

```bash
make install              # Install provider binary and Node.js/dotnet SDKs
make install_nodejs_sdk   # Link Node.js SDK locally via yarn
make install_java_sdk     # Publish Java SDK to local Maven
```

## Environment Variables

- **Integration Tests**: This project uses `.env` file for local testing credentials
  - `PULUMI_ACCESS_TOKEN`: Token for authenticating with Pulumi Cloud
  - `PULUMI_TEST_OWNER`: Organization name for tests (defaults to `service-provider-test-org` if not set)
  - These variables are loaded automatically by the test framework when present in `.env`
  - The `.env` file is gitignored for security

### Testing

```bash
# Run provider unit tests
cd provider/pkg && go test -short -v -count=1 -cover -timeout 2h -parallel 4 ./...

# Run example tests (integration tests)
cd examples && go test -tags=all -v -count=1 -timeout 3h -parallel 4

# Run specific example test
cd examples && go test -v -run TestYamlStackTagsPluralExample -tags yaml -timeout 10m
```

- **Shared test org**: all CI suites on all PRs run concurrently against `service-provider-test-org` on staging, and the `api` suite starts with a sweeper (`examples/sweep_api_test.go`) that deletes leftover test resources. Give every resource in a new example a random suffix and avoid org-wide singletons. If you change what the sweeper deletes, update "Shared test org" in `CONTRIBUTING.md`. Locally, `go test -tags api` sweeps the org in `PULUMI_TEST_OWNER`; set `PULUMITEST_SKIP_SWEEP=1` to protect it.
- Integration tests are located in `examples/` directory
- Tests are tagged: use `-tags yaml`, `-tags nodejs`, `-tags python`, etc.
- The `.env` file allows running integration tests locally against a custom organization
- Every new resource should have unit tests in `provider/pkg/` with `_test.go` suffix
- Add example programs in `examples/` for each new resource (examples serve as integration tests)
- Examples are written in Pulumi YAML: `examples/yaml-*` for the `index` module and `examples/api/<name>/yaml/` for the `api` module. Register every `api` example directory in `apiCases` in `examples/examples_api_test.go`.
- Each other SDK language has two smoke programs, run from `examples/examples_smoke_test.go`. `<lang>-smoke` (`runSmokeTest`) covers an asset input, an invoke and a secret output. `<lang>-api-smoke` (`runAPISmokeTest`) covers an `api` resource from a nested module, an `Any`-typed input and output, and a secret output. The languages are `ts`, `py`, `go`, `cs` and `java`.
- A new resource gets a YAML example. Add a non-YAML test only when the resource adds an input or output shape that the smoke programs don't cover.

**Integration Test Framework**:
- Integration tests use `pulumitest` from `github.com/pulumi/providertest/pulumitest`
- See `examples/examples_yaml_test.go` for examples of `pulumitest` tests
- Common pattern for `pulumitest` tests. `newExampleTest` (in `examples/main_test.go`) runs the example against the in-memory provider on a randomly named stack; `newPulumiTest` does the same for a program outside `examples/`, such as one written by `writePulumiYaml`:
  ```go
  test := newExampleTest(t, "example-directory")
  setConfig(t, test, map[string]string{"organizationName": getOrgName(), "digits": generateRandomFiveDigits()})
  runPulumiTest(t, test)  // runs up, preview, refresh, destroy
  ```

## Development Workflow

### Copyright Headers

**IMPORTANT**: All new files must have correct copyright year ranges:
- In 2025: Use `// Copyright 2025, Pulumi Corporation.`
- In 2026: Use `// Copyright 2026, Pulumi Corporation.`
- General rule: Always use current year as the end year for new files

### CHANGELOG Updates

`CHANGELOG.md` is generated by [changie](https://changie.dev) from the files in
`.changes/`. Never edit `CHANGELOG.md` or `.changes/v*.md` by hand: the
`changelog / changelog-in-sync` check fails, and the next `changie merge` would
drop the edit.

**IMPORTANT**: Every change that affects users needs a changelog fragment in
`.changes/unreleased/`. Create one per user-visible change, without prompts:

```bash
mise exec -- changie new --interactive=false \
  --kind bug-fixes \
  --body 'Fixed OIDC Issuer policies order to prevent accidental drifts' \
  --custom Issue=542
```

- `--kind` takes the kind's key:
  - `improvements`: new features, enhancements, new resources
  - `bug-fixes`: bug fixes, corrections
  - `breaking-changes`: breaking changes that ship in a minor release: any in the `api` module, and `index` changes agreed as exceptions. Other `index` breaking changes wait for a major version: label the issue `vnext` instead. See Compatibility in [ARCHITECTURE.md](ARCHITECTURE.md#compatibility).
- `--body` is the entry without the leading `- `. Write it for users, as in the
  existing `CHANGELOG.md` entries.
- `--custom Issue=<n>` adds the `[#n](...)` link. It takes an issue or PR
  number and is optional. Omit it when there's no issue. To cite several, put
  the extra links at the end of the body.
- Humans can run `changie new` for the interactive prompt.
- Commit the fragment with the change. Check rendering with
  `mise exec -- changie batch v0.0.0 --dry-run`.

**EXCEPTION**: **DO NOT** add changelog fragments for:

- Test-only changes (adding tests, fixing tests, test infrastructure)
- Documentation updates (README, CLAUDE.md, code comments)
- CI/build configuration changes
- Development tooling changes

These changes are important but not user-facing, so they don't belong in the
CHANGELOG.

**Every PR needs a changelog fragment or the `impact/no-changelog-required`
label.** The `Update Changelog` status check from pulumi-bot fails otherwise:
it passes when the PR adds a file under `.changes/unreleased/`. When a PR falls
under the exceptions above, add the label when you open it:
`gh pr create --label impact/no-changelog-required`, or
`gh pr edit <number> --add-label impact/no-changelog-required` for an existing
PR. This check is a commit status, not an Actions job, so `gh run` doesn't show
it. Look for it in `gh pr checks <number>`.

Only a release moves fragments into `CHANGELOG.md`: a release PR runs `changie batch vX.Y.Z && changie merge` itself, and for a tag pushed any other way `pulumiservice-release-notes.yml` opens a PR that does it. See [RELEASING.md](RELEASING.md).

### Schema Changes

The provider schema is assembled from two sources in `MakeProvider`
(`provider/pkg/provider/provider.go`). Find which one owns a resource before
editing it:

- **`infer` resources and functions (most `pulumiservice:index:*` tokens)**: the
  schema is derived from Go types in `provider/pkg/resources/` and
  `provider/pkg/functions/`. Resource, property and function descriptions live in
  each type's `Annotate(a infer.Annotator)` method (`a.Describe(...)`), and
  defaults are set with `a.SetDefault(...)`. Registered via
  `infer.Resource(...)` / `infer.Function(...)` in `provider.go`.
- **`pulumiservice:api:*` resources**: generated at runtime from the Pulumi
  Cloud OpenAPI spec plus `provider/pkg/cloud/metadata.json`.

[ARCHITECTURE.md](ARCHITECTURE.md) explains how each module is built and refreshed, which `metadata.json` fields are generated, how to add an `api` resource, and what each module guarantees about compatibility.

Package metadata (description, keywords, language settings) is set on the
`infer.NewProviderBuilder()` call in `MakeProvider`.

`provider/cmd/pulumi-resource-pulumiservice/schema.json` is **generated**. Never
edit it by hand.

After any schema-affecting change (an `Annotate` method, a Go input/state
struct, or the package metadata):

1. `make provider`: rebuild the provider binary
2. `make schema`: regenerate `schema.json` from the binary
3. `make build_sdks`: regenerate all language SDKs

**CRITICAL**: Skipping these steps leaves the SDKs out of sync with the schema,
which causes runtime errors and test failures.

The SDK build also stamps a local dev version into version files
(`sdk/*/pulumi-plugin.json`, `sdk/nodejs/package.json`,
`sdk/python/pyproject.toml`, `sdk/dotnet/*.csproj`, `sdk/java/build.gradle`,
`sdk/go/pulumiservice/internal/pulumiUtilities.go`). Revert those with
`git checkout --` before committing.

#### Examples in `infer` Descriptions

`pulumi package gen-sdk` does not convert examples between languages: it keeps
only the code fences whose language matches the SDK being generated and drops
the rest, including PCL in ```` ```pulumi ```` fences. Each example therefore
needs one fence per language, inside the docs `{{% examples %}}` /
`{{% example %}}` shortcodes.

Don't write those by hand. Write each example once in Pulumi YAML and generate
the rest:

1. Add a multi-document YAML file under the package's `examples/` directory
   (e.g. `provider/pkg/functions/examples/get_organization_role_examples.yaml`).
   Each document is one example: a Pulumi YAML program plus a `description`
   key. Its first line becomes the example's heading; any further lines
   become a paragraph under it.
2. Embed the generated `<name>.md` with `//go:embed` and append it to the
   type's `a.Describe(...)` text. See `provider/pkg/functions/org_roles.go`,
   including its `//go:generate` line. Each package needs only one
   `//go:generate` line; it converts every YAML file in `examples/`.
3. Run `make examples`. It builds the provider, puts it on PATH and runs
   `provider/tools/gen-examples`, which converts each example with
   `pulumi convert` into TypeScript, Python, Go, C# and Java. The target lives
   in `.mk/examples.mk` because ci-mgmt regenerates the `Makefile` and drops
   targets it doesn't own.
4. Regenerate the schema and SDKs as above.

`pulumi convert` drops YAML comments, so explain an example in its
`description` rather than in comments; split an example that needs more
explanation into several. It also writes Java enum values as strings, which
`gen-examples` rewrites into enum constants using the provider schema.

### Adding a New Resource

New `index:` resources use `infer`.
Use an existing `infer` resource such as
`provider/pkg/resources/team_access_token.go` as a template.

1. Create API client methods in `provider/pkg/pulumiapi/` (e.g., `teams.go`, `webhooks.go`)
2. Create the resource in `provider/pkg/resources/`: a resource struct plus
   input and state structs with `pulumi:"..."` tags, `Annotate` methods for
   descriptions, and the `infer.Custom*` CRUD interfaces
3. Register it with `infer.Resource(&resources.YourResource{})` in
   `provider/pkg/provider/provider.go`
4. Regenerate the schema and SDKs (see [Schema Changes](#schema-changes))
5. Add examples in `examples/` directory
6. **IMPORTANT**: Always create a YAML example for the new resource:
   - Add a `yaml-*` example directory in `examples/`
   - Create a `README.md` in the example directory that includes a link to the `pulumi convert` documentation (https://www.pulumi.com/docs/iac/cli/commands/pulumi_convert/) for converting the example to other programming languages
   - Register the example test in `examples/examples_yaml_test.go`
   - Test the YAML example before completing: `cd examples && go test -v -run TestYaml<ResourceName>Example -tags yaml -timeout 10m`
   - **Resource Type Names**: In Pulumi YAML, the `index:` module is optional and should be omitted for cleaner syntax:
     - ✅ Correct: `type: pulumiservice:Environment`
     - ✅ Correct: `type: pulumiservice:InsightsAccount`
     - ❌ Unnecessary: `type: pulumiservice:index:Environment`
     - ❌ Unnecessary: `type: pulumiservice:index:InsightsAccount`
   - **Organization Name Configuration**: When the resource requires an
     organization name, make it configurable for testing:
     - Add `organizationName` to the `config` section in `Pulumi.yaml` with
       a default value of `service-provider-test-org`
     - Use `${organizationName}` variable in resource properties instead of
       hardcoding the organization
     - Pass `organizationName: getOrgName()` in the test's `Config` map in
       `examples_yaml_test.go`
     - This allows tests to use the `PULUMI_TEST_OWNER` environment variable
       (e.g., `team-ce`) for different organizations

### Resource Interface

Resources implement `infer`'s interfaces (`infer.CustomCreate`,
`infer.CustomRead`, `infer.CustomUpdate`, `infer.CustomDelete`, and optionally
`infer.CustomCheck` and `infer.CustomDiff`). When a method needs information the
typed values can't carry, such as which elements of a map are secret, read the
untyped request with `infer.GetRawRequest` (see
`provider/pkg/resources/deployment_settings_resource.go`).

### Resource Methods

No resource in this provider exposes methods (e.g. `account.triggerScan()`).
The `infer` framework in `pulumi-go-provider` v1.7.0 has no resource-method
support, and the provider does not route the `Call` RPC. Adding a method would
require new plumbing in `provider/pkg/provider/provider.go`, so agree on the
approach with maintainers before starting. Background:
[Resource methods for Pulumi packages](https://www.pulumi.com/blog/resource-methods-for-pulumi-packages/).
Prefer an `infer.Function` invoke (see `provider/pkg/functions/`) when it can
do the job.

## API Client Architecture

The `pulumiapi` package provides HTTP client wrappers for the Pulumi Cloud REST API:

- `Client` - Base HTTP client with authentication and standard headers
- Individual files for each resource type (e.g., `teams.go`, `stack.go`, `webhooks.go`)
- All API calls use the standard headers: `X-Pulumi-Source: provider`, `Accept: application/vnd.pulumi+9`
- Authentication via Bearer token in `Authorization` header

## Release Process

Pulumi employees release by merging a release PR, which `gh workflow run release-pr -f version=auto` opens: it batches the changelog and carries the `auto-release` label and a `Release-Version:` marker. GitHub Actions then tags, publishes, and adds the changelog to the GitHub release. A release with `/release` on a PR, `@release-bot` or a pushed tag skips the batching, so `pulumiservice-release-notes.yml` batches the changelog after the release and opens a PR that applies it to `main`. The steps are in [RELEASING.md](RELEASING.md). Never merge a release PR or start a release without the user's explicit go-ahead: a release publishes to every package manager and can't be undone.

## Configuration

Provider accepts two configuration options:
- `accessToken` (env: `PULUMI_ACCESS_TOKEN`) - Pulumi Service access token
- `apiUrl` (env: `PULUMI_BACKEND_URL`) - Custom API URL for self-hosted instances

## Version Management

- Provider version is set via `PROVIDER_VERSION` environment variable or defaults to `1.0.0-alpha.0+dev`
- Version is injected into provider binary via LDFLAGS at build time
- The Pulumi CLI binary version used for SDK generation is automatically synced with the `github.com/pulumi/pulumi/pkg/v3` dependency version

## Linting

The Makefile references `.golangci.yml` but it may not exist in the repository root. The `make lint` command runs golangci-lint in three directories: `provider`, `sdk`, and `examples` with a 10-minute timeout.

**Important**: When linting the `examples/` directory, you must use the `--build-tags all` flag because the test files use build tags (yaml, nodejs, python, etc.):

```bash
cd examples && golangci-lint run --timeout 10m --build-tags all
```

Without the build tags, golangci-lint may report false positives about unused functions that are actually used in files with specific build tags.

## Go Style

`make lint` doesn't catch these, so check for them yourself in `provider/`:

- In tests, use `t.Context()`, not `context.Background()` or `context.TODO()`.
  It's cancelled when the test ends.
  Don't hold a context in a package-level variable.
- Write `any`, not `interface{}`.
- Take a pointer to a value with `new(v)` (Go 1.26), e.g. `new("prod")` or `new(TagOperatorExists)`.
  Don't add `ptr`/`strPtr` helpers.
- Use `maps.Copy` and `slices.Contains` instead of hand-written loops.
- Use `errors.AsType[*T](err)` instead of declaring a variable for `errors.As`.
- Don't switch `omitempty` to `omitzero` in `pulumiapi` structs.
  It changes the JSON sent to the API, and some endpoints reject a request without an empty nested object, such as `secretRotationRequest` on environment rotation schedules.
  Don't put `omitempty` on struct-valued fields either; `encoding/json` ignores it there.

## Terminology

- The package has two modules, as in the type token `<package>:<module>:<type>`: the `index` module (`pulumiservice:index:*`, the package root) and the `api` module (`pulumiservice:api:*`, including its submodules such as `api/esc`). Call them that in code, comments, docs, changelog entries and PRs. Never call `index` "v0" or "legacy", and don't call either module a "surface" or "namespace".

## Markdown Style

- Write each paragraph on one line. Don't hard-wrap Markdown.
- Much of this file and other older Markdown is still hard-wrapped. When you edit a hard-wrapped paragraph, join it onto one line, rather than leaving it partly wrapped.
- Number every item in an ordered list `1.`, so adding or reordering items doesn't renumber the rest.

## Debugging CI Failures

When investigating CI test failures:

1. **Use GitHub CLI to fetch logs**:
   ```bash
   gh run view <run_id> --log-failed
   gh api repos/pulumi/pulumi-pulumiservice/actions/jobs/<job_id>/logs | grep "error:"
   ```

2. **Check for API validation errors**: The Pulumi Cloud API may reject values that are defined in the schema but not yet implemented (e.g., "runner" token type in OIDC policies)

3. **Check for outdated test data**: Examples may contain hardcoded values like TLS certificate thumbprints that become stale when certificates are rotated

4. **Look for related issues across examples**: If one smoke program fails, check the other languages' smoke programs for the same issue

## Lessons Learned

### Test Coverage and Example Management

**ALWAYS audit existing test coverage before creating new tests or examples:**

1. **Check for composite examples first**: Some examples intentionally test multiple related resources together:
   - `yaml-schedules` tests DeploymentSchedule, DriftSchedule, TtlSchedule, EnvironmentRotationSchedule, and EnvironmentRotationSettings
   - `yaml-environments` tests Environment, EnvironmentVersionTag, and TeamEnvironmentPermission
   - `yaml-deployment-settings*` tests different DeploymentSettings configurations
   - Don't create duplicate examples for resources already covered in composite examples

2. **Understand the intent behind composite examples**: They exist to:
   - Show how related resources work together
   - Reduce maintenance burden (one example to update vs. many)
   - Test realistic usage patterns (resources are rarely used in isolation)
   - Avoid test duplication and longer CI times

3. **When to create a new example directory**:
   - ✅ Resource has NO existing example coverage
   - ✅ Resource represents a distinct use case not covered by composite examples
   - ❌ Resource is already tested in a composite example
   - ❌ Creating individual examples would duplicate existing coverage

4. **How to add test coverage for already-covered resources**:
   - Add test functions that point to existing composite examples
   - Example: Add `TestYamlDriftSchedule` that uses `yaml-schedules` directory
   - Don't create `yaml-drift-schedule/` if `yaml-schedules` already tests it

5. **Review existing test files**:
   - Check `examples/examples_yaml_test.go` for existing YAML tests
   - Check other language test files (nodejs, python, go, dotnet, java)
   - Use `grep -r "TestYaml.*Schedule" examples/` to find related tests

### CHANGELOG Best Practices

**DO NOT add changelog fragments for test-only changes:**

- ❌ "Added YAML integration tests for 9 resources"
- ❌ "Fixed flaky test in TeamEnvironmentPermission"
- ❌ "Migrated tests from integration.ProgramTest to pulumitest"
- ✅ "Added StackTags resource for managing multiple stack tags" (new user-facing feature)
- ✅ "Fixed drift in OIDC Issuer policies order" (user-facing bug fix)

**Rationale**: Tests are infrastructure for maintainers, not features for users. The CHANGELOG documents user-facing changes only.

### Interpreting Issue Requirements

**Don't take issue descriptions literally without understanding context:**

1. **"Create dedicated example"** might mean:
   - "Add a dedicated test function" (not a new directory)
   - "Add focused documentation" (not a separate example)
   - "Extract into separate example" (only if current example is too complex)

2. **Always ask**: "Is this adding value or just duplication?"
   - If the resource is already tested elsewhere, link to it instead
   - If the example is already comprehensive, reference it instead
   - If creating work that will need ongoing maintenance, question if it's necessary

3. **Check with the team**: If an issue seems to request duplication, ask for clarification before implementing

### Code Review Feedback

**When reviewers question changes, they're often seeing duplication you missed:**

- "How is this different from X?" usually means "This duplicates X, please remove it"
- "Why are we changing Y?" usually means "This change seems unnecessary"
- Don't be defensive - reviewers have broader context and catch things you missed

**Respond to review feedback by**:

1. Acknowledging the feedback
2. Analyzing why you made the change
3. Fixing the issue (removing duplicates, reverting unnecessary changes)
4. Learning the pattern to avoid repeating the mistake
