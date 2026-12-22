package resources

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/exp/slices"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/property"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/util"
)

const (
	teamTypeGitHub = "github"
	teamTypePulumi = "pulumi"
)

type Team struct{}

var (
	_ infer.CustomCreate[TeamInput, TeamState] = &Team{}
	_ infer.CustomCheck[TeamInput]             = &Team{}
	_ infer.CustomDelete[TeamState]            = &Team{}
	_ infer.CustomRead[TeamInput, TeamState]   = &Team{}
	_ infer.CustomUpdate[TeamInput, TeamState] = &Team{}
)

func (t *Team) Annotate(a infer.Annotator) {
	a.Describe(
		t,
		"The Pulumi Cloud offers role-based access control (RBAC) using teams. Teams allow organization admins "+
			"to assign a set of stack permissions to a group of users. Every organization also has an Everyone "+
			"team that every admin and member is in, never billing managers. Pulumi manages it, so it can't be "+
			"managed with this resource: grant to it by name, `everyone`, with `TeamStackPermission` or "+
			"`TeamEnvironmentPermission`, and look it up with `getTeam` or `getTeams`."+
			util.ImportDocs("pulumiservice:index:Team", "{organization}/{teamName}", "my-org/my-team",
				"For GitHub teams, `githubTeamId` isn't read back, so set it in your program after import."),
	)
}

type TeamCore struct {
	OrganizationName string   `pulumi:"organizationName"      provider:"replaceOnChanges"`
	Type             string   `pulumi:"teamType"              provider:"replaceOnChanges"`
	Name             *string  `pulumi:"name,optional"         provider:"replaceOnChanges"`
	DisplayName      *string  `pulumi:"displayName,optional"`
	Description      *string  `pulumi:"description,optional"`
	GitHubTeamID     *float64 `pulumi:"githubTeamId,optional"`
}

func (t *TeamCore) Annotate(a infer.Annotator) {
	a.Describe(&t.Description, "Optional. Team description.")
	a.Describe(&t.DisplayName, "Optional. Team display name.")
	a.Describe(&t.Name, "The team's name, up to 100 characters. Only letters, digits, hyphens, underscores "+
		"and periods are allowed. "+autoNamedDescription+" Characters that aren't allowed in the logical name "+
		"are replaced with hyphens. Only \"pulumi\" teams are auto-named.")
	a.Describe(&t.OrganizationName, "The name of the Pulumi organization the team belongs to.")
	a.Describe(&t.Type, "The type of team. Must be either `pulumi` or `github`.")
	a.Describe(
		&t.GitHubTeamID,
		`The GitHub ID of the team to mirror. Must be in the same GitHub organization that the Pulumi org is `+
			`backed by. Required for "github" teams.`,
	)
}

type TeamInput struct {
	TeamCore
	Members []string `pulumi:"members,optional"`
}

// teamMembersDescription is shared by the input and output so both document the same behavior.
const teamMembersDescription = "The Pulumi Cloud usernames of the team's members.\n" +
	"Pulumi Cloud adds the user who creates the team as a member, " +
	"usually the owner of the access token that runs `pulumi up`.\n" +
	"For a \"pulumi\" team, the provider removes that user right after creating the team " +
	"unless they are listed here. A creator who isn't an organization admin then loses the rights " +
	"of a team member, such as managing the team."

func (t *TeamInput) Annotate(a infer.Annotator) {
	a.Describe(&t.Members, teamMembersDescription)
}

type TeamState struct {
	TeamCore
	Members []string `pulumi:"members"`
}

func (t *TeamState) Annotate(a infer.Annotator) {
	a.Describe(&t.Members, teamMembersDescription)
}

