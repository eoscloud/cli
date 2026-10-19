package compute

import (
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/block"
	"go.eoscloud.io/cli/cmd/compute/district"
	"go.eoscloud.io/cli/cmd/compute/network"
	"go.eoscloud.io/cli/cmd/compute/product"
	"go.eoscloud.io/cli/cmd/compute/vm"
	"go.eoscloud.io/cli/cmd/compute/volume"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

var Compute = &cobra.Command{
	Use:   "compute ",
	Short: "Manage compute resources",
	Long:  `Manage eos cloud compute resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getRealmStatsAPICall() api.NoInputExecutor[model.Statistics] {
	return adapter.NewCtxOnlyAdapter(client.Instance.Compute.Stats)
}

func getRealmListAPICall() api.Lister[model.Statistics] {
	return adapter.NewEmptyListerAdapter[model.Statistics]()
}

var realmStats = command.NewNoIDNoInputExecuteCommand[model.Statistics, model.Statistics](
	"compute",
	"",
	"stats",
	getRealmStatsAPICall,
	getRealmListAPICall,
)

func Register(parent *cobra.Command, flags *openfeature.Client) {
	network.Register(Compute, flags)
	Compute.AddCommand(vm.CmdVirtualMachine)
	Compute.AddCommand(block.CmdBlock)
	Compute.AddCommand(district.CmdDistrict)
	Compute.AddCommand(volume.CmdVolume)
	Compute.AddCommand(product.CmdVMProduct)
	Compute.AddCommand(realmStats.GetCommand())
	parent.AddCommand(Compute)
}
