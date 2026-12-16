package resources

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pulumi/pulumi-go-provider/infer"

	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/config"
	"github.com/pulumi/pulumi-pulumiservice/provider/pkg/pulumiapi"
)

const (
	gcABC         = "abc"
	gcMember1     = "member1"
	gcMember2     = "member2"
	gcUnknownUser = "not-found-user"
)

type TeamClientMock struct {
	config.Client
	getTeamFunc  func(ctx context.Context, orgName string, teamName string) (*pulumiapi.Team, error)
	createdTeam  *pulumiapi.Team
	addedUsers   []string
	removedUsers []string
	unknownUser  string
	deleteErr    error
	ops          []string
}

func (c *TeamClientMock) CreateTeam(
	_ context.Context,
	_, teamName, teamType, _, _ string,
	_ int64,
) (*pulumiapi.Team, error) {
	c.createdTeam = &pulumiapi.Team{Name: teamName, Type: teamType}
	return c.createdTeam, nil
}

func (c *TeamClientMock) AddMemberToTeam(_ context.Context, _, _, userName string) error {
	if userName == c.unknownUser {
		return errors.New("User '" + userName + "' not found")
	}
	c.addedUsers = append(c.addedUsers, userName)
	c.ops = append(c.ops, "add "+userName)
	return nil
}

func (c *TeamClientMock) DeleteMemberFromTeam(_ context.Context, _, _, userName string) error {
	if c.deleteErr != nil {
		return c.deleteErr
	}
	c.removedUsers = append(c.removedUsers, userName)
	c.ops = append(c.ops, "remove "+userName)
	return nil
}

func (c *TeamClientMock) GetTeam(ctx context.Context, orgName string, teamName string) (*pulumiapi.Team, error) {
	return c.getTeamFunc(ctx, orgName, teamName)
}

func TestTeam(t *testing.T) {
	t.Run("Read when the resource is not found", func(t *testing.T) {
		mockedClient := &TeamClientMock{
			getTeamFunc: func(_ context.Context, _ string, _ string) (*pulumiapi.Team, error) {
				return nil, nil
			},
		}

		ctx := config.WithMockClient(t.Context(), mockedClient)

		team := &Team{}
		req := infer.ReadRequest[TeamInput, TeamState]{
			ID: "abc/test",
			Inputs: TeamInput{
				TeamCore: TeamCore{
					OrganizationName: gcABC,
					Type:             teamTypePulumi,
					Name:             new("test"),
				},
			},
			State: TeamState{
				TeamCore: TeamCore{
					OrganizationName: gcABC,
					Type:             teamTypePulumi,
					Name:             new("test"),
				},
			},
		}

		resp, err := team.Read(ctx, req)

		assert.NoError(t, err)
		assert.Equal(t, "", resp.ID)
		assert.Equal(t, TeamInput{}, resp.Inputs)
		assert.Equal(t, TeamState{}, resp.State)
	})

	t.Run("Read when the resource is found", func(t *testing.T) {
		mockedClient := &TeamClientMock{
			getTeamFunc: func(_ context.Context, _ string, _ string) (*pulumiapi.Team, error) {
				return &pulumiapi.Team{
					Type:        teamTypePulumi,
					Name:        "test",
					DisplayName: "test team",
					Description: "test team description",
					Members: []pulumiapi.TeamMember{
						{GithubLogin: gcMember1},
						{GithubLogin: gcMember2},
					},
				}, nil
			},
		}

		ctx := config.WithMockClient(t.Context(), mockedClient)

		team := &Team{}
		req := infer.ReadRequest[TeamInput, TeamState]{
			ID: "abc/test",
			Inputs: TeamInput{
				TeamCore: TeamCore{
					OrganizationName: gcABC,
					Type:             teamTypePulumi,
					Name:             new("test"),
				},
			},
			State: TeamState{
				TeamCore: TeamCore{
					OrganizationName: gcABC,
					Type:             teamTypePulumi,
					Name:             new("test"),
				},
			},
		}

		resp, err := team.Read(ctx, req)

		assert.NoError(t, err)
		assert.Equal(t, "abc/test", resp.ID)
		assert.Equal(t, TeamInput{
			TeamCore: TeamCore{
				OrganizationName: gcABC,
				Type:             teamTypePulumi,
				Name:             new("test"),
				DisplayName:      new("test team"),
				Description:      new("test team description"),
			},
			Members: []string{gcMember1, gcMember2},
		}, resp.Inputs)
		assert.Equal(t, TeamState{
			TeamCore: TeamCore{
				OrganizationName: gcABC,
				Type:             teamTypePulumi,
				Name:             new("test"),
				DisplayName:      new("test team"),
				Description:      new("test team description"),
			},
			Members: []string{gcMember1, gcMember2},
		}, resp.State)
	})
}