func (*Team) Create(ctx context.Context, req infer.CreateRequest[TeamInput]) (infer.CreateResponse[TeamState], error) {
	teamURN := fmt.Sprintf("%s/%s", req.Inputs.OrganizationName, util.OrZero(req.Inputs.Name))
	if req.DryRun {
		return infer.CreateResponse[TeamState]{
			ID: teamURN,
			Output: TeamState{
				TeamCore: req.Inputs.TeamCore,
				Members:  req.Inputs.Members,
			},
		}, nil
	}
	client := config.GetClient(ctx)
	team, err := client.CreateTeam(ctx,
		req.Inputs.OrganizationName,
		util.OrZero(req.Inputs.Name),
		req.Inputs.Type,
		util.OrZero(req.Inputs.DisplayName),
		util.OrZero(req.Inputs.Description),
		int64(util.OrZero(req.Inputs.GitHubTeamID)),
	)
	if err != nil {
		return infer.CreateResponse[TeamState]{}, fmt.Errorf(
			"error creating team '%s': %s",
			util.OrZero(req.Inputs.Name),
			err.Error(),
		)
	}

	// We have now created a teamUrn.  It is very important to ensure that from this point on, any other error
	// below returns the ID using the `pulumirpc.ErrorResourceInitFailed` error details annotation.  Otherwise,
	// we leak a teamUrn resource. We ensure that we wrap any errors in a partial error and return that to the RPC.

	members := []string{}
	for _, memberToAdd := range req.Inputs.Members {
		err = client.AddMemberToTeam(ctx, req.Inputs.OrganizationName, util.OrZero(req.Inputs.Name), memberToAdd)
		if err != nil {
			reasons := []string{err.Error()}
			if req.Inputs.Type == teamTypePulumi {
				// Record the team's actual members, its creator included, so the retry's update removes the creator
				// after adding the rest.
				if actual, readErr := teamMembers(ctx, client, req.Inputs.OrganizationName, team.Name); readErr != nil {
					reasons = append(reasons, creatorUnknownReason(team.Name, readErr))
				} else {
					members = actual
				}
			}
			return infer.CreateResponse[TeamState]{
				ID: teamURN,
				Output: TeamState{
					TeamCore: req.Inputs.TeamCore,
					Members:  members,
				},
			}, infer.ResourceInitFailedError{Reasons: reasons}
		}
		members = append(members, memberToAdd)
	}

	// Outputs should be the result of a GetTeam call, so we can return the full teamUrn object with fidelity
	// including all new members that were added.
	team, err = client.GetTeam(ctx, req.Inputs.OrganizationName, team.Name)
	if err != nil {
		reasons := []string{err.Error()}
		if req.Inputs.Type == teamTypePulumi {
			reasons = append(reasons, creatorUnknownReason(util.OrZero(req.Inputs.Name), err))
		}
		return infer.CreateResponse[TeamState]{
			ID: teamURN,
			Output: TeamState{
				TeamCore: req.Inputs.TeamCore,
				Members:  members,
			},
		}, infer.ResourceInitFailedError{Reasons: reasons}
	}
	members = members[:0]
	for _, v := range team.Members {
		members = append(members, v.GithubLogin)
	}
	// Sort the members so the order is deterministic
	slices.Sort(members) //nolint:govet // inline analyzer limitation on generic slices.Sort; not a code defect.
	if req.Inputs.Type == teamTypePulumi {
		members, err = removeUndeclaredMembers(
			ctx, client, req.Inputs.OrganizationName, team.Name, req.Inputs.Members, members,
		)
		if err != nil {
			return infer.CreateResponse[TeamState]{
				ID:     teamURN,
				Output: TeamState{TeamCore: req.Inputs.TeamCore, Members: members},
			}, infer.ResourceInitFailedError{Reasons: []string{err.Error()}}
		}
	}

	return infer.CreateResponse[TeamState]{
		ID: teamURN,
		Output: TeamState{
			Members: members,
			TeamCore: TeamCore{
				Description:      util.OrNil(team.Description),
				DisplayName:      util.OrNil(team.DisplayName),
				Name:             &team.Name,
				Type:             team.Type,
				OrganizationName: req.Inputs.OrganizationName,
				GitHubTeamID:     req.Inputs.GitHubTeamID,
			},
		},
	}, nil
}

// removeUndeclaredMembers removes the members Pulumi Cloud added to a new team that the program didn't declare,
// which is the team's creator, so the team matches `members` from the start. It returns the remaining members.
func removeUndeclaredMembers(
	ctx context.Context,
	client config.Client,
	orgName, teamName string,
	declared, actual []string,
) ([]string, error) {
	remaining := make([]string, 0, len(actual))
	for i, username := range actual {
		if containsFold(declared, username) {
			remaining = append(remaining, username)
			continue
		}
		if err := client.DeleteMemberFromTeam(ctx, orgName, teamName, username); err != nil {
			return append(remaining, actual[i:]...), fmt.Errorf(
				"removing %q, who Pulumi Cloud added to team %q because they created it: %w", username, teamName, err)
		}
	}
	return remaining, nil
}

