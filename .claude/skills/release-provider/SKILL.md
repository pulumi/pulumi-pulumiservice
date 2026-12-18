---
name: release-provider
description: Open a release PR for the Pulumi Service Provider with the release-pr workflow, after the user confirms the version and notes. Stops once the PR is open; never merges or tags.
disable-model-invocation: true
---

# Release the provider

Open a release PR for pulumi/pulumi-pulumiservice and hand it to the user. Merging that PR publishes the release to every package manager and can't be undone, so this skill stops once the PR is open. [RELEASING.md](../../../RELEASING.md) describes the whole process.

Never do any of these, even if asked during this skill. Tell the user to do them themselves:

- Merge the release PR or enable auto-merge on it.
- Comment `/release` on a PR, message `@release-bot`, or push a tag.
- Start the `release-pr` workflow before the user has confirmed the version.

## Steps

1. Check that nothing blocks the release:
   - `gh pr list --repo pulumi/pulumi-pulumiservice --state open --json number,title,headRefName -q '.[] | select(.headRefName | startswith("changelog/") or startswith("release/"))'`. A `changelog/*` PR must merge before a new release. A `release/*` PR means a release PR is already open: give the user its link and stop.
   - On an up-to-date `main`, list `.changes/unreleased/*.yaml`. If there are none, there's nothing to release: say so and stop.
1. Show the user what would ship:
   - The output of `mise exec -- changie batch auto --dry-run`, which is the release notes.
   - The version from `mise exec -- changie next auto`. Improvements and breaking changes give a minor bump, bug fixes only a patch bump. Never propose a major version: it also needs a new Go module path, so it's planned separately (see Compatibility in `ARCHITECTURE.md`).
1. Ask the user to confirm the version, or give another `vX.Y.Z`. Wait for their answer.
1. Run `gh workflow run release-pr --repo pulumi/pulumi-pulumiservice -f version=<confirmed version>`. Pass the exact version, not `auto`, so it can't differ from what the user approved.
1. Get the run's ID with `gh run list --repo pulumi/pulumi-pulumiservice --workflow release-pr --limit 1 --json databaseId -q '.[0].databaseId'`, and wait for it with `gh run watch <id> --repo pulumi/pulumi-pulumiservice --exit-status`. If it fails, show the error from `gh run view <id> --repo pulumi/pulumi-pulumiservice --log-failed` and stop.
1. Find the PR with `gh pr list --repo pulumi/pulumi-pulumiservice --head release/<version> --json url,number`. Give the user its link, and tell them:
   - To change the notes, edit `.changes/<version>.md` on the `release/<version>` branch and run `changie merge`.
   - Merging it, once reviewed and `Sentinel` passes, publishes the release.
