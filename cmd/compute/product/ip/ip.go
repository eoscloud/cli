package ip

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "public-ip-product"
)

var CmdPublicIPProduct = &cobra.Command{
	Use:   "ip",
	Short: "public ip product",
	Long:  `eos cloud compute public ip product commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListPublicIPProductsAPICall() func() api.Lister[model.PublicIPProduct] {
	return func() api.Lister[model.PublicIPProduct] {
		return client.Instance.Compute.PublicIPProduct
	}
}

func getPublicIPProductAPICall() func() api.Getter[model.PublicIPProduct] {
	return func() api.Getter[model.PublicIPProduct] {
		return client.Instance.Compute.PublicIPProduct
	}
}

func init() {
	var composite = command.NewCompositeCommand(
		command.NewListCommand[any, model.PublicIPProduct](
			service,
			component,
			getListPublicIPProductsAPICall(),
		),
		command.NewGetCommand[any, model.PublicIPProduct](
			service,
			component,
			getPublicIPProductAPICall(),
			getListPublicIPProductsAPICall(),
		),
	)

	for _, c := range composite.GetCommands() {
		CmdPublicIPProduct.AddCommand(c)
	}
}