// teamMembers returns the team's members, sorted.
func teamMembers(ctx context.Context, client config.Client, orgName, teamName string) ([]string, error) {
	team, err := client.GetTeam(ctx, orgName, teamName)
	if err != nil {
		return nil, err
	}
	if team == nil {
		return nil, fmt.Errorf("team %q not found", teamName)
	}
	members := make([]string, 0, len(team.Members))
	for _, m := range team.Members {
		members = append(members, m.GithubLogin)
	}
	slices.Sort(members) //nolint:govet // inline analyzer limitation on generic slices.Sort; not a code defect.
	return members, nil
}

func creatorUnknownReason(teamName string, err error) string {
	return fmt.Sprintf("couldn't read team %q to remove the user Pulumi Cloud added because they created it (%v); "+
		"if `members` doesn't list them, run `pulumi refresh` and then `pulumi up` to remove them", teamName, err)
}

// containsFold reports whether usernames has username, ignoring case as Pulumi Cloud does.
func containsFold(usernames []string, username string) bool {
	for _, u := range usernames {
		if strings.EqualFold(u, username) {
			return true
		}
	}
	return false
}

func (*Team) Check(ctx context.Context, req infer.CheckRequest) (infer.CheckResponse[TeamInput], error) {
	i, checkFailures, err := infer.DefaultCheck[TeamInput](ctx, req.NewInputs)
	if err != nil {
		return infer.CheckResponse[TeamInput]{}, nil
	}
	if i.Type != teamTypeGitHub && i.Type != teamTypePulumi {
		checkFailures = append(checkFailures, p.CheckFailure{
			Reason:   fmt.Sprintf("found %q instead of 'pulumi' or 'github'", i.Type),
			Property: gcType,
		})
	}

	if i.Type == teamTypeGitHub && i.GitHubTeamID == nil {
		checkFailures = append(checkFailures, p.CheckFailure{
			Reason:   "teams with teamType 'github' require a githubTeamId",
			Property: "githubTeamId",
		})
	}

	if i.Type == teamTypePulumi && i.Name == nil {
		named, nameFailures, err := infer.DefaultCheck[pulumiTeamName](ctx, property.Map{})
		if err != nil {
			return infer.CheckResponse[TeamInput]{}, err
		}
		checkFailures = append(checkFailures, nameFailures...)
		if len(nameFailures) == 0 {
			i.Name = &named.Name
		}
	}

	if i.DisplayName == nil {
		i.DisplayName = i.Name
	}
	if i.Members == nil {
		i.Members = []string{}
	}
	slices.Sort(i.Members) //nolint:govet // inline analyzer limitation on generic slices.Sort; not a code defect.

	return infer.CheckResponse[TeamInput]{
		Inputs:   i,
		Failures: checkFailures,
	}, nil
}

// pulumiTeamName auto-names the name of a "pulumi" team. TeamInput can't
// implement infer.AutoNamed itself, because "github" teams are identified by
// githubTeamId and must not be given a name.
type pulumiTeamName struct {
	Name string `pulumi:"name"`
}

func (n *pulumiTeamName) AutoName(autoname infer.SetAutoName) {
	autoname(&n.Name, suffixedAutoName(teamNameMaxLen, teamNameRune))
}

// teamNameMaxLen is the longest team name that Pulumi Cloud accepts. The
// OpenAPI spec doesn't state the limit.
const teamNameMaxLen = 100

// teamNameRune replaces a rune that Pulumi Cloud rejects in team names with a
// hyphen. Pulumi Cloud allows only ASCII letters and digits, hyphens,
// underscores and periods.
func teamNameRune(r rune) rune {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', strings.ContainsRune("-_.", r):
		return r
	default:
		return '-'
	}
}

func (*Team) Delete(ctx context.Context, req infer.DeleteRequest[TeamState]) (infer.DeleteResponse, error) {
	client := config.GetClient(ctx)
	return infer.DeleteResponse{}, client.DeleteTeam(ctx, req.State.OrganizationName, util.OrZero(req.State.Name))
}

