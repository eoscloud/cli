package objectstorage

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/object_storage/bucket"
	"go.eoscloud.io/cli/cmd/object_storage/bucket_product"
	"go.eoscloud.io/cli/cmd/object_storage/district"
	"go.eoscloud.io/cli/cmd/object_storage/product"
	"go.eoscloud.io/cli/cmd/object_storage/user"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

var ObjectStorage = &cobra.Command{
	Use:   "object-storage",
	Short: "Manage object storage resources",
	Long:  `Manage eos cloud object storage resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getRealmStatsAPICall() api.NoInputExecutor[model.Statistics] {
	return adapter.NewCtxOnlyAdapter(client.Instance.ObjectStorage.Stats)
}

func getRealmListAPICall() api.Lister[model.Statistics] {
	return adapter.NewEmptyListerAdapter[model.Statistics]()
}

var realmStats = command.NewNoIDNoInputExecuteCommand[model.Statistics, model.Statistics](
	"object-storage",
	"",
	"stats",
	getRealmStatsAPICall,
	getRealmListAPICall,
)

func Register(parent *cobra.Command) {
	ObjectStorage.AddCommand(product.CmdObjectStorageProduct)
	ObjectStorage.AddCommand(bucket_product.CmdBucketProduct)
	ObjectStorage.AddCommand(district.CmdObjectStorageDistrict)
	ObjectStorage.AddCommand(user.CmdUser)
	ObjectStorage.AddCommand(bucket.CmdBucket)
	ObjectStorage.AddCommand(realmStats.GetCommand())
	parent.AddCommand(ObjectStorage)
}
