package peering

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/completion"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "peering"
	groupID   = "peering"
)

var CmdNetworkPeering = &cobra.Command{
	Use:   "peering",
	Short: "Network peering",
	Long:  `eos cloud network peering commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listNetworkPeeringAPICall() func() api.Lister[model.NetworkPeering] {
	return func() api.Lister[model.NetworkPeering] {
		return client.Instance.Compute.NetworkPeering
	}
}

func createNetworkPeeringAPICall() func() api.Creator[model.NetworkPeeringRequest, model.NetworkPeering] {
	return func() api.Creator[model.NetworkPeeringRequest, model.NetworkPeering] {
		return client.Instance.Compute.NetworkPeering
	}
}

func detailNetworkPeeringAPICall() func() api.Getter[model.NetworkPeering] {
	return func() api.Getter[model.NetworkPeering] {
		return client.Instance.Compute.NetworkPeering
	}
}

func deleteNetworkPeeringAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Compute.NetworkPeering
	}
}

func actionNetworkPeeringAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Compute.NetworkPeering
	}
}

func updateNetworkPeeringAPICall() func() api.Updater[model.PatchedNetworkPeeringRequest, model.NetworkPeering] {
	return func() api.Updater[model.PatchedNetworkPeeringRequest, model.NetworkPeering] {
		return client.Instance.Compute.NetworkPeering
	}
}

func patchNetworkPeeringAPICall() func() api.PartialUpdater[model.PatchedNetworkPeeringRequest, model.NetworkPeering] {
	return func() api.PartialUpdater[model.PatchedNetworkPeeringRequest, model.NetworkPeering] {
		return client.Instance.Compute.NetworkPeering
	}
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)

	var networkGroupComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.NetworkPeering](
			service,
			component,
			listNetworkPeeringAPICall(),
		),
		command.NewCreateCommand[model.NetworkPeeringRequest, model.NetworkPeering](
			service,
			component,
			createNetworkPeeringAPICall(),
			flagCompletions,
		),
		command.NewGetCommand[any, model.NetworkPeering](
			service,
			component,
			detailNetworkPeeringAPICall(),
			listNetworkPeeringAPICall(),
		),
		command.NewUpdateCommand[model.PatchedNetworkPeeringRequest, model.NetworkPeering](
			service,
			component,
			updateNetworkPeeringAPICall(),
			listNetworkPeeringAPICall(),
			flagCompletions,
		),
		command.NewPatchCommand[model.PatchedNetworkPeeringRequest, model.NetworkPeering](
			service,
			component,
			patchNetworkPeeringAPICall(),
			listNetworkPeeringAPICall(),
			flagCompletions,
		),
		command.NewDeleteCommand[any, any](
			service,
			component,
			deleteNetworkPeeringAPICall(),
			listNetworkPeeringAPICall(),
		),
		command.NewActionsCommand[any, any, model.NetworkPeering](
			service,
			component,
			actionNetworkPeeringAPICall(),
			listNetworkPeeringAPICall(),
		),
	)

	CmdNetworkPeering.AddGroup(&cobra.Group{
		ID:    groupID,
		Title: "Network peering commands",
	})
	for _, c := range networkGroupComposite.GetCommands() {
		c.GroupID = groupID
		CmdNetworkPeering.AddCommand(c)
	}
}
