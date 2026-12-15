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
			"to assign a set of stack permissions to a group of users."+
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
	"unless they are listed here."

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
			if req.Inputs.Type == teamTypePulumi {
				members = removeCreatorAfterFailedCreate(ctx, client, req.Inputs, team.Name, members)
			}
			return infer.CreateResponse[TeamState]{
				ID: teamURN,
				Output: TeamState{
					TeamCore: req.Inputs.TeamCore,
					Members:  members,
				},
			}, infer.ResourceInitFailedError{Reasons: []string{err.Error()}}
		}
		members = append(members, memberToAdd)
	}

	// Outputs should be the result of a GetTeam call, so we can return the full teamUrn object with fidelity
	// including all new members that were added.
	team, err = client.GetTeam(ctx, req.Inputs.OrganizationName, team.Name)
	if err != nil {
		return infer.CreateResponse[TeamState]{
			ID: teamURN,
			Output: TeamState{
				TeamCore: req.Inputs.TeamCore,
				Members:  members,
			},
		}, infer.ResourceInitFailedError{Reasons: []string{err.Error()}}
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
	} else {
		warnUndeclaredMembers(ctx, util.OrZero(req.Inputs.Name), req.Inputs.Members, members)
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
		if slices.Contains(declared, username) { //nolint:govet // inline analyzer limitation on generic slices.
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

// removeCreatorAfterFailedCreate removes the undeclared creator from a team whose create failed partway, because
// Update only removes members it finds in state. It's best effort: on failure it returns the members it was given.
func removeCreatorAfterFailedCreate(
	ctx context.Context,
	client config.Client,
	inputs TeamInput,
	teamName string,
	added []string,
) []string {
	team, err := client.GetTeam(ctx, inputs.OrganizationName, teamName)
	if err != nil || team == nil {
		return added
	}
	actual := make([]string, 0, len(team.Members))
	for _, m := range team.Members {
		actual = append(actual, m.GithubLogin)
	}
	slices.Sort(actual) //nolint:govet // inline analyzer limitation on generic slices.Sort; not a code defect.
	// On error, remaining still lists the creator, so state matches the team and the next update removes them.
	remaining, _ := removeUndeclaredMembers(ctx, client, inputs.OrganizationName, teamName, inputs.Members, actual)
	return remaining
}

// warnUndeclaredMembers warns about members Pulumi Cloud added to a new team that the program didn't declare,
// which is the team's creator. Members is the full membership, so the next update that changes it removes them.
func warnUndeclaredMembers(ctx context.Context, teamName string, declared, actual []string) {
	for _, username := range actual {
		if slices.Contains(declared, username) { //nolint:govet // inline analyzer limitation on generic slices.
			continue
		}
		p.GetLogger(ctx).Warningf(
			"Pulumi Cloud added %q to team %q because they created it. "+
				"Add them to `members` to keep them on the team: otherwise `pulumi refresh` shows them as a change, "+
				"and the next update to `members` removes them.",
			username, teamName,
		)
	}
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
	members := make([]string, len(req.State.Members))
	copy(members, req.State.Members)

	// slices.* generic calls below: govet's inline analyzer can't infer type params; suppressed.
	if !slices.Equal(req.Inputs.Members, req.State.Members) && req.Inputs.Type != teamTypeGitHub { //nolint:govet
		for i := len(req.State.Members) - 1; i >= 0; i-- {
			usernameToDelete := req.State.Members[i]
			if !slices.Contains(req.Inputs.Members, usernameToDelete) { //nolint:govet
				err := client.DeleteMemberFromTeam(
					ctx,
					req.Inputs.OrganizationName,
					util.OrZero(req.Inputs.Name),
					usernameToDelete,
				)
				if err != nil {
					slices.Sort(members) //nolint:govet
					// We have failed to delete a member, but we may
					// have still done something. Report on what we
					// did.
					return infer.UpdateResponse[TeamState]{
						Output: TeamState{
							TeamCore: req.Inputs.TeamCore,
							Members:  members,
						},
					}, infer.ResourceInitFailedError{Reasons: []string{err.Error()}}
				}
				// Remove this user from our running list of members
				if len(members) == 1 {
					// If there is only one member left, we zero out our list
					members = members[:0]
				} else {
					// Swap the current element with our last element, then pop the last element.
					members[i] = members[len(members)-1]
					members = members[:len(members)-1]
				}
			}
		}

		for _, usernameToAdd := range req.Inputs.Members {
			if !slices.Contains(req.State.Members, usernameToAdd) { //nolint:govet
				err := client.AddMemberToTeam(
					ctx,
					req.Inputs.OrganizationName,
					util.OrZero(req.Inputs.Name),
					usernameToAdd,
				)
				if err != nil {
					slices.Sort(members) //nolint:govet
					return infer.UpdateResponse[TeamState]{
						Output: TeamState{
							TeamCore: req.Inputs.TeamCore,
							Members:  members,
						},
					}, infer.ResourceInitFailedError{Reasons: []string{err.Error()}}
				}
				members = append(members, usernameToAdd)
			}
		}
		slices.Sort(members) //nolint:govet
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
