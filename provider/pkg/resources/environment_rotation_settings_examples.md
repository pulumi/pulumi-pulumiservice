{{% examples %}}
## Example Usage

{{% example %}}
### Rotate an environment's secrets as a service principal

The service principal gets `environment-write` on the environment, which includes `environment:rotate`, before the environment's rotations select it. The rotation schedule depends on the settings, so Pulumi Cloud accepts it, and so destroying the program deletes the schedule before clearing the selection.

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as pulumiservice from "@pulumi/pulumiservice";

const environment = new pulumiservice.Environment("environment", {
    organization: "my-org",
    project: "my-project",
    name: "my-environment",
    yaml: new pulumi.asset.StringAsset(`values:
  myKey: myValue`),
});
const rotator = new pulumiservice.ServicePrincipal("rotator", {
    organizationName: "my-org",
    name: "secret-rotator",
});
const rotatorAccess = new pulumiservice.OrganizationMemberEntityAccess("rotatorAccess", {
    organizationName: "my-org",
    username: rotator.login,
    entityType: "environment",
    entityName: pulumi.interpolate`${environment.project}/${environment.name}`,
    permission: "environment-write",
});
const rotationSettings = new pulumiservice.EnvironmentRotationSettings("rotationSettings", {
    organization: environment.organization,
    project: environment.project,
    environment: environment.name,
    servicePrincipal: {
        login: rotator.login,
    },
}, {
    dependsOn: [rotatorAccess],
});
const weeklyRotation = new pulumiservice.EnvironmentRotationSchedule("weeklyRotation", {
    organization: environment.organization,
    project: environment.project,
    environment: environment.name,
    scheduleCron: "0 0 * * 0",
}, {
    dependsOn: [rotationSettings],
});
```

```python
import pulumi
import pulumi_pulumiservice as pulumiservice

environment = pulumiservice.Environment("environment",
    organization="my-org",
    project="my-project",
    name="my-environment",
    yaml=pulumi.StringAsset("""values:
  myKey: myValue"""))
rotator = pulumiservice.ServicePrincipal("rotator",
    organization_name="my-org",
    name="secret-rotator")
rotator_access = pulumiservice.OrganizationMemberEntityAccess("rotatorAccess",
    organization_name="my-org",
    username=rotator.login,
    entity_type="environment",
    entity_name=pulumi.Output.all(
        project=environment.project,
        name=environment.name
).apply(lambda resolved_outputs: f"{resolved_outputs['project']}/{resolved_outputs['name']}")
,
    permission="environment-write")
rotation_settings = pulumiservice.EnvironmentRotationSettings("rotationSettings",
    organization=environment.organization,
    project=environment.project,
    environment=environment.name,
    service_principal={
        "login": rotator.login,
    },
    opts = pulumi.ResourceOptions(depends_on=[rotator_access]))
weekly_rotation = pulumiservice.EnvironmentRotationSchedule("weeklyRotation",
    organization=environment.organization,
    project=environment.project,
    environment=environment.name,
    schedule_cron="0 0 * * 0",
    opts = pulumi.ResourceOptions(depends_on=[rotation_settings]))
```

```go
package main

import (
	"fmt"

	"github.com/pulumi/pulumi-pulumiservice/sdk/go/pulumiservice"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		environment, err := pulumiservice.NewEnvironment(ctx, "environment", &pulumiservice.EnvironmentArgs{
			Organization: pulumi.String("my-org"),
			Project:      pulumi.String("my-project"),
			Name:         pulumi.String("my-environment"),
			Yaml:         pulumi.NewStringAsset("values:\n  myKey: myValue"),
		})
		if err != nil {
			return err
		}
		rotator, err := pulumiservice.NewServicePrincipal(ctx, "rotator", &pulumiservice.ServicePrincipalArgs{
			OrganizationName: pulumi.String("my-org"),
			Name:             pulumi.String("secret-rotator"),
		})
		if err != nil {
			return err
		}
		rotatorAccess, err := pulumiservice.NewOrganizationMemberEntityAccess(ctx, "rotatorAccess", &pulumiservice.OrganizationMemberEntityAccessArgs{
			OrganizationName: pulumi.String("my-org"),
			Username:         rotator.Login,
			EntityType:       pulumi.String("environment"),
			EntityName: pulumi.All(environment.Project, environment.Name).ApplyT(func(_args []interface{}) (string, error) {
				project := _args[0].(string)
				name := _args[1].(string)
				return fmt.Sprintf("%v/%v", project, name), nil
			}).(pulumi.StringOutput),
			Permission: pulumi.String("environment-write"),
		})
		if err != nil {
			return err
		}
		rotationSettings, err := pulumiservice.NewEnvironmentRotationSettings(ctx, "rotationSettings", &pulumiservice.EnvironmentRotationSettingsArgs{
			Organization: environment.Organization,
			Project:      environment.Project,
			Environment:  environment.Name,
			ServicePrincipal: &pulumiservice.EnvironmentRotationServicePrincipalArgs{
				Login: rotator.Login,
			},
		}, pulumi.DependsOn([]pulumi.Resource{
			rotatorAccess,
		}))
		if err != nil {
			return err
		}
		_, err = pulumiservice.NewEnvironmentRotationSchedule(ctx, "weeklyRotation", &pulumiservice.EnvironmentRotationScheduleArgs{
			Organization: environment.Organization,
			Project:      environment.Project,
			Environment:  environment.Name,
			ScheduleCron: pulumi.String("0 0 * * 0"),
		}, pulumi.DependsOn([]pulumi.Resource{
			rotationSettings,
		}))
		if err != nil {
			return err
		}
		return nil
	})
}
```

```csharp
using System.Collections.Generic;
using System.Linq;
using Pulumi;
using PulumiService = Pulumi.PulumiService;

