import * as pulumi from "@pulumi/pulumi";
import * as pulumiservice from "@pulumi/pulumiservice";

const config = new pulumi.Config();
const org = config.require("organizationName");
const name = "test-api-smoke-ts-" + config.require("digits");

const role = new pulumiservice.api.Role("role", {
    orgName: org,
    name: name,
    description: "Created by the ts-api-smoke example.",
    uxPurpose: "role",
    details: {
        __type: "PermissionDescriptorAllow",
        permissions: ["stack:read"],
    },
});

const pool = new pulumiservice.api.agents.Pool("pool", {
    orgName: org,
    name: name,
    description: "Created by the ts-api-smoke example.",
});

export const roleName = role.name;
export const roleDetails = role.details;
export const poolTokenValue = pool.tokenValue;
