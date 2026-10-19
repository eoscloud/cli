package realm

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service      = "organization"
	component    = "realm"
	realmGroupID = "realm"
)

var CmdRealm = &cobra.Command{
	Use:   "realm",
	Short: "Manage realms",
	Long:  `Manage eos cloud organization realms.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[model.Realm] {
	return func() api.Lister[model.Realm] {
		return client.Instance.Organization.Realm
	}
}

// createInput is the create request shape exposed to the user. It omits
// OrganizationID: a realm is always created under the current login's
// organization, never one the caller names, so that no command can act
// outside the scope of the current login.
type createInput struct {
	Name string `json:"name" yaml:"name"`
}

func createAPICall() func() api.Creator[createInput, model.Realm] {
	return func() api.Creator[createInput, model.Realm] {
		return adapter.NewCreatorAdapter(func(ctx context.Context, in *createInput) (*model.Realm, error) {
			claims, err := client.CurrentClaims()
			if err != nil {
				return nil, err
			}
			if claims.OrganizationID == "" {
				return nil, fmt.Errorf("cannot determine the current organization from the login token")
			}
			return client.Instance.Organization.Realm.Create(ctx, &model.RealmRequest{
				Name:           in.Name,
				OrganizationID: claims.OrganizationID,
			})
		})
	}
}

func getAPICall() func() api.Getter[model.Realm] {
	return func() api.Getter[model.Realm] {
		return client.Instance.Organization.Realm
	}
}

func patchAPICall() func() api.PartialUpdater[model.PatchedRealmRequest, model.Realm] {
	return func() api.PartialUpdater[model.PatchedRealmRequest, model.Realm] {
		return client.Instance.Organization.Realm
	}
}

func deleteAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Organization.Realm
	}
}

func actionsAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Organization.Realm
	}
}

func suspendAPICall() func() api.NoIOExecutor {
	return func() api.NoIOExecutor {
		return adapter.NewNoIOExecutorAdapter(func(ctx context.Context, id *string) error {
			return client.Instance.Organization.Realm.Suspend(ctx, *id)
		})
	}
}

func restoreAPICall() func() api.NoIOExecutor {
	return func() api.NoIOExecutor {
		return adapter.NewNoIOExecutorAdapter(func(ctx context.Context, id *string) error {
			return client.Instance.Organization.Realm.Restore(ctx, *id)
		})
	}
}

func cancelRestoreAPICall() func() api.NoIOExecutor {
	return func() api.NoIOExecutor {
		return adapter.NewNoIOExecutorAdapter(func(ctx context.Context, id *string) error {
			return client.Instance.Organization.Realm.CancelRestore(ctx, *id)
		})
	}
}

func statsAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(func(ctx context.Context, id *string) (*commonmodel.Statistics, error) {
			return client.Instance.Organization.Realm.Stats(ctx, *id)
		})
	}
}

func init() {
	var realmComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Realm](
			service,
			component,
			listAPICall(),
		),
		command.NewCreateCommand[createInput, model.Realm](
			service,
			component,
			createAPICall(),
			nil,
		),
		command.NewGetCommand[any, model.Realm](
			service,
			component,
			getAPICall(),
			listAPICall(),
		),
		command.NewPatchCommand[model.PatchedRealmRequest, model.Realm](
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
		command.NewActionsCommand[any, any, model.Realm](
			service,
			component,
			actionsAPICall(),
			listAPICall(),
		),
		command.NewNoIOExecuteCommand[model.Realm](
			service,
			component,
			"suspend",
			suspendAPICall(),
			listAPICall(),
		),
		command.NewNoIOExecuteCommand[model.Realm](
			service,
			component,
			"restore",
			restoreAPICall(),
			listAPICall(),
		),
		command.NewNoIOExecuteCommand[model.Realm](
			service,
			component,
			"cancel-restore",
			cancelRestoreAPICall(),
			listAPICall(),
		),
		command.NewNoInputExecuteCommand[commonmodel.Statistics, model.Realm](
			service,
			component,
			"stats",
			statsAPICall(),
			listAPICall(),
		),
	)

	CmdRealm.AddGroup(&cobra.Group{
		ID:    realmGroupID,
		Title: "Realm object commands",
	})
	for _, c := range realmComposite.GetCommands() {
		c.GroupID = realmGroupID
		CmdRealm.AddCommand(c)
	}
}
