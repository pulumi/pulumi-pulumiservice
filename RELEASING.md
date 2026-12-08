# Releasing

This document is for maintainers at Pulumi, who publish releases. To contribute a change, see [CONTRIBUTING.md](./CONTRIBUTING.md).

There are two ways to release:

- **[Release PR](#release-pr)** (preferred): batch the changelog in a PR and merge it. You review the release notes before the release, and GitHub Actions does the rest. The [`refresh-api-spec`](#releasing-new-api-resources) workflow can open this PR for you.
- **[`@release-bot` or a pushed tag](#releasing-with-release-bot-or-a-tag)**: quicker to start, but the changelog is batched after the release, and someone has to approve a follow-up PR that applies it to `main`.

## Release PR

1. Check that no `Batch the changelog for vX.Y.Z` PR is open, and wait for any that is to merge. Until it does, the fragments from a [release made without a release PR](#releasing-with-release-bot-or-a-tag) are still in `.changes/unreleased/`, and batching them again lists them under two versions.
1. Pick the version. `changie batch auto --dry-run` shows the version the fragments imply: a minor bump for improvements or breaking changes, a patch bump for bug fixes only. Breaking changes ship in minor releases, because a major version would need a new Go module path.
1. On a branch from `main`, run `changie batch vX.Y.Z && changie merge`. This writes `.changes/vX.Y.Z.md`, deletes the fragments, and regenerates `CHANGELOG.md`. Commit the result.
1. Open a PR with the `auto-release` label and a `Release-Version: vX.Y.Z` marker anywhere in its body. Markdown emphasis is stripped before matching, so `**Release-Version: v1.2.3**` works. The `changelog / release-pr` check fails unless the marker matches the batched version and `.changes/unreleased/` is empty.
1. Wait for the required `Sentinel` check from `run-acceptance-tests.yml`, then merge.
1. After the merge:
   - [`pulumiservice-tag-api-release.yml`](./.github/workflows/pulumiservice-tag-api-release.yml) pushes the tag `vX.Y.Z` from a GitHub App installation token. The tag push triggers `release.yml`, which builds, tests and publishes to all package managers.
   - Its `finalize` job waits for the GitHub release, marks it `--latest`, and dispatches a docs rebuild to `pulumi/registry`.
   - [`pulumiservice-release-notes.yml`](./.github/workflows/pulumiservice-release-notes.yml) adds `.changes/vX.Y.Z.md` to the top of the GitHub release body, above the schema summary and the generated list of PRs. If it didn't run, start it by hand with the version as input.
1. Check that the version is on the [Releases](https://github.com/pulumi/pulumi-pulumiservice/releases) page, marked latest, with its changelog at the top.

### Releasing new API resources

`pulumiservice:api:*` resources are generated from the Pulumi Cloud OpenAPI spec. The [`refresh-api-spec`](./.github/workflows/pulumiservice-refresh-api-spec.yml) workflow opens a PR that regenerates them and adds a changelog fragment for each new resource. When no resource is new, the PR needs no manual steps.

Run with a version, the workflow does steps 3 and 4 for you: the PR is labeled `auto-release` with the `Release-Version:` marker, and for a stable version the workflow also batches the changelog. To change the release notes, edit `.changes/<version>.md` on its branch and run `changie merge`. Re-running the workflow force-pushes the branch, so make edits after the last run.

### Prereleases

For a prerelease, skip steps 2 and 3 and use a `Release-Version: vX.Y.Z-alpha.N` marker. The fragments stay unreleased until the next stable release. `prerelease.yml` publishes the packages but creates no GitHub release.

## Releasing with `@release-bot` or a tag

A release with `@release-bot` in #release-ops, or a tag you push yourself, also publishes the release, marks it latest and rebuilds the registry docs. Its changelog isn't batched before the tag, so `pulumiservice-release-notes.yml` batches the fragments in the tagged commit, adds them to the release body, and opens a `Batch the changelog for vX.Y.Z` PR that applies them to `main`. Approve that PR if it's waiting for a review; it merges itself once its checks pass. If the workflow fails, it opens a `Changelog not updated for vX.Y.Z` issue.

## `Sentinel` and changelog-only PRs

`run-acceptance-tests.yml` skips PRs that change only `CHANGELOG.md`, and then the required `Sentinel` check never reports. A release PR also changes files under `.changes/`, so it isn't skipped. Commenting `/run-acceptance-tests` doesn't help on a skipped PR: a comment-triggered run writes `Sentinel` to the tip of `main` instead of the PR's commit.
