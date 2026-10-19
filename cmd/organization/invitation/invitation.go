package invitation

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service           = "organization"
	component         = "invitation"
	invitationGroupID = "invitation"
)

var CmdInvitation = &cobra.Command{
	Use:   "invitation",
	Short: "Manage invitations",
	Long:  `Manage eos cloud organization invitations.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[model.Invitation] {
	return func() api.Lister[model.Invitation] {
		return client.Instance.Organization.Invitation
	}
}

// createInput is the create request shape exposed to the user. It omits
// OrganizationID: an invitation is always sent for the current login's
// organization, never one the caller names, so that no command can act
// outside the scope of the current login.
type createInput struct {
	Email string   `json:"email" yaml:"email"`
	Roles []string `json:"roles,omitempty" yaml:"roles,omitempty"`
}

func createAPICall() func() api.Creator[createInput, model.Invitation] {
	return func() api.Creator[createInput, model.Invitation] {
		return adapter.NewCreatorAdapter(func(ctx context.Context, in *createInput) (*model.Invitation, error) {
			claims, err := client.CurrentClaims()
			if err != nil {
				return nil, err
			}
			if claims.OrganizationID == "" {
				return nil, fmt.Errorf("cannot determine the current organization from the login token")
			}
			return client.Instance.Organization.Invitation.Create(ctx, &model.InvitationRequest{
				Email:          in.Email,
				OrganizationID: claims.OrganizationID,
				Roles:          in.Roles,
			})
		})
	}
}

func deleteAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Organization.Invitation
	}
}

func actionsAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Organization.Invitation
	}
}

func init() {
	var invitationComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Invitation](
			service,
			component,
			listAPICall(),
		),
		command.NewCreateCommand[createInput, model.Invitation](
			service,
			component,
			createAPICall(),
			nil,
		),
		command.NewDeleteCommand[any, any](
			service,
			component,
			deleteAPICall(),
			listAPICall(),
		),
		command.NewActionsCommand[any, any, model.Invitation](
			service,
			component,
			actionsAPICall(),
			listAPICall(),
		),
	)

	CmdInvitation.AddGroup(&cobra.Group{
		ID:    invitationGroupID,
		Title: "Invitation object commands",
	})
	for _, c := range invitationComposite.GetCommands() {
		c.GroupID = invitationGroupID
		CmdInvitation.AddCommand(c)
	}
}