func TestTeamCreateRemovesUndeclaredCreator(t *testing.T) {
	const creator = "creator"
	for _, tc := range []struct {
		name        string
		declared    []string
		wantMembers []string
		wantRemoved []string
	}{
		{"creator left out", []string{gcMember1}, []string{gcMember1}, []string{creator}},
		{"no members declared", nil, []string{}, []string{creator}},
		{"creator declared", []string{creator, gcMember1}, []string{creator, gcMember1}, nil},
		{"creator declared in other case", []string{"Creator", gcMember1}, []string{creator, gcMember1}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newCreatorTeamClient(creator)
			ctx := config.WithMockClient(t.Context(), client)

			resp, err := (&Team{}).Create(ctx, infer.CreateRequest[TeamInput]{
				Inputs: TeamInput{
					TeamCore: TeamCore{OrganizationName: gcABC, Type: teamTypePulumi, Name: new("test")},
					Members:  tc.declared,
				},
			})

			assert.NoError(t, err)
			assert.Equal(t, tc.wantRemoved, client.removedUsers)
			assert.Equal(t, tc.wantMembers, resp.Output.Members)
		})
	}
}

func TestTeamCreateKeepsGitHubTeamMembers(t *testing.T) {
	const creator = "creator"
	client := newCreatorTeamClient(creator)
	ctx := config.WithMockClient(t.Context(), client)

	resp, err := (&Team{}).Create(ctx, infer.CreateRequest[TeamInput]{
		Inputs: TeamInput{TeamCore: TeamCore{OrganizationName: gcABC, Type: teamTypeGitHub, GitHubTeamID: new(1.0)}},
	})

	require.NoError(t, err)
	assert.Empty(t, client.removedUsers)
	assert.Equal(t, []string{creator}, resp.Output.Members)
}

// newCreatorTeamClient mocks a Pulumi Cloud that adds the creator to every new team.
func newCreatorTeamClient(creator string) *TeamClientMock {
	client := &TeamClientMock{}
	client.getTeamFunc = func(_ context.Context, _, teamName string) (*pulumiapi.Team, error) {
		members := []pulumiapi.TeamMember{{GithubLogin: creator}}
		for _, u := range client.addedUsers {
			if !strings.EqualFold(u, creator) {
				members = append(members, pulumiapi.TeamMember{GithubLogin: u})
			}
		}
		return &pulumiapi.Team{Name: teamName, Type: client.createdTeam.Type, Members: members}, nil
	}
	return client
}

