package bucket

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "object-storage"
	component = "bucket-product"
)

var CmdBucketProduct = &cobra.Command{
	Use:   "bucket",
	Short: "bucket product",
	Long:  `eos cloud object storage bucket product commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListBucketProductsAPICall() func() api.Lister[model.BucketProduct] {
	return func() api.Lister[model.BucketProduct] {
		return client.Instance.ObjectStorage.BucketProduct
	}
}

func getBucketProductAPICall() func() api.Getter[model.BucketProduct] {
	return func() api.Getter[model.BucketProduct] {
		return client.Instance.ObjectStorage.BucketProduct
	}
}

func init() {
	var bucketProductComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.BucketProduct](
			service,
			component,
			getListBucketProductsAPICall(),
		),
		command.NewGetCommand[any, model.BucketProduct](
			service,
			component,
			getBucketProductAPICall(),
			getListBucketProductsAPICall(),
		),
	)

	for _, c := range bucketProductComposite.GetCommands() {
		CmdBucketProduct.AddCommand(c)
	}
}
