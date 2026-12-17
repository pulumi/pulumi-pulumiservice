# GitHub App Installation Example (TypeScript)

This example installs the Pulumi GitHub App on the GitHub account in `githubAccount` and links the installation to the organization.

If the organization already has an integration for the account, `pulumi up` adopts it. Otherwise `pulumi up` logs an installation URL and waits up to 15 minutes for someone to install the app from it. Run `pulumi up --non-interactive` to see the URL as soon as it's logged.

Destroying the stack uninstalls the app from GitHub.
