package clientcredential

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service                 = "organization"
	component               = "client-credential"
	clientCredentialGroupID = "client-credential"
)

var CmdClientCredential = &cobra.Command{
	Use:   "client-credential",
	Short: "Manage client credentials",
	Long:  `Manage eos cloud organization and realm OAuth2 client credentials.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

// listAPICall restricts listing to the current login's scope by default: an
// organization-scoped token only sees credentials assigned to that
// organization, a realm-scoped token only sees credentials assigned to that
// realm. Explicitly passed "assignment_id"/"assignment_type" filters (e.g.
// "-q assignment_id=..." / "-q assignment_type=...") override these
// defaults independently.
//
//nolint:gocognit // existing complexity, also flagged by SonarQube (go:S3776); refactor separately
func listAPICall() func() api.Lister[model.ClientCredential] {
	return func() api.Lister[model.ClientCredential] {
		return adapter.NewListerAdapter(func(ctx context.Context, filter url.Values) (*api.Page[model.ClientCredential], error) {
			if filter.Get("assignment_id") == "" || filter.Get("assignment_type") == "" {
				if scope, id := client.CurrentScope(); scope == client.ScopeRealm || scope == client.ScopeOrganization {
					if filter.Get("assignment_id") == "" {
						filter.Set("assignment_id", id)
					}
					if filter.Get("assignment_type") == "" {
						filter.Set("assignment_type", string(scope))
					}
				}
			}
			return client.Instance.Organization.ClientCredential.List(ctx, filter)
		})
	}
}

// createInput is the create request shape exposed to the user. AssignmentID
// and AssignmentType default to the current login's scope (its realm when
// realm-scoped, its organization when organization-scoped), so that by
// default a credential cannot be assigned outside that scope. An
// organization-scoped login may still create a credential for one of its
// realms by passing --assignment-id and --assignment-type explicitly.
type createInput struct {
	Name           string    `json:"name" yaml:"name"`
	AssignmentID   string    `json:"assignment_id,omitempty" yaml:"assignment_id,omitempty"`
	AssignmentType string    `json:"assignment_type,omitempty" yaml:"assignment_type,omitempty"`
	Roles          []string  `json:"roles,omitempty" yaml:"roles,omitempty"`
	ExpiresAt      time.Time `json:"expires_at" yaml:"expires_at"`
}

//nolint:gocognit // existing complexity, also flagged by SonarQube (go:S3776); refactor separately
func createAPICall() func() api.Creator[createInput, model.ClientCredential] {
	return func() api.Creator[createInput, model.ClientCredential] {
		return adapter.NewCreatorAdapter(func(ctx context.Context, in *createInput) (*model.ClientCredential, error) {
			assignmentID, assignmentType := in.AssignmentID, in.AssignmentType
			if assignmentID == "" || assignmentType == "" {
				scope, id := client.CurrentScope()
				if scope == client.ScopeUnknown {
					return nil, fmt.Errorf("cannot determine the current realm or organization from the login token; pass --assignment-id and --assignment-type explicitly")
				}
				if assignmentID == "" {
					assignmentID = id
				}
				if assignmentType == "" {
					assignmentType = string(scope)
				}
			}
			return client.Instance.Organization.ClientCredential.Create(ctx, &model.ClientCredentialRequest{
				Name:           in.Name,
				AssignmentID:   assignmentID,
				AssignmentType: assignmentType,
				Roles:          in.Roles,
				ExpiresAt:      in.ExpiresAt,
			})
		})
	}
}

func getAPICall() func() api.Getter[model.ClientCredential] {
	return func() api.Getter[model.ClientCredential] {
		return client.Instance.Organization.ClientCredential
	}
}

func patchAPICall() func() api.PartialUpdater[model.PatchedClientCredentialRequest, model.ClientCredential] {
	return func() api.PartialUpdater[model.PatchedClientCredentialRequest, model.ClientCredential] {
		return client.Instance.Organization.ClientCredential
	}
}

func deleteAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Organization.ClientCredential
	}
}

func actionsAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Organization.ClientCredential
	}
}

func init() {
	var clientCredentialComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.ClientCredential](
			service,
			component,
			listAPICall(),
		),
		command.NewCreateCommand[createInput, model.ClientCredential](
			service,
			component,
			createAPICall(),
			nil,
		),
		command.NewGetCommand[any, model.ClientCredential](
			service,
			component,
			getAPICall(),
			listAPICall(),
		),
		command.NewPatchCommand[model.PatchedClientCredentialRequest, model.ClientCredential](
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
		command.NewActionsCommand[any, any, model.ClientCredential](
			service,
			component,
			actionsAPICall(),
			listAPICall(),
		),
	)

	CmdClientCredential.AddGroup(&cobra.Group{
		ID:    clientCredentialGroupID,
		Title: "Client credential object commands",
	})
	for _, c := range clientCredentialComposite.GetCommands() {
		c.GroupID = clientCredentialGroupID
		CmdClientCredential.AddCommand(c)
	}
}
