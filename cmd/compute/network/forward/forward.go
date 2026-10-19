package forward

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/completion"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "forwards"
	groupID   = "port-forward"
)

var CmdPortForward = &cobra.Command{
	Use:   "port-forward",
	Short: "Manage compute network port-forward resources",
	Long:  `Manage eos cloud compute network port-forward resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getPortForwardCRUDClient() api.CRUDClient[
	model.PortForward,
	model.PortForwardRequest,
	model.PortForwardRequest,
	model.PatchedPortForwardRequest,
	model.PortForward,
] {
	return client.Instance.Compute.Forward
}

func getPortForwardStatsAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.Forward.Stats)
	}
}

func init() {
	// The target handler has to be registered before NewCRUDCommand attaches
	// the request flags below.
	registerTargetHandler()

	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)
	// --target-vm takes a VM ID, so it completes like --vm-id.
	flagCompletions["target-vm"] = flagCompletions["vm-id"]
	flagCompletions["protocol"] = command.BuildStaticCompletionFunc(
		string(model.PortForwardProtocolTCP),
		string(model.PortForwardProtocolUDP),
		string(model.PortForwardProtocolAny),
	)

	var crud = command.NewCRUDCommand[
		model.PortForward,
		model.PortForwardRequest,
		model.PortForwardRequest,
		model.PatchedPortForwardRequest,
		model.PortForward,
	](
		service,
		component,
		getPortForwardCRUDClient,
		flagCompletions,
	)

	var composite = command.NewCompositeCommand(append(crud.Commands(),
		command.NewNoInputExecuteCommand[commonmodel.Statistics, model.PortForward](
			service,
			component,
			"stats",
			getPortForwardStatsAPICall(),
			func() api.Lister[model.PortForward] { return getPortForwardCRUDClient() },
		),
	)...)

	CmdPortForward.AddGroup(&cobra.Group{
		ID:    groupID,
		Title: "Port forward object commands",
	})
	for _, c := range composite.GetCommands() {
		c.GroupID = groupID
		CmdPortForward.AddCommand(c)
	}
}
