# Releasing

This document is for maintainers at Pulumi, who publish releases. To contribute a change, see [CONTRIBUTING.md](./CONTRIBUTING.md).

There are two ways to release:

- **[Release PR](#release-pr)** (preferred): run `gh workflow run release-pr -f version=auto`, review the PR it opens, and merge it. You review the release notes before the release, and GitHub Actions does the rest.
- **[Without a release PR](#releasing-without-a-release-pr)**: `/release` on a PR, `@release-bot`, or a pushed tag. Quicker, but the changelog is batched after the release, and a follow-up PR applies it to `main`.

## Release PR

1. Start the [`release-pr`](./.github/workflows/pulumiservice-release-pr.yml) workflow: `gh workflow run release-pr -f version=auto`, or from the Actions tab. `auto` picks the version from the pending fragments: a minor bump for improvements or breaking changes, a patch bump for bug fixes only. Pass a version such as `v1.11.0` to choose it yourself. [Compatibility](ARCHITECTURE.md#compatibility) says which breaking changes ship in a minor release and which wait for a major version.
1. The workflow batches the changelog and opens a `Release vX.Y.Z` PR with the `auto-release` label and a `Release-Version: vX.Y.Z` marker. It stops instead if a `Batch the changelog for vX.Y.Z` PR is still open, because batching before that PR merges would list its entries under two versions.
1. Review the notes in the PR. To change them, edit `.changes/vX.Y.Z.md` on its branch and run `changie merge`.
1. Wait for the required `Sentinel` check from `run-acceptance-tests.yml`, then merge.
1. After the merge:
   - [`pulumiservice-tag-api-release.yml`](./.github/workflows/pulumiservice-tag-api-release.yml) pushes the tag `vX.Y.Z` from a GitHub App installation token. The tag push triggers `release.yml`, which builds, tests and publishes to all package managers.
   - The `finalize` job in `pulumiservice-tag-api-release.yml` waits for the GitHub release, marks it `--latest`, and dispatches a docs rebuild to `pulumi/registry`.
   - [`pulumiservice-release-notes.yml`](./.github/workflows/pulumiservice-release-notes.yml) adds `.changes/vX.Y.Z.md` to the top of the GitHub release body, above the schema summary and the generated list of PRs. If it didn't run, start it by hand with the version as input.
1. Check that the version is on the [Releases](https://github.com/pulumi/pulumi-pulumiservice/releases) page, marked latest, with its changelog at the top.

To open a release PR by hand, run `changie batch vX.Y.Z && changie merge` on a branch from `main`, commit the result, and open a PR with the `auto-release` and `impact/no-changelog-required` labels and a `Release-Version: vX.Y.Z` marker anywhere in its body. Markdown emphasis is stripped before matching, so `**Release-Version: v1.2.3**` works. The `changelog / release-pr` check fails unless the marker matches the batched version and `.changes/unreleased/` is empty.

### Releasing new API resources

`pulumiservice:api:*` resources are generated from the Pulumi Cloud OpenAPI spec. The [`refresh-api-spec`](./.github/workflows/pulumiservice-refresh-api-spec.yml) workflow opens a PR that regenerates them and adds a changelog fragment for each new resource. When no resource is new, the PR needs no manual steps.

When run with a version, the workflow also makes its PR a release PR: it batches the changelog for a stable version, and adds the `auto-release` label and the `Release-Version:` marker. It opens a PR only when the spec has changed; otherwise use `release-pr`. To change the release notes, edit `.changes/<version>.md` on its branch and run `changie merge`. Re-running the workflow force-pushes the branch, so make edits after the last run.

### Prereleases

A prerelease doesn't batch the changelog, so `release-pr` doesn't handle it. Open a PR by hand with the `auto-release` label and a `Release-Version: vX.Y.Z-alpha.N` marker. The fragments stay unreleased until the next stable release. `prerelease.yml` publishes the packages but creates no GitHub release.

## Releasing without a release PR

Each of these tags the release through release-bot or a tag push, without batching the changelog first:

- **`/release` on a PR.** Comment `/release patch`, `/release minor` or `/release vX.Y.Z` on a PR before it merges. The PR gets a `needs-release/*` label, and after it merges, the `main` build asks release-bot to tag the release. Don't use `/release major`: a major version also needs a new Go module path, so it's planned separately (see [Compatibility](ARCHITECTURE.md#compatibility)).
- **`@release-bot`** in #release-ops.
- **A tag you push yourself.**

The release is published, marked latest and the registry docs rebuilt as for a release PR. Because the changelog wasn't batched before the tag, `pulumiservice-release-notes.yml` batches the fragments in the tagged commit, adds them to the release body, and opens a `Batch the changelog for vX.Y.Z` PR that applies them to `main`. Approve that PR if it's waiting for a review; it merges itself once its checks pass. If the workflow fails, it opens a `Changelog not updated for vX.Y.Z` issue.
