package product

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/object_storage/product/bucket"
)

var CmdObjectStorageProduct = &cobra.Command{
	Use:   "product",
	Short: "product",
	Long:  `eos cloud object storage product commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	CmdObjectStorageProduct.AddCommand(bucket.CmdBucketProduct)
}