func TestTeamCreateRecordsCreatorWhenAddingAMemberFails(t *testing.T) {
	const creator = "creator"
	inputs := func(members ...string) TeamInput {
		return TeamInput{
			TeamCore: TeamCore{OrganizationName: gcABC, Type: teamTypePulumi, Name: new("test")},
			Members:  members,
		}
	}
	client := newCreatorTeamClient(creator)
	client.unknownUser = gcUnknownUser
	ctx := config.WithMockClient(t.Context(), client)

	created, err := (&Team{}).Create(ctx, infer.CreateRequest[TeamInput]{Inputs: inputs(gcMember1, gcUnknownUser)})

	var initFailed infer.ResourceInitFailedError
	require.ErrorAs(t, err, &initFailed)
	assert.Empty(t, client.removedUsers, "the creator keeps the team until the retry adds the other members")
	assert.Equal(t, []string{creator, gcMember1}, created.Output.Members)

	t.Run("retry adds the members, then removes the creator", func(t *testing.T) {
		client.ops = nil
		updated, err := (&Team{}).Update(ctx, infer.UpdateRequest[TeamInput, TeamState]{
			State: created.Output, Inputs: inputs(gcMember1, gcMember2),
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"add " + gcMember2, "remove " + creator}, client.ops)
		assert.Equal(t, []string{gcMember1, gcMember2}, updated.Output.Members)
	})

	t.Run("retry that can't add a member keeps state as it was", func(t *testing.T) {
		updated, err := (&Team{}).Update(ctx, infer.UpdateRequest[TeamInput, TeamState]{
			State: created.Output, Inputs: inputs(gcMember1, gcUnknownUser),
		})
		require.ErrorAs(t, err, &initFailed)
		assert.Equal(t, []string{creator, gcMember1}, updated.Output.Members)
	})

	t.Run("retry that can't remove the creator keeps them in state", func(t *testing.T) {
		client.deleteErr = errors.New("forbidden")
		updated, err := (&Team{}).Update(ctx, infer.UpdateRequest[TeamInput, TeamState]{
			State: created.Output, Inputs: inputs(gcMember1, gcMember2),
		})
		require.ErrorAs(t, err, &initFailed)
		assert.Equal(t, []string{creator, gcMember1, gcMember2}, updated.Output.Members)
	})
}

func TestTeamCreateReportsCreatorItCouldNotRemove(t *testing.T) {
	const creator = "creator"
	client := newCreatorTeamClient(creator)
	client.deleteErr = errors.New("forbidden")
	ctx := config.WithMockClient(t.Context(), client)

	resp, err := (&Team{}).Create(ctx, infer.CreateRequest[TeamInput]{
		Inputs: TeamInput{
			TeamCore: TeamCore{OrganizationName: gcABC, Type: teamTypePulumi, Name: new("test")},
			Members:  []string{gcMember1},
		},
	})

	var initFailed infer.ResourceInitFailedError
	require.ErrorAs(t, err, &initFailed)
	require.Len(t, initFailed.Reasons, 1)
	assert.Contains(t, initFailed.Reasons[0], `removing "creator"`)
	assert.Equal(t, []string{creator, gcMember1}, resp.Output.Members,
		"state must keep the creator it couldn't remove so the next update removes them")
}

func TestTeamCreateReportsCreatorWhenTheTeamCannotBeRead(t *testing.T) {
	unavailable := func(context.Context, string, string) (*pulumiapi.Team, error) {
		return nil, errors.New("unavailable")
	}
	gone := func(context.Context, string, string) (*pulumiapi.Team, error) { return nil, nil }
	for _, tc := range []struct {
		name     string
		declared []string
		getTeam  func(context.Context, string, string) (*pulumiapi.Team, error)
	}{
		{"after a member fails", []string{gcMember1, gcUnknownUser}, unavailable},
		{"after a member fails, team gone", []string{gcMember1, gcUnknownUser}, gone},
		{"after adding every member", []string{gcMember1}, unavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newCreatorTeamClient("creator")
			client.unknownUser = gcUnknownUser
			client.getTeamFunc = tc.getTeam
			ctx := config.WithMockClient(t.Context(), client)

			resp, err := (&Team{}).Create(ctx, infer.CreateRequest[TeamInput]{
				Inputs: TeamInput{
					TeamCore: TeamCore{OrganizationName: gcABC, Type: teamTypePulumi, Name: new("test")},
					Members:  tc.declared,
				},
			})

			var initFailed infer.ResourceInitFailedError
			require.ErrorAs(t, err, &initFailed)
			require.Len(t, initFailed.Reasons, 2)
			assert.Contains(t, initFailed.Reasons[1], "run `pulumi refresh` and then `pulumi up`")
			assert.Empty(t, client.removedUsers)
			assert.Equal(t, []string{gcMember1}, resp.Output.Members)
		})
	}
}
