package product

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/product/ip"
	"go.eoscloud.io/cli/cmd/compute/product/loadbalancer"
	"go.eoscloud.io/cli/cmd/compute/product/vm"
	"go.eoscloud.io/cli/cmd/compute/product/volume"
)

var CmdProduct = &cobra.Command{
	Use:   "product",
	Short: "product",
	Long:  `eos cloud product commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	CmdProduct.AddCommand(vm.CmdVMProduct)
	CmdProduct.AddCommand(volume.CmdVolumeProduct)
	CmdProduct.AddCommand(ip.CmdPublicIPProduct)
	CmdProduct.AddCommand(loadbalancer.CmdLoadBalancerProduct)
}
