// Copyright 2026, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package resources

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	_ "embed" // for the //go:embed example file below

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/util"
)

// Generated from examples/environment_rotation_settings_examples.yaml; see the
// //go:generate directive in org_access_token.go.
//
//go:embed environment_rotation_settings_examples.md
var environmentRotationSettingsExamples string

type EnvironmentRotationSettings struct{}

type (
	rotSetIn  = EnvironmentRotationSettingsInput
	rotSetOut = EnvironmentRotationSettingsState
)

var (
	_ infer.CustomCheck[rotSetIn]             = &EnvironmentRotationSettings{}
	_ infer.CustomCreate[rotSetIn, rotSetOut] = &EnvironmentRotationSettings{}
	_ infer.CustomUpdate[rotSetIn, rotSetOut] = &EnvironmentRotationSettings{}
	_ infer.CustomDelete[rotSetOut]           = &EnvironmentRotationSettings{}
	_ infer.CustomRead[rotSetIn, rotSetOut]   = &EnvironmentRotationSettings{}
)

func (*EnvironmentRotationSettings) Annotate(a infer.Annotator) {
	a.Describe(&EnvironmentRotationSettings{},
		"The settings of an environment's secret rotations: the service principal they run as, scheduled or "+
			"triggered by hand. Pulumi Cloud refuses to create, change or resume an "+
			"`EnvironmentRotationSchedule` until the environment selects one, except on the Free plan, where "+
			"rotations run as the organization's one admin.\n\n"+
			"The service principal must already hold `environment:rotate` on the environment (the "+
			"`environment-write` permission set includes it) and Environment Open on every environment it "+
			"imports, and you need every permission it holds. Grant them with `OrganizationMemberEntityAccess`, "+
			"or `TeamEnvironmentPermission` for a team, and make this resource depend on the grants.\n\n"+
			"Destroying this resource clears the selection. Pulumi Cloud refuses that while the environment has a "+
			"rotation schedule, so make the schedule depend on this resource. It also refuses to delete a "+
			"service principal that an environment's rotations run as.\n\n"+
			strings.TrimSpace(environmentRotationSettingsExamples)+
			util.ImportDocs("pulumiservice:index:EnvironmentRotationSettings",
				"{organization}/{project}/{environment}", "my-org/my-project/my-environment"))
	a.SetToken("index", "EnvironmentRotationSettings")
}

type EnvironmentRotationSettingsInput struct {
	Organization     string                              `pulumi:"organization"     provider:"replaceOnChanges"`
	Project          string                              `pulumi:"project"          provider:"replaceOnChanges"`
	Environment      string                              `pulumi:"environment"      provider:"replaceOnChanges"`
	ServicePrincipal EnvironmentRotationServicePrincipal `pulumi:"servicePrincipal"`
}

func (i *EnvironmentRotationSettingsInput) Annotate(a infer.Annotator) {
	a.Describe(&i.Organization, "Organization name.")
	a.Describe(&i.Project, "Project name.")
	a.Describe(&i.Environment, "Environment name.")
	a.Describe(&i.ServicePrincipal, "The service principal the environment's secret rotations run as, with "+
		"the access it holds.")
}

type EnvironmentRotationServicePrincipal struct {
	Login    string `pulumi:"login,optional"`
	TeamName string `pulumi:"teamName,optional"`
}

func (sp *EnvironmentRotationServicePrincipal) Annotate(a infer.Annotator) {
	a.Describe(&sp.Login, "The login of a user-defined service principal, the `login` output of a "+
		"`ServicePrincipal` resource. Conflicts with `teamName`.")
	a.Describe(&sp.TeamName, "The name of a team, to run as the team's service principal with the team's "+
		"roles. Conflicts with `login`.")
	a.SetToken("index", "EnvironmentRotationServicePrincipal")
}

type EnvironmentRotationSettingsState struct {
	EnvironmentRotationSettingsInput
}

func (*EnvironmentRotationSettings) Check(
	ctx context.Context, req infer.CheckRequest,
) (infer.CheckResponse[EnvironmentRotationSettingsInput], error) {
	i, failures, err := infer.DefaultCheck[EnvironmentRotationSettingsInput](ctx, req.NewInputs)
	if err != nil {
		return infer.CheckResponse[EnvironmentRotationSettingsInput]{}, err
	}
	// Read the raw inputs, so a value that is unknown during preview counts as set.
	if sp := req.NewInputs.Get(gcServicePrincipal); sp.IsMap() {
		login, team := isSetString(sp.AsMap().Get(gcLogin)), isSetString(sp.AsMap().Get(gcTeamName))
		switch {
		case login && team:
			failures = append(failures, p.CheckFailure{
				Property: gcServicePrincipal + "." + gcTeamName,
				Reason:   "set only one of login and teamName",
			})
		case !login && !team:
			failures = append(failures, p.CheckFailure{
				Property: gcServicePrincipal,
				Reason:   "set login or teamName",
			})
		}
	}
	return infer.CheckResponse[EnvironmentRotationSettingsInput]{Inputs: i, Failures: failures}, nil
}

