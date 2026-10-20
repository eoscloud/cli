package network

import (
	"context"
	"net/url"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/completion"
	"go.eoscloud.io/cli/cmd/compute/network/acl"
	"go.eoscloud.io/cli/cmd/compute/network/forward"
	"go.eoscloud.io/cli/cmd/compute/network/ip"
	"go.eoscloud.io/cli/cmd/compute/network/load_balancer"
	"go.eoscloud.io/cli/cmd/compute/network/peering_group"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service                   = "compute"
	networkComponent          = "network"
	networkGroupID            = "network"
	networkSubCommandsGroupId = "network-subcommands"
)

var CmdNetwork = &cobra.Command{
	Use:   "network",
	Short: "Manage compute network resources",
	Long:  `Manage eos cloud compute network resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getNetworkCRUDClient() api.CRUDClient[
	model.Network,
	model.NetworkRequest,
	model.PatchedNetworkRequest,
	model.PatchedNetworkRequest,
	model.Network,
] {
	return client.Instance.Compute.Network
}

func getNetworkStatsAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.Network.Stats)
	}
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)
	var crud = command.NewCRUDCommand[
		model.Network,
		model.NetworkRequest,
		model.PatchedNetworkRequest,
		model.PatchedNetworkRequest,
		model.Network,
	](
		service,
		networkComponent,
		getNetworkCRUDClient,
		flagCompletions,
	)

	var composite = command.NewCompositeCommand(append(crud.Commands(),
		command.NewNoInputExecuteCommand[commonmodel.Statistics, model.Network](
			service,
			networkComponent,
			"stats",
			getNetworkStatsAPICall(),
			func() api.Lister[model.Network] { return getNetworkCRUDClient() },
		),
	)...)

	CmdNetwork.AddGroup(&cobra.Group{
		ID:    networkGroupID,
		Title: "Network object commands",
	})
	for _, c := range composite.GetCommands() {
		c.GroupID = networkGroupID
		CmdNetwork.AddCommand(c)
	}

	CmdNetwork.AddGroup(&cobra.Group{
		ID:    networkSubCommandsGroupId,
		Title: "Network related sub commands",
	})
	acl.CmdACL.GroupID = networkSubCommandsGroupId
	ip.CmdPublicIP.GroupID = networkSubCommandsGroupId
	forward.CmdPortForward.GroupID = networkSubCommandsGroupId
	CmdNetwork.AddCommand(acl.CmdACL)
	CmdNetwork.AddCommand(ip.CmdPublicIP)
	CmdNetwork.AddCommand(forward.CmdPortForward)
}

// Register attaches CmdNetwork to parent, adding the "load-balancer" sub
// command only when the load-balancer feature flag is enabled.
func Register(parent *cobra.Command, flags *openfeature.Client) {
	enabledLoadBalancer, _ := flags.BooleanValue(context.Background(), "features.compute.network.load_balancer", false, openfeature.EvaluationContext{})
	if enabledLoadBalancer {
		load_balancer.CmdLoadBalancer.GroupID = networkSubCommandsGroupId
		CmdNetwork.AddCommand(load_balancer.CmdLoadBalancer)
	}
	enabledPeeringGroup, _ := flags.BooleanValue(context.Background(), "features.compute.network.peering", false, openfeature.EvaluationContext{})
	if enabledPeeringGroup {
		peering_group.CmdPeeringGroup.GroupID = networkSubCommandsGroupId
		CmdNetwork.AddCommand(peering_group.CmdPeeringGroup)
	}
	parent.AddCommand(CmdNetwork)
}
