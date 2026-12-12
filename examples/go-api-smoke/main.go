package main

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"

	"github.com/pulumi/pulumi-pulumiservice/sdk/go/pulumiservice/api"
	"github.com/pulumi/pulumi-pulumiservice/sdk/go/pulumiservice/api/agents"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		conf := config.New(ctx, "")
		org := conf.Require("organizationName")
		name := "test-api-smoke-go-" + conf.Require("digits")

		role, err := api.NewRole(ctx, "role", &api.RoleArgs{
			OrgName:     pulumi.String(org),
			Name:        pulumi.String(name),
			Description: pulumi.String("Created by the go-api-smoke example."),
			UxPurpose:   pulumi.String("role"),
			Details: pulumi.Any(map[string]any{
				"__type":      "PermissionDescriptorAllow",
				"permissions": []string{"stack:read"},
			}),
		})
		if err != nil {
			return err
		}

		pool, err := agents.NewPool(ctx, "pool", &agents.PoolArgs{
			OrgName:     pulumi.String(org),
			Name:        pulumi.String(name),
			Description: pulumi.String("Created by the go-api-smoke example."),
		})
		if err != nil {
			return err
		}

		ctx.Export("roleName", role.Name)
		ctx.Export("roleDetails", role.Details)
		ctx.Export("poolTokenValue", pool.TokenValue)
		return nil
	})
}
