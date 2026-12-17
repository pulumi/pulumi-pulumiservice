# Contributing to Pulumi Service Provider

First, thanks for contributing to Pulumi Service Provider and helping make it better. We appreciate the help!
This repository is one of many across the Pulumi ecosystem and we welcome contributions to them all.

This guide covers proposing, building, testing and submitting a change, for anyone who contributes, whether or not you work at Pulumi.

## Code of Conduct

Please make sure to read and observe our [Contributor Code of Conduct](./CODE-OF-CONDUCT.md).

## Communications

You are welcome to join the [Pulumi Community Slack](https://slack.pulumi.com/) for questions and a community of like-minded folks.
We discuss features and file bugs on GitHub via [Issues](https://github.com/pulumi/pulumi-pulumiservice/issues) as well as [Discussions](https://github.com/pulumi/pulumi-pulumiservice/discussions).

### Issues

Feel free to pick up any existing issue that looks interesting to you or fix a bug you stumble across while using Pulumi Service Provider. No matter the size, we welcome all improvements.

### Feature Work

For larger features, we'd appreciate it if you open a [new issue](https://github.com/pulumi/pulumi-pulumiservice/issues/new) before investing a lot of time so we can discuss the feature together.
Please also be sure to browse [current issues](https://github.com/pulumi/pulumi-pulumiservice/issues) to make sure your issue is unique, to lighten the triage burden on our maintainers.
Finally, please limit your pull requests to contain only one feature at a time. Separating feature work into individual pull requests helps speed up code review and reduces the barrier to merge.

## Developing

Here's a quick list of helpful make commands:

1. `make ensure`, which restores/installs any build dependencies
1. `make build`, which generates models from provider's `schema.json`, builds the provider and builds all SDKs into the `sdk` folder
1. `make install`, which installs Pulumi Service Provider

## Testing

Ideally, every change should include unit tests, and every new resource a matching example in the `examples` folder.

Write examples in Pulumi YAML: `examples/yaml-*` for the `index` module and `examples/api/<name>/yaml/` for the `api` module. Every SDK is generated from the same schema and wraps the same provider, so a resource tested in YAML doesn't need a copy in each language. Each other language has two smoke programs instead:

- `examples/<lang>-smoke` creates an environment from a string asset, an org access token whose value is a secret output, and reads the environment back with an invoke.
- `examples/<lang>-api-smoke` creates an `api` module role, whose `details` input and output are `Any`-typed, and an agent pool from the nested `api/agents` module, whose token is a secret output.

Add a non-YAML test only when a resource adds an input or output shape that those programs don't cover.

Example tests use [`pulumitest`](https://github.com/pulumi/providertest/tree/main/pulumitest).

### `api` examples

`TestApi` in `examples/examples_api_test.go` runs every `api` example. Register each example directory in its `apiCases` table, or `TestEveryApiResourceHasExample` fails. That test also fails for an `api` resource that no example declares, unless `resourceExampleWaivers` in `provider/pkg/cloud/example_coverage_test.go` lists it with a reason.

By default, `TestApi` runs an example through `up`, a preview and a refresh that must both find no changes, and `destroy`. Set `UpdateOverrides` to run a second `up` with changed config, which exercises the resource's update. Set `PreviewOnly` when a real create is blocked or unsafe in the shared test org, with a comment that says why. To list the `api` resources that only run a preview, run `go test ./pkg/cloud -run TestEveryApiResourceHasExample -v` in `provider/`.

To run the `api` examples, or one of them:

```bash
cd examples
PULUMI_TEST_OWNER=<your-org> go test -tags api -run TestApi -v -timeout 30m .
PULUMI_TEST_OWNER=<your-org> go test -tags api -run 'TestApi/webhooks$' -v .
```

### Shared test org

Every CI test suite (`test`, the acceptance tests and the `api` tests), on every PR, creates real resources in one org: `service-provider-test-org` on `https://api.pulumi-staging.io`. Runs from different PRs overlap, so tests must not assume they have the org to themselves:

- Give every resource a name with a random suffix (`generateRandomFiveDigits()` in `examples/examples_utils_test.go`), so concurrent runs and resources leaked by failed runs can't collide.
- Avoid org-wide singletons. For example, an OIDC issuer URL can be registered only once per org, so two runs that both register `https://api.pulumi.com/oidc` conflict.

The `api` test suite starts with a sweeper (`examples/sweep_api_test.go`) that deletes resources leaked by earlier runs. It deletes a resource only if all of these hold:

- Its name, or for an environment its project, starts with one of the test prefixes in `shouldSweep`, such as `api-`, `test-` or `org-webhook-`.
- It was last modified more than 3 hours ago (`sweepMinAge`), longer than any test run, so it can't belong to a run still in progress.
- Its type's list endpoint returns a timestamp: OIDC issuers, roles, ESC environments, agent pools and organization tokens.

Webhooks, teams, policy groups and template sources have no timestamp, so the sweeper deletes them only when `PULUMITEST_SWEEP_UNDATED=1` is set, regardless of age. Use it for manual cleanup only, when nothing else is running against the org. Set `PULUMITEST_SKIP_SWEEP=1` to skip the sweeper entirely.

The sweeper targets `PULUMI_TEST_OWNER`. If you run `go test -tags api` locally against your own org, it deletes anything there whose name matches a test prefix, including resources you made by hand. Set `PULUMITEST_SKIP_SWEEP=1` if that org has anything you want to keep.

You should also test changes manually using a Pulumi program that uses the updated SDKs. Here are some language-specific hints:

### .NET

- To import generated Nuget package, use this command inside your Pulumi program
  - `dotnet add package Pulumi.PulumiService -s {your path}/pulumi-pulumiservice/sdk/dotnet/bin/Debug/ -v X.XX.XX`

## Submitting a Pull Request

For contributors we use the [standard fork based workflow](https://gist.github.com/Chaser324/ce0505fbed06b947d962): Fork this repository, create a topic branch, and when ready, open a pull request from your fork.

We require a changelog entry for all user-facing PRs. `CHANGELOG.md` is generated by [changie](https://changie.dev), so don't edit it directly. Instead, run `changie new` and commit the file it writes to `.changes/unreleased/`. It asks for the kind of change, a description written for users, and an optional issue or PR number to link. For other PRs, such as test, CI or docs changes, apply the `impact/no-changelog-required` label instead.

changie is pinned in `mise.toml`, so `mise install` installs it.

If your change breaks the `index` module, read [Compatibility](ARCHITECTURE.md#compatibility) first: most such changes wait for the next major version.

### Pulumi employees

Pulumi employees have write access to Pulumi repositories and should push directly to branches rather than forking the repository. Tests can run directly without approval for PRs based on branches rather than forks.

Please ensure that you nest your branches under a unique identifier such as your name (e.g. `pulumipus/cool_feature`).

To publish a release, see [RELEASING.md](./RELEASING.md).

## Getting Help

For questions about contributing, ask in the `#contribute` channel on the [Pulumi Community Slack](https://slack.pulumi.com/), where members of the Pulumi community and the Pulumi team can help.
