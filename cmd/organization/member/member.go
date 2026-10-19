package member

import (
	"context"
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service       = "organization"
	component     = "member"
	memberGroupID = "member"
)

var CmdMember = &cobra.Command{
	Use:   "member",
	Short: "Manage members",
	Long:  `Manage eos cloud organization and realm members.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

// listAPICall restricts listing to the current login's scope by default: an
// organization-scoped token only sees members assigned to that organization,
// a realm-scoped token only sees members assigned to that realm. An
// explicitly passed "assignment_id" filter (e.g. "-q assignment_id=...")
// overrides this default.
func listAPICall() func() api.Lister[model.Member] {
	return func() api.Lister[model.Member] {
		return adapter.NewListerAdapter(func(ctx context.Context, filter url.Values) (*api.Page[model.Member], error) {
			if filter.Get("assignment_id") == "" {
				if scope, id := client.CurrentScope(); scope == client.ScopeRealm || scope == client.ScopeOrganization {
					filter.Set("assignment_id", id)
				}
			}
			return client.Instance.Organization.Member.List(ctx, filter)
		})
	}
}

// createInput is the create request shape exposed to the user. RealmID
// defaults to the current login's scope (its realm when realm-scoped, its
// organization when organization-scoped), so that by default a member
// cannot be added outside that scope. An organization-scoped login may still
// manage members of one of its realms by passing --realm-id explicitly.
type createInput struct {
	RealmID    string   `json:"realm_id,omitempty" yaml:"realm_id,omitempty"`
	IdentityID string   `json:"identity_id" yaml:"identity_id"`
	Roles      []string `json:"roles" yaml:"roles"`
}

func createAPICall() func() api.Creator[createInput, model.Member] {
	return func() api.Creator[createInput, model.Member] {
		return adapter.NewCreatorAdapter(func(ctx context.Context, in *createInput) (*model.Member, error) {
			realmID := in.RealmID
			if realmID == "" {
				scope, id := client.CurrentScope()
				if scope == client.ScopeUnknown {
					return nil, fmt.Errorf("cannot determine the current realm or organization from the login token; pass --realm-id explicitly")
				}
				realmID = id
			}
			return client.Instance.Organization.Member.Create(ctx, &model.MemberRequest{
				RealmID:    realmID,
				IdentityID: in.IdentityID,
				Roles:      in.Roles,
			})
		})
	}
}

func getAPICall() func() api.Getter[model.Member] {
	return func() api.Getter[model.Member] {
		return client.Instance.Organization.Member
	}
}

func patchAPICall() func() api.PartialUpdater[model.PatchedMemberRequest, model.Member] {
	return func() api.PartialUpdater[model.PatchedMemberRequest, model.Member] {
		return client.Instance.Organization.Member
	}
}

func deleteAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Organization.Member
	}
}

func actionsAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Organization.Member
	}
}

func init() {
	var memberComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Member](
			service,
			component,
			listAPICall(),
		),
		command.NewCreateCommand[createInput, model.Member](
			service,
			component,
			createAPICall(),
			nil,
		),
		command.NewGetCommand[any, model.Member](
			service,
			component,
			getAPICall(),
			listAPICall(),
		),
		command.NewPatchCommand[model.PatchedMemberRequest, model.Member](
			service,
			component,
			patchAPICall(),
			listAPICall(),
			nil,
		),
		command.NewDeleteCommand[any, any](
			service,
			component,
			deleteAPICall(),
			listAPICall(),
		),
		command.NewActionsCommand[any, any, model.Member](
			service,
			component,
			actionsAPICall(),
			listAPICall(),
		),
	)

	CmdMember.AddGroup(&cobra.Group{
		ID:    memberGroupID,
		Title: "Member object commands",
	})
	for _, c := range memberComposite.GetCommands() {
		c.GroupID = memberGroupID
		CmdMember.AddCommand(c)
	}
}
