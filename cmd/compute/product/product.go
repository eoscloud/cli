package product

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/product/ip"
	"go.eoscloud.io/cli/cmd/compute/product/loadbalancer"
	"go.eoscloud.io/cli/cmd/compute/product/vm"
	"go.eoscloud.io/cli/cmd/compute/product/volume"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "product"
)

var CmdProduct = &cobra.Command{
	Use:   "product",
	Short: "product",
	Long:  `eos cloud product commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListVMProductsAPICall() func() api.Lister[model.Product] {
	return func() api.Lister[model.Product] {
		return client.Instance.Compute.Product //nolint:staticcheck // deprecated endpoint kept for backward compatibility
	}
}

func getProductAPICall() func() api.Getter[model.Product] {
	return func() api.Getter[model.Product] {
		return client.Instance.Compute.Product //nolint:staticcheck // deprecated endpoint kept for backward compatibility
	}
}

func init() {
	var vmProductComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Product](
			service,
			component,
			getListVMProductsAPICall(),
		),
		command.NewGetCommand[any, model.Product](
			service,
			component,
			getProductAPICall(),
			getListVMProductsAPICall(),
		),
	)

	for _, c := range vmProductComposite.GetCommands() {
		c.Deprecated = "use 'eosctl compute product vm|volume|ip|loadbalancer " + c.Name() + "' instead"
		CmdProduct.AddCommand(c)
	}

	CmdProduct.AddCommand(vm.CmdVMProduct)
	CmdProduct.AddCommand(volume.CmdVolumeProduct)
	CmdProduct.AddCommand(ip.CmdPublicIPProduct)
	CmdProduct.AddCommand(loadbalancer.CmdLoadBalancerProduct)
}
