import pulumi
import pulumi_pulumiservice as pulumiservice

config = pulumi.Config()
org = config.require("organizationName")
name = "test-api-smoke-py-" + config.require("digits")

role = pulumiservice.api.Role(
    "role",
    org_name=org,
    name=name,
    description="Created by the py-api-smoke example.",
    ux_purpose="role",
    details={
        "__type": "PermissionDescriptorAllow",
        "permissions": ["stack:read"],
    },
)

pool = pulumiservice.api.agents.Pool(
    "pool",
    org_name=org,
    name=name,
    description="Created by the py-api-smoke example.",
)

pulumi.export("roleName", role.name)
pulumi.export("roleDetails", role.details)
pulumi.export("poolTokenValue", pool.token_value)
