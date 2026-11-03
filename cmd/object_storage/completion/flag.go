package completion

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

func BuildObjectStorageFlagCompletions(
	filters map[string]url.Values,
) map[string]cobra.CompletionFunc {
	result := make(map[string]cobra.CompletionFunc)

	command.AttachCompletionFunc(
		func() api.Lister[model.District] {
			return client.Instance.ObjectStorage.District
		},
		"district-id",
		filters,
		result,
	)
	command.AttachCompletionFunc(
		func() api.Lister[model.BucketProduct] {
			return client.Instance.ObjectStorage.BucketProduct
		},
		"product-id",
		filters,
		result,
	)

	return result
}
