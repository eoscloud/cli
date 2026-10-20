package peering_group

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/completion"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "peering-group"
	groupID   = "peering-group"
)

var CmdPeeringGroup = &cobra.Command{
	Use:   "peering-group",
	Short: "Manage compute network peering-group resources",
	Long:  `Manage eos cloud compute network peering-group resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listPeeringGroupAPICall() func() api.Lister[model.PeeringGroup] {
	return func() api.Lister[model.PeeringGroup] {
		return client.Instance.Compute.PeeringGroup
	}
}

func createPeeringGroupAPICall() func() api.Creator[model.PeeringGroupRequest, model.PeeringGroup] {
	return func() api.Creator[model.PeeringGroupRequest, model.PeeringGroup] {
		return client.Instance.Compute.PeeringGroup
	}
}

func detailPeeringGroupAPICall() func() api.Getter[model.PeeringGroup] {
	return func() api.Getter[model.PeeringGroup] {
		return client.Instance.Compute.PeeringGroup
	}
}

func deletePeeringGroupAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Compute.PeeringGroup
	}
}

func actionPeeringGroupAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Compute.PeeringGroup
	}
}

func updatePeeringGroupAPICall() func() api.Updater[model.PeeringGroupRequest, model.PeeringGroup] {
	return func() api.Updater[model.PeeringGroupRequest, model.PeeringGroup] {
		return client.Instance.Compute.PeeringGroup
	}
}

func patchPeeringGroupAPICall() func() api.PartialUpdater[model.PatchedPeeringGroupRequest, model.PeeringGroup] {
	return func() api.PartialUpdater[model.PatchedPeeringGroupRequest, model.PeeringGroup] {
		return client.Instance.Compute.PeeringGroup
	}
}

func addMemberPeeringGroupAPICall() func() api.Executor[model.PeeringGroupMemberRequest, model.PeeringGroup] {
	return func() api.Executor[model.PeeringGroupMemberRequest, model.PeeringGroup] {
		return adapter.NewIOExecutorAdapter(client.Instance.Compute.PeeringGroup.AddMember)
	}
}

func removeMemberPeeringGroupAPICall() func() api.Executor[model.PeeringGroupMemberRequest, model.PeeringGroup] {
	return func() api.Executor[model.PeeringGroupMemberRequest, model.PeeringGroup] {
		return adapter.NewIOExecutorAdapter(client.Instance.Compute.PeeringGroup.RemoveMember)
	}
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)

	var peeringGroupComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.PeeringGroup](
			service,
			component,
			listPeeringGroupAPICall(),
		),
		command.NewCreateCommand[model.PeeringGroupRequest, model.PeeringGroup](
			service,
			component,
			createPeeringGroupAPICall(),
			flagCompletions,
		),
		command.NewGetCommand[any, model.PeeringGroup](
			service,
			component,
			detailPeeringGroupAPICall(),
			listPeeringGroupAPICall(),
		),
		command.NewUpdateCommand[model.PeeringGroupRequest, model.PeeringGroup](
			service,
			component,
			updatePeeringGroupAPICall(),
			listPeeringGroupAPICall(),
			flagCompletions,
		),
		command.NewPatchCommand[model.PatchedPeeringGroupRequest, model.PeeringGroup](
			service,
			component,
			patchPeeringGroupAPICall(),
			listPeeringGroupAPICall(),
			flagCompletions,
		),
		command.NewDeleteCommand[any, any](
			service,
			component,
			deletePeeringGroupAPICall(),
			listPeeringGroupAPICall(),
		),
		command.NewActionsCommand[any, any, model.PeeringGroup](
			service,
			component,
			actionPeeringGroupAPICall(),
			listPeeringGroupAPICall(),
		),
		command.NewExecuteCommand[model.PeeringGroupMemberRequest, model.PeeringGroup, model.PeeringGroup](
			service,
			component,
			"add-member",
			addMemberPeeringGroupAPICall(),
			listPeeringGroupAPICall(),
			flagCompletions,
		),
		command.NewExecuteCommand[model.PeeringGroupMemberRequest, model.PeeringGroup, model.PeeringGroup](
			service,
			component,
			"remove-member",
			removeMemberPeeringGroupAPICall(),
			listPeeringGroupAPICall(),
			flagCompletions,
		),
	)

	CmdPeeringGroup.AddGroup(&cobra.Group{
		ID:    groupID,
		Title: "Peering group commands",
	})
	for _, c := range peeringGroupComposite.GetCommands() {
		c.GroupID = groupID
		CmdPeeringGroup.AddCommand(c)
	}
}
