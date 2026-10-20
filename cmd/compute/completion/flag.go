package completion

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	objectstoragemodel "go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

func BuildComputeFlagCompletions(
	filters map[string]url.Values,
) map[string]cobra.CompletionFunc {
	result := make(map[string]cobra.CompletionFunc)

	command.AttachCompletionFunc(
		func() api.Lister[model.ListVM] {
			return client.Instance.Compute.VM
		},
		"vm-id",
		filters,
		result,
	)
	command.AttachCompletionFunc(
		func() api.Lister[model.VMGroup] {
			return client.Instance.Compute.VMGroup
		},
		"vm-group-id",
		filters,
		result,
	)
	command.AttachCompletionFunc(
		func() api.Lister[model.Block] {
			return client.Instance.Compute.Block
		},
		"block-id",
		filters,
		result,
	)
	command.AttachCompletionFunc(
		func() api.Lister[model.Network] {
			return client.Instance.Compute.Network
		},
		"network-id",
		filters,
		result,
	)

	command.AttachCompletionFunc(
		func() api.Lister[model.ACL] {
			return client.Instance.Compute.ACL
		},
		"acl-id",
		filters,
		result,
	)

	command.AttachCompletionFunc(
		func() api.Lister[model.Product] {
			return client.Instance.Compute.Product
		},
		"product-id",
		filters,
		result,
	)

	command.AttachCompletionFunc(
		func() api.Lister[objectstoragemodel.District] {
			return client.Instance.ObjectStorage.District
		},
		"district-id",
		filters,
		result,
	)

	command.AttachCompletionFunc(
		func() api.Lister[model.VMImage] {
			return client.Instance.Compute.VMImage
		},
		"image-id",
		filters,
		result,
	)
	command.AttachCompletionFunc(
		func() api.Lister[model.Template] {
			return client.Instance.Compute.VMTemplate
		},
		"template-id",
		filters,
		result,
	)
	// --listener-id takes the ID of a public IP.
	command.AttachCompletionFunc(
		func() api.Lister[model.PublicIP] {
			return client.Instance.Compute.PublicIP
		},
		"listener-id",
		filters,
		result,
	)
	// --acl-ids takes a list of ACL IDs, so it completes like --acl-id.
	result["acl-ids"] = result["acl-id"]
	// --network-ids takes a list of network IDs, so it completes like --network-id.
	result["network-ids"] = result["network-id"]

	return result
}
