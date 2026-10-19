package bucket

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/object_storage/completion"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service    = "bucket"
	component  = "bucket"
	keyGroupID = "bucket"
)

var CmdBucket = &cobra.Command{
	Use:   "bucket",
	Short: "Manage object storage bucket resources",
	Long:  `Manage eos cloud object storage bucket resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getBucketCrudAPICall() api.CRUDClient[
	model.Bucket,
	model.BucketRequest,
	model.PatchedBucketRequest,
	model.PatchedBucketRequest,
	model.Bucket,
] {
	return client.Instance.ObjectStorage.Bucket
}

func getBucketRecoverPolicyAPICall() api.NoInputExecutor[model.Bucket] {
	return adapter.NewNoInputAdapter[model.Bucket](client.Instance.ObjectStorage.Bucket.RecoverPolicy)
}

func getBucketListAPICall() api.Lister[model.Bucket] {
	return client.Instance.ObjectStorage.Bucket
}

func getBucketGrowAPICall() api.Executor[model.BucketGrowRequest, model.Bucket] {
	return adapter.NewIOExecutorAdapter(client.Instance.ObjectStorage.Bucket.Grow)
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildObjectStorageFlagCompletions(flagFilters)

	crud := command.NewCRUDCommand[
		model.Bucket,
		model.BucketRequest,
		model.PatchedBucketRequest,
		model.PatchedBucketRequest,
		model.Bucket,
	](
		service,
		component,
		getBucketCrudAPICall,
		flagCompletions,
	)
	growBucketAction := command.NewExecuteCommand[model.BucketGrowRequest, model.Bucket](
		service,
		component,
		"grow",
		getBucketGrowAPICall,
		getBucketListAPICall,
		flagCompletions,
	)
	recoverPolicyAction := command.NewNoInputExecuteCommand[model.Bucket](
		service,
		component,
		"recover-policy",
		getBucketRecoverPolicyAPICall,
		getBucketListAPICall,
	)

	compositeCommand := make([]*cobra.Command, 0)
	compositeCommand = append(compositeCommand, crud.GetCommands()...)
	compositeCommand = append(compositeCommand, recoverPolicyAction.GetCommand())
	compositeCommand = append(compositeCommand, growBucketAction.GetCommand())

	CmdBucket.AddGroup(&cobra.Group{
		ID:    keyGroupID,
		Title: "Bucket object commands",
	})
	for _, c := range compositeCommand {
		c.GroupID = keyGroupID
		CmdBucket.AddCommand(c)
	}
}
