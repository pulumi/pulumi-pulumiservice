import * as pulumi from "@pulumi/pulumi";
import * as pulumiservice from "@pulumi/pulumiservice";

const config = new pulumi.Config();

const github = new pulumiservice.GitHubAppInstallation("github", {
    organizationName: config.require("organizationName"),
    githubAccount: config.require("githubAccount"),
}, {
    customTimeouts: { create: "15m" },
});

export const integrationId = github.integrationId;
export const installationId = github.installationId;
export const accountName = github.accountName;
