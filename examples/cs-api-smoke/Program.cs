using System.Collections.Generic;
using Pulumi;
using Pulumi.PulumiService.Api;
using Pulumi.PulumiService.Api.Agents;

return await Deployment.RunAsync(() =>
{
    var config = new Pulumi.Config();
    var org = config.Require("organizationName");
    var name = "test-api-smoke-cs-" + config.Require("digits");

    var role = new Role("role", new RoleArgs
    {
        OrgName = org,
        Name = name,
        Description = "Created by the cs-api-smoke example.",
        UxPurpose = "role",
        Details = new Dictionary<string, object>
        {
            ["__type"] = "PermissionDescriptorAllow",
            ["permissions"] = new[] { "stack:read" },
        },
    });

    var pool = new Pool("pool", new PoolArgs
    {
        OrgName = org,
        Name = name,
        Description = "Created by the cs-api-smoke example.",
    });

    return new Dictionary<string, object?>
    {
        ["roleName"] = role.Name,
        ["roleDetails"] = role.Details,
        ["poolTokenValue"] = pool.TokenValue,
    };
});
