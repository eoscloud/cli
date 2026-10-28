package vm

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "vm-product"
)

var CmdVMProduct = &cobra.Command{
	Use:   "vm",
	Short: "vm product",
	Long:  `eos cloud compute vm product commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListVMProductsAPICall() func() api.Lister[model.VMProduct] {
	return func() api.Lister[model.VMProduct] {
		return client.Instance.Compute.VMProduct
	}
}

func getVMProductAPICall() func() api.Getter[model.VMProduct] {
	return func() api.Getter[model.VMProduct] {
		return client.Instance.Compute.VMProduct
	}
}

func init() {
	var composite = command.NewCompositeCommand(
		command.NewListCommand[any, model.VMProduct](
			service,
			component,
			getListVMProductsAPICall(),
		),
		command.NewGetCommand[any, model.VMProduct](
			service,
			component,
			getVMProductAPICall(),
			getListVMProductsAPICall(),
		),
	)

	for _, c := range composite.GetCommands() {
		CmdVMProduct.AddCommand(c)
	}
}