func (*Team) Read(
	ctx context.Context,
	req infer.ReadRequest[TeamInput, TeamState],
) (infer.ReadResponse[TeamInput, TeamState], error) {
	client := config.GetClient(ctx)
	orgName, teamName, err := splitSingleSlashString(req.ID)
	if err != nil {
		return infer.ReadResponse[TeamInput, TeamState]{}, err
	}

	team, err := client.GetTeam(ctx, orgName, teamName)
	if err != nil {
		return infer.ReadResponse[TeamInput, TeamState]{}, fmt.Errorf("failed to read Team (%q): %w", req.ID, err)
	}
	if team == nil {
		return infer.ReadResponse[TeamInput, TeamState]{}, nil
	}

	core := TeamCore{
		OrganizationName: orgName,
		Type:             team.Type,
		Name:             &team.Name,
		DisplayName:      util.OrNil(team.DisplayName),
		Description:      util.OrNil(team.Description),
		GitHubTeamID:     req.Inputs.GitHubTeamID,
	}

	members := []string{}
	for _, m := range team.Members {
		members = append(members, m.GithubLogin)
	}
	slices.Sort(members) //nolint:govet // inline analyzer limitation on generic slices.Sort; not a code defect.

	return infer.ReadResponse[TeamInput, TeamState]{
		ID: req.ID,
		Inputs: TeamInput{
			TeamCore: core,
			Members:  members,
		},
		State: TeamState{
			TeamCore: core,
			Members:  members,
		},
	}, nil
}

func (*Team) Update(
	ctx context.Context,
	req infer.UpdateRequest[TeamInput, TeamState],
) (infer.UpdateResponse[TeamState], error) {
	if req.DryRun {
		return infer.UpdateResponse[TeamState]{
			Output: TeamState{
				TeamCore: req.Inputs.TeamCore,
				Members:  req.Inputs.Members,
			},
		}, nil
	}
	client := config.GetClient(ctx)

	if req.State.Description != req.Inputs.Description || req.State.DisplayName != req.Inputs.DisplayName {
		err := client.UpdateTeam(
			ctx,
			req.Inputs.OrganizationName,
			util.OrZero(req.Inputs.Name),
			util.OrZero(req.Inputs.DisplayName),
			util.OrZero(req.Inputs.Description),
		)
		if err != nil {
			return infer.UpdateResponse[TeamState]{}, err
		}
	}

	// github teams can't manage membership.
	if !slices.Equal(req.Inputs.Members, req.State.Members) && req.Inputs.Type != teamTypeGitHub { //nolint:govet
		members := append([]string{}, req.State.Members...)
		failed := func(err error) (infer.UpdateResponse[TeamState], error) {
			slices.Sort(members) //nolint:govet // inline analyzer limitation on generic slices.Sort; not a code defect.
			return infer.UpdateResponse[TeamState]{
				Output: TeamState{TeamCore: req.Inputs.TeamCore, Members: members},
			}, infer.ResourceInitFailedError{Reasons: []string{err.Error()}}
		}
		// Add before removing, so a creator who isn't an org admin keeps the rights to add the others.
		for _, username := range req.Inputs.Members {
			if containsFold(req.State.Members, username) {
				continue
			}
			if err := client.AddMemberToTeam(
				ctx, req.Inputs.OrganizationName, util.OrZero(req.Inputs.Name), username,
			); err != nil {
				return failed(err)
			}
			members = append(members, username)
		}
		for _, username := range req.State.Members {
			if containsFold(req.Inputs.Members, username) {
				continue
			}
			if err := client.DeleteMemberFromTeam(
				ctx, req.Inputs.OrganizationName, util.OrZero(req.Inputs.Name), username,
			); err != nil {
				return failed(err)
			}
			for i, u := range members {
				if u == username {
					members = append(members[:i], members[i+1:]...)
					break
				}
			}
		}
		slices.Sort(members) //nolint:govet // inline analyzer limitation on generic slices.Sort; not a code defect.
		req.Inputs.Members = members
	}

	return infer.UpdateResponse[TeamState]{
		Output: TeamState{
			TeamCore: req.Inputs.TeamCore,
			Members:  req.Inputs.Members,
		},
	}, nil
}

func splitSingleSlashString(id string) (string, string, error) {
	// format: organization/webhookName
	s := strings.Split(id, "/")
	if len(s) != 2 {
		return "", "", fmt.Errorf("%q is invalid, must contain a single slash ('/')", id)
	}
	return s[0], s[1], nil
}
