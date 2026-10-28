package volume

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "volume-product"
)

var CmdVolumeProduct = &cobra.Command{
	Use:   "volume",
	Short: "volume product",
	Long:  `eos cloud compute volume product commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListVolumeProductsAPICall() func() api.Lister[model.VolumeProduct] {
	return func() api.Lister[model.VolumeProduct] {
		return client.Instance.Compute.VolumeProduct
	}
}

func getVolumeProductAPICall() func() api.Getter[model.VolumeProduct] {
	return func() api.Getter[model.VolumeProduct] {
		return client.Instance.Compute.VolumeProduct
	}
}

func init() {
	var composite = command.NewCompositeCommand(
		command.NewListCommand[any, model.VolumeProduct](
			service,
			component,
			getListVolumeProductsAPICall(),
		),
		command.NewGetCommand[any, model.VolumeProduct](
			service,
			component,
			getVolumeProductAPICall(),
			getListVolumeProductsAPICall(),
		),
	)

	for _, c := range composite.GetCommands() {
		CmdVolumeProduct.AddCommand(c)
	}
}
