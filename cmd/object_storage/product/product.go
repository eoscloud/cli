package product

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/object_storage/product/bucket"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "object-storage"
	component = "product"
)

var CmdObjectStorageProduct = &cobra.Command{
	Use:   "product",
	Short: "product",
	Long:  `eos cloud object storage product commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListObjectStorageProductsAPICall() func() api.Lister[model.Product] {
	return func() api.Lister[model.Product] {
		return client.Instance.ObjectStorage.Product //nolint:staticcheck // deprecated command kept for compatibility, see product bucket
	}
}

func getProductAPICall() func() api.Getter[model.Product] {
	return func() api.Getter[model.Product] {
		return client.Instance.ObjectStorage.Product //nolint:staticcheck // deprecated command kept for compatibility, see product bucket
	}
}

func init() {
	var objectStorageProductComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Product](
			service,
			component,
			getListObjectStorageProductsAPICall(),
		),
		command.NewGetCommand[any, model.Product](
			service,
			component,
			getProductAPICall(),
			getListObjectStorageProductsAPICall(),
		),
	)

	for _, c := range objectStorageProductComposite.GetCommands() {
		c.Deprecated = "use 'eosctl object-storage product bucket " + c.Name() + "' instead"
		CmdObjectStorageProduct.AddCommand(c)
	}

	CmdObjectStorageProduct.AddCommand(bucket.CmdBucketProduct)
}
