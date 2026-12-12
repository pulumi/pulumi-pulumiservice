package com.pulumi.example.apismoke;

import com.pulumi.Pulumi;
import com.pulumi.pulumiservice.api.Role;
import com.pulumi.pulumiservice.api.RoleArgs;
import com.pulumi.pulumiservice.api_agents.Pool;
import com.pulumi.pulumiservice.api_agents.PoolArgs;
import java.util.List;
import java.util.Map;

public class App {
    public static void main(String[] args) {
        Pulumi.run(ctx -> {
            var org = ctx.config().require("organizationName");
            var name = "test-api-smoke-java-" + ctx.config().require("digits");

            var role = new Role("role", RoleArgs.builder()
                    .orgName(org)
                    .name(name)
                    .description("Created by the java-api-smoke example.")
                    .uxPurpose("role")
                    .details(Map.of(
                            "__type", "PermissionDescriptorAllow",
                            "permissions", List.of("stack:read")))
                    .build());

            var pool = new Pool("pool", PoolArgs.builder()
                    .orgName(org)
                    .name(name)
                    .description("Created by the java-api-smoke example.")
                    .build());

            ctx.export("roleName", role.name());
            ctx.export("roleDetails", role.details());
            ctx.export("poolTokenValue", pool.tokenValue());
        });
    }
}
