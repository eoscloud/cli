package group

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/completion"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service        = "compute"
	component      = "group"
	vmGroupGroupID = "group"
)

var CmdVMGroup = &cobra.Command{
	Use:   "group",
	Short: "VM group",
	Long:  `eos cloud virtual machine group commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listVMGroupAPICall() func() api.Lister[model.VMGroup] {
	return func() api.Lister[model.VMGroup] {
		return client.Instance.Compute.VMGroup
	}
}

func createVMGroupAPICall() func() api.Creator[model.VMGroupRequest, model.VMGroup] {
	return func() api.Creator[model.VMGroupRequest, model.VMGroup] {
		return client.Instance.Compute.VMGroup
	}
}

func detailVMGroupAPICall() func() api.Getter[model.VMGroup] {
	return func() api.Getter[model.VMGroup] {
		return client.Instance.Compute.VMGroup
	}
}

func deleteVMGroupAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Compute.VMGroup
	}
}

func actionVMGroupAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Compute.VMGroup
	}
}

func updateVMGroupAPICall() func() api.Updater[model.PatchedVMGroupRequest, model.VMGroup] {
	return func() api.Updater[model.PatchedVMGroupRequest, model.VMGroup] {
		return client.Instance.Compute.VMGroup
	}
}

func patchVMGroupAPICall() func() api.PartialUpdater[model.PatchedVMGroupRequest, model.VMGroup] {
	return func() api.PartialUpdater[model.PatchedVMGroupRequest, model.VMGroup] {
		return client.Instance.Compute.VMGroup
	}
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)

	var vmGroupComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.VMGroup](
			service,
			component,
			listVMGroupAPICall(),
		),
		command.NewCreateCommand[model.VMGroupRequest, model.VMGroup](
			service,
			component,
			createVMGroupAPICall(),
			flagCompletions,
		),
		command.NewGetCommand[any, model.VMGroup](
			service,
			component,
			detailVMGroupAPICall(),
			listVMGroupAPICall(),
		),
		command.NewUpdateCommand[model.PatchedVMGroupRequest, model.VMGroup](
			service,
			component,
			updateVMGroupAPICall(),
			listVMGroupAPICall(),
			flagCompletions,
		),
		command.NewPatchCommand[model.PatchedVMGroupRequest, model.VMGroup](
			service,
			component,
			patchVMGroupAPICall(),
			listVMGroupAPICall(),
			flagCompletions,
		),
		command.NewDeleteCommand[any, any](
			service,
			component,
			deleteVMGroupAPICall(),
			listVMGroupAPICall(),
		),
		command.NewActionsCommand[any, any, model.VMGroup](
			service,
			component,
			actionVMGroupAPICall(),
			listVMGroupAPICall(),
		),
	)

	CmdVMGroup.AddGroup(&cobra.Group{
		ID:    vmGroupGroupID,
		Title: "VM group commands",
	})
	for _, c := range vmGroupComposite.GetCommands() {
		c.GroupID = vmGroupGroupID
		CmdVMGroup.AddCommand(c)
	}
}