func (*EnvironmentRotationSettings) Create(
	ctx context.Context,
	req infer.CreateRequest[EnvironmentRotationSettingsInput],
) (infer.CreateResponse[EnvironmentRotationSettingsState], error) {
	out := EnvironmentRotationSettingsState{EnvironmentRotationSettingsInput: req.Inputs}
	if req.DryRun {
		return infer.CreateResponse[EnvironmentRotationSettingsState]{Output: out}, nil
	}
	env := req.Inputs.environment()
	if err := setRotationServicePrincipal(ctx, env, req.Inputs.ServicePrincipal); err != nil {
		return infer.CreateResponse[EnvironmentRotationSettingsState]{}, err
	}
	return infer.CreateResponse[EnvironmentRotationSettingsState]{
		ID:     environmentRotationSettingsID(env),
		Output: out,
	}, nil
}

func (*EnvironmentRotationSettings) Update(
	ctx context.Context,
	req infer.UpdateRequest[EnvironmentRotationSettingsInput, EnvironmentRotationSettingsState],
) (infer.UpdateResponse[EnvironmentRotationSettingsState], error) {
	out := EnvironmentRotationSettingsState{EnvironmentRotationSettingsInput: req.Inputs}
	if req.DryRun {
		return infer.UpdateResponse[EnvironmentRotationSettingsState]{Output: out}, nil
	}
	if err := setRotationServicePrincipal(ctx, req.Inputs.environment(), req.Inputs.ServicePrincipal); err != nil {
		return infer.UpdateResponse[EnvironmentRotationSettingsState]{}, err
	}
	return infer.UpdateResponse[EnvironmentRotationSettingsState]{Output: out}, nil
}

func (*EnvironmentRotationSettings) Delete(
	ctx context.Context,
	req infer.DeleteRequest[EnvironmentRotationSettingsState],
) (infer.DeleteResponse, error) {
	env := req.State.environment()
	err := config.GetClient(ctx).SetEnvironmentRotationServicePrincipal(ctx, env, nil)
	if pulumiapi.GetErrorStatusCode(err) == http.StatusNotFound {
		// The environment is gone, and its settings with it.
		return infer.DeleteResponse{}, nil
	}
	return infer.DeleteResponse{}, err
}

func (*EnvironmentRotationSettings) Read(
	ctx context.Context,
	req infer.ReadRequest[EnvironmentRotationSettingsInput, EnvironmentRotationSettingsState],
) (infer.ReadResponse[EnvironmentRotationSettingsInput, EnvironmentRotationSettingsState], error) {
	type response = infer.ReadResponse[EnvironmentRotationSettingsInput, EnvironmentRotationSettingsState]
	env, err := parseEnvironmentRotationSettingsID(req.ID)
	if err != nil {
		return response{}, err
	}
	settings, err := config.GetClient(ctx).GetEnvironmentSettings(ctx, env)
	if err != nil {
		return response{}, fmt.Errorf("failed to read EnvironmentRotationSettings (%q): %w", req.ID, err)
	}
	if settings == nil {
		return response{}, nil
	}
	inputs := EnvironmentRotationSettingsInput{
		Organization: env.OrgName,
		Project:      env.ProjectName,
		Environment:  env.EnvName,
	}
	if rot := settings.SecretRotation; rot != nil && rot.ServicePrincipal != nil {
		if u := rot.ServicePrincipal.User; u != nil {
			inputs.ServicePrincipal.Login = u.GitHubLogin
		}
		if t := rot.ServicePrincipal.Team; t != nil {
			inputs.ServicePrincipal.TeamName = t.Name
		}
	}
	return response{
		ID:     req.ID,
		Inputs: inputs,
		State:  EnvironmentRotationSettingsState{EnvironmentRotationSettingsInput: inputs},
	}, nil
}

func (i EnvironmentRotationSettingsInput) environment() pulumiapi.EnvironmentIdentifier {
	return pulumiapi.EnvironmentIdentifier{
		OrgName:     i.Organization,
		ProjectName: i.Project,
		EnvName:     i.Environment,
	}
}

func setRotationServicePrincipal(
	ctx context.Context, env pulumiapi.EnvironmentIdentifier, sp EnvironmentRotationServicePrincipal,
) error {
	req := &pulumiapi.ServicePrincipalRequest{}
	if sp.Login != "" {
		req.UserID = new(sp.Login)
	}
	if sp.TeamName != "" {
		req.TeamName = new(sp.TeamName)
	}
	return config.GetClient(ctx).SetEnvironmentRotationServicePrincipal(ctx, env, req)
}

func environmentRotationSettingsID(env pulumiapi.EnvironmentIdentifier) string {
	return env.OrgName + "/" + env.ProjectName + "/" + env.EnvName
}

func parseEnvironmentRotationSettingsID(id string) (pulumiapi.EnvironmentIdentifier, error) {
	parts := strings.Split(id, "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return pulumiapi.EnvironmentIdentifier{},
			fmt.Errorf("%q is invalid, expected organization/project/environment", id)
	}
	return pulumiapi.EnvironmentIdentifier{OrgName: parts[0], ProjectName: parts[1], EnvName: parts[2]}, nil
}
