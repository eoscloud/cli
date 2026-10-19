package organization

import (
	"context"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service             = "organization"
	component           = "organization"
	organizationGroupID = "organization"
)

var CmdOrganization = &cobra.Command{
	Use:   "organization",
	Short: "Manage organizations",
	Long:  `Manage eos cloud organizations.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[model.Organization] {
	return func() api.Lister[model.Organization] {
		return client.Instance.Organization.Organization
	}
}

func createAPICall() func() api.Creator[model.OrganizationRequest, model.Organization] {
	return func() api.Creator[model.OrganizationRequest, model.Organization] {
		return client.Instance.Organization.Organization
	}
}

func getAPICall() func() api.Getter[model.Organization] {
	return func() api.Getter[model.Organization] {
		return client.Instance.Organization.Organization
	}
}

func patchAPICall() func() api.PartialUpdater[model.PatchedOrganizationRequest, model.Organization] {
	return func() api.PartialUpdater[model.PatchedOrganizationRequest, model.Organization] {
		return client.Instance.Organization.Organization
	}
}

func deleteAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Organization.Organization
	}
}

func actionsAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Organization.Organization
	}
}

func undeleteAPICall() func() api.NoIOExecutor {
	return func() api.NoIOExecutor {
		return adapter.NewNoIOExecutorAdapter(func(ctx context.Context, id *string) error {
			return client.Instance.Organization.Organization.Undelete(ctx, *id)
		})
	}
}

func restoreAPICall() func() api.NoIOExecutor {
	return func() api.NoIOExecutor {
		return adapter.NewNoIOExecutorAdapter(func(ctx context.Context, id *string) error {
			return client.Instance.Organization.Organization.Restore(ctx, *id)
		})
	}
}

func statsAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(func(ctx context.Context, id *string) (*commonmodel.Statistics, error) {
			return client.Instance.Organization.Organization.Stats(ctx, *id)
		})
	}
}

func init() {
	var organizationComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Organization](
			service,
			component,
			listAPICall(),
		),
		command.NewCreateCommand[model.OrganizationRequest, model.Organization](
			service,
			component,
			createAPICall(),
			nil,
		),
		command.NewGetCommand[any, model.Organization](
			service,
			component,
			getAPICall(),
			listAPICall(),
		),
		command.NewPatchCommand[model.PatchedOrganizationRequest, model.Organization](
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
		command.NewActionsCommand[any, any, model.Organization](
			service,
			component,
			actionsAPICall(),
			listAPICall(),
		),
		command.NewNoIOExecuteCommand[model.Organization](
			service,
			component,
			"undelete",
			undeleteAPICall(),
			listAPICall(),
		),
		command.NewNoIOExecuteCommand[model.Organization](
			service,
			component,
			"restore",
			restoreAPICall(),
			listAPICall(),
		),
		command.NewNoInputExecuteCommand[commonmodel.Statistics, model.Organization](
			service,
			component,
			"stats",
			statsAPICall(),
			listAPICall(),
		),
	)

	CmdOrganization.AddGroup(&cobra.Group{
		ID:    organizationGroupID,
		Title: "Organization object commands",
	})
	for _, c := range organizationComposite.GetCommands() {
		c.GroupID = organizationGroupID
		CmdOrganization.AddCommand(c)
	}
}