return await Deployment.RunAsync(() => 
{
    var environment = new PulumiService.Environment("environment", new()
    {
        Organization = "my-org",
        Project = "my-project",
        Name = "my-environment",
        Yaml = new StringAsset(@"values:
  myKey: myValue"),
    });

    var rotator = new PulumiService.ServicePrincipal("rotator", new()
    {
        OrganizationName = "my-org",
        Name = "secret-rotator",
    });

    var rotatorAccess = new PulumiService.OrganizationMemberEntityAccess("rotatorAccess", new()
    {
        OrganizationName = "my-org",
        Username = rotator.Login,
        EntityType = "environment",
        EntityName = Output.Tuple(environment.Project, environment.Name).Apply(values =>
        {
            var project = values.Item1;
            var name = values.Item2;
            return $"{project}/{name}";
        }),
        Permission = "environment-write",
    });

    var rotationSettings = new PulumiService.EnvironmentRotationSettings("rotationSettings", new()
    {
        Organization = environment.Organization,
        Project = environment.Project,
        Environment = environment.Name,
        ServicePrincipal = new PulumiService.Inputs.EnvironmentRotationServicePrincipalArgs
        {
            Login = rotator.Login,
        },
    }, new CustomResourceOptions
    {
        DependsOn =
        {
            rotatorAccess,
        },
    });

    var weeklyRotation = new PulumiService.EnvironmentRotationSchedule("weeklyRotation", new()
    {
        Organization = environment.Organization,
        Project = environment.Project,
        Environment = environment.Name,
        ScheduleCron = "0 0 * * 0",
    }, new CustomResourceOptions
    {
        DependsOn =
        {
            rotationSettings,
        },
    });

});
```

```java
package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.pulumiservice.Environment;
import com.pulumi.pulumiservice.EnvironmentArgs;
import com.pulumi.pulumiservice.ServicePrincipal;
import com.pulumi.pulumiservice.ServicePrincipalArgs;
import com.pulumi.pulumiservice.OrganizationMemberEntityAccess;
import com.pulumi.pulumiservice.OrganizationMemberEntityAccessArgs;
import com.pulumi.pulumiservice.EnvironmentRotationSettings;
import com.pulumi.pulumiservice.EnvironmentRotationSettingsArgs;
import com.pulumi.pulumiservice.inputs.EnvironmentRotationServicePrincipalArgs;
import com.pulumi.pulumiservice.EnvironmentRotationSchedule;
import com.pulumi.pulumiservice.EnvironmentRotationScheduleArgs;
import com.pulumi.asset.StringAsset;
import com.pulumi.resources.CustomResourceOptions;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Map;
import java.io.File;
import java.nio.file.Files;
import java.nio.file.Paths;

public class App {
    public static void main(String[] args) {
        Pulumi.run(App::stack);
    }

    public static void stack(Context ctx) {
        var environment = new Environment("environment", EnvironmentArgs.builder()
            .organization("my-org")
            .project("my-project")
            .name("my-environment")
            .yaml(new StringAsset("""
values:
  myKey: myValue            """))
            .build());

        var rotator = new ServicePrincipal("rotator", ServicePrincipalArgs.builder()
            .organizationName("my-org")
            .name("secret-rotator")
            .build());

        var rotatorAccess = new OrganizationMemberEntityAccess("rotatorAccess", OrganizationMemberEntityAccessArgs.builder()
            .organizationName("my-org")
            .username(rotator.login())
            .entityType("environment")
            .entityName(Output.tuple(environment.project(), environment.name()).applyValue(values -> {
                var project = values.t1;
                var name = values.t2;
                return String.format("%s/%s", project,name);
            }))
            .permission("environment-write")
            .build());

        var rotationSettings = new EnvironmentRotationSettings("rotationSettings", EnvironmentRotationSettingsArgs.builder()
            .organization(environment.organization())
            .project(environment.project())
            .environment(environment.name())
            .servicePrincipal(EnvironmentRotationServicePrincipalArgs.builder()
                .login(rotator.login())
                .build())
            .build(), CustomResourceOptions.builder()
                .dependsOn(rotatorAccess)
                .build());

        var weeklyRotation = new EnvironmentRotationSchedule("weeklyRotation", EnvironmentRotationScheduleArgs.builder()
            .organization(environment.organization())
            .project(environment.project())
            .environment(environment.name())
            .scheduleCron("0 0 * * 0")
            .build(), CustomResourceOptions.builder()
                .dependsOn(rotationSettings)
                .build());

    }
}
```

```yaml
resources:
  environment:
    type: pulumiservice:Environment
    properties:
      organization: my-org
      project: my-project
      name: my-environment
      yaml:
        fn::stringAsset: |-
          values:
            myKey: myValue
  rotator:
    type: pulumiservice:ServicePrincipal
    properties:
      organizationName: my-org
      name: secret-rotator
  rotatorAccess:
    type: pulumiservice:OrganizationMemberEntityAccess
    properties:
      organizationName: my-org
      username: ${rotator.login}
      entityType: environment
      entityName: ${environment.project}/${environment.name}
      permission: environment-write
  rotationSettings:
    type: pulumiservice:EnvironmentRotationSettings
    properties:
      organization: ${environment.organization}
      project: ${environment.project}
      environment: ${environment.name}
      servicePrincipal:
        login: ${rotator.login}
    options:
      dependsOn:
        - ${rotatorAccess}
  weeklyRotation:
    type: pulumiservice:EnvironmentRotationSchedule
    properties:
      organization: ${environment.organization}
      project: ${environment.project}
      environment: ${environment.name}
      scheduleCron: "0 0 * * 0"
    options:
      dependsOn:
        - ${rotationSettings}
```
{{% /example %}}

{{% example %}}
### Rotate an environment's secrets as a team

The rotations run as the team's service principal, with the team's roles. Grant the team `environment-write` on the environment first.

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as pulumiservice from "@pulumi/pulumiservice";

const rotationSettings = new pulumiservice.EnvironmentRotationSettings("rotationSettings", {
    organization: "my-org",
    project: "my-project",
    environment: "my-environment",
    servicePrincipal: {
        teamName: "platform",
    },
});
```

```python
import pulumi
import pulumi_pulumiservice as pulumiservice

rotation_settings = pulumiservice.EnvironmentRotationSettings("rotationSettings",
    organization="my-org",
    project="my-project",
    environment="my-environment",
    service_principal={
        "team_name": "platform",
    })
```

```go
package main

import (
	"github.com/pulumi/pulumi-pulumiservice/sdk/go/pulumiservice"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		_, err := pulumiservice.NewEnvironmentRotationSettings(ctx, "rotationSettings", &pulumiservice.EnvironmentRotationSettingsArgs{
			Organization: pulumi.String("my-org"),
			Project:      pulumi.String("my-project"),
			Environment:  pulumi.String("my-environment"),
			ServicePrincipal: &pulumiservice.EnvironmentRotationServicePrincipalArgs{
				TeamName: pulumi.String("platform"),
			},
		})
		if err != nil {
			return err
		}
		return nil
	})
}
```

```csharp
using System.Collections.Generic;
using System.Linq;
using Pulumi;
using PulumiService = Pulumi.PulumiService;

return await Deployment.RunAsync(() => 
{
    var rotationSettings = new PulumiService.EnvironmentRotationSettings("rotationSettings", new()
    {
        Organization = "my-org",
        Project = "my-project",
        Environment = "my-environment",
        ServicePrincipal = new PulumiService.Inputs.EnvironmentRotationServicePrincipalArgs
        {
            TeamName = "platform",
        },
    });

});
```

```java
package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.pulumiservice.EnvironmentRotationSettings;
import com.pulumi.pulumiservice.EnvironmentRotationSettingsArgs;
import com.pulumi.pulumiservice.inputs.EnvironmentRotationServicePrincipalArgs;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Map;
import java.io.File;
import java.nio.file.Files;
import java.nio.file.Paths;

public class App {
    public static void main(String[] args) {
        Pulumi.run(App::stack);
    }

    public static void stack(Context ctx) {
        var rotationSettings = new EnvironmentRotationSettings("rotationSettings", EnvironmentRotationSettingsArgs.builder()
            .organization("my-org")
            .project("my-project")
            .environment("my-environment")
            .servicePrincipal(EnvironmentRotationServicePrincipalArgs.builder()
                .teamName("platform")
                .build())
            .build());

    }
}
```

```yaml
resources:
  rotationSettings:
    type: pulumiservice:EnvironmentRotationSettings
    properties:
      organization: my-org
      project: my-project
      environment: my-environment
      servicePrincipal:
        teamName: platform
```
{{% /example %}}
{{% /examples %}}
