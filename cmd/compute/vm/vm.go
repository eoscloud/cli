package vm

import (
	"context"
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/completion"
	"go.eoscloud.io/cli/cmd/compute/vm/console"
	"go.eoscloud.io/cli/cmd/compute/vm/exec"
	"go.eoscloud.io/cli/cmd/compute/vm/group"
	"go.eoscloud.io/cli/cmd/compute/vm/image"
	"go.eoscloud.io/cli/cmd/compute/vm/push"
	"go.eoscloud.io/cli/cmd/compute/vm/snapshot"
	"go.eoscloud.io/cli/cmd/compute/vm/template"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	vmclient "go.eoscloud.io/go-eoscloud/eoscloud/compute/vm"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service           = "compute"
	component         = "vm"
	vmGroupID         = "vm"
	vmImageGroupID    = "vm-image"
	vmSnapshotGroupID = "vm-snapshot"
	vmTemplateGroupID = "vm-template"
	vmGroupGroupID    = "vm-group"
)

var CmdVirtualMachine = &cobra.Command{
	Use:   "vm",
	Short: "Manage compute VM resources",
	Long:  `Manage eos cloud compute virtual machine resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListAPICall() func() api.Lister[model.ListVM] {
	return func() api.Lister[model.ListVM] {
		return client.Instance.Compute.VM
	}
}

func getCreateAPICall() func() api.Creator[model.VMRequest, model.VMDetail] {
	return func() api.Creator[model.VMRequest, model.VMDetail] {
		return client.Instance.Compute.VM
	}
}

func getGetAPICall() func() api.Getter[model.VMDetail] {
	return func() api.Getter[model.VMDetail] {
		return client.Instance.Compute.VM
	}
}

func getUpdateAPICall() func() api.Updater[model.PatchedVMRequest, model.VMDetail] {
	return func() api.Updater[model.PatchedVMRequest, model.VMDetail] {
		return client.Instance.Compute.VM
	}
}

func getPartialUpdateAPICall() func() api.PartialUpdater[model.PatchedVMRequest, model.VMDetail] {
	return func() api.PartialUpdater[model.PatchedVMRequest, model.VMDetail] {
		return client.Instance.Compute.VM
	}
}

func getDeleteAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Compute.VM
	}
}

func getActionsAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Compute.VM
	}
}

func newVMActionAPICall(
	actionFn func(apiClient vmclient.APIClient) func(context.Context, *string, *model.VMPowerActionRequest,
	) (*model.VMDetail, error)) func() api.Executor[model.VMPowerActionRequest, model.VMDetail] {
	return func() api.Executor[model.VMPowerActionRequest, model.VMDetail] {
		return adapter.NewIOExecutorAdapter(actionFn(client.Instance.Compute.VM))
	}
}

func getPowerOnAPICall() func() api.Executor[model.VMPowerActionRequest, model.VMDetail] {
	return newVMActionAPICall(
		func(c vmclient.APIClient) func(context.Context, *string, *model.VMPowerActionRequest) (*model.VMDetail, error) {
			return c.PowerOn
		},
	)
}

func getPowerOffAPICall() func() api.Executor[model.VMPowerActionRequest, model.VMDetail] {
	return newVMActionAPICall(
		func(c vmclient.APIClient) func(context.Context, *string, *model.VMPowerActionRequest) (*model.VMDetail, error) {
			return c.PowerOff
		},
	)
}

func getForcePowerOffAPICall() func() api.Executor[model.VMPowerActionRequest, model.VMDetail] {
	return newVMActionAPICall(
		func(c vmclient.APIClient) func(context.Context, *string, *model.VMPowerActionRequest) (*model.VMDetail, error) {
			return c.ForcePowerOff
		},
	)
}

func getRebootAPICall() func() api.Executor[model.VMPowerActionRequest, model.VMDetail] {
	return newVMActionAPICall(
		func(c vmclient.APIClient) func(context.Context, *string, *model.VMPowerActionRequest) (*model.VMDetail, error) {
			return c.Reboot
		},
	)
}

func getUpscaleVMAPICall() func() api.Executor[model.VMUpscaleRequest, model.VMDetail] {
	return func() api.Executor[model.VMUpscaleRequest, model.VMDetail] {
		return adapter.NewIOExecutorAdapter(client.Instance.Compute.VM.Upscale)
	}
}

func getChangeNetworkVMAPICall() func() api.Executor[model.VMChangeNetworkRequest, model.VMDetail] {
	return func() api.Executor[model.VMChangeNetworkRequest, model.VMDetail] {
		return adapter.NewIOExecutorAdapter(client.Instance.Compute.VM.ChangeNetwork)
	}
}

func getStatsAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.VM.Stats)
	}
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)

	var vmCompositeCommand = command.NewCompositeCommand(
		// VM commands
		command.NewListCommand[any, model.ListVM](
			service,
			component,
			getListAPICall(),
		),
		command.NewCreateCommand[model.VMRequest, model.VMDetail](
			service,
			component,
			getCreateAPICall(),
			flagCompletions,
			// --user_data takes a path; its file contents become the field value.
			"user_data",
		),
		command.NewGetCommand[any, model.VMDetail, model.ListVM](
			service,
			component,
			getGetAPICall(),
			getListAPICall(),
		),
		command.NewUpdateCommand[model.PatchedVMRequest, model.VMDetail, model.ListVM](
			service,
			component,
			getUpdateAPICall(),
			getListAPICall(),
			flagCompletions,
		),
		command.NewPatchCommand[model.PatchedVMRequest, model.VMDetail, model.ListVM](
			service,
			component,
			getPartialUpdateAPICall(),
			getListAPICall(),
			flagCompletions,
		),
		command.NewDeleteCommand[any, any, model.ListVM](
			service,
			component,
			getDeleteAPICall(),
			getListAPICall(),
		),
		command.NewActionsCommand[any, any, model.ListVM](
			service,
			component,
			getActionsAPICall(),
			getListAPICall(),
		),
		// Add VM actions
		command.NewExecuteCommand[model.VMPowerActionRequest, model.VMDetail, model.ListVM](
			service,
			component,
			"power-on",
			getPowerOnAPICall(),
			getListAPICall(),
			flagCompletions,
		),
		command.NewExecuteCommand[model.VMPowerActionRequest, model.VMDetail, model.ListVM](
			service,
			component,
			"power-off",
			getPowerOffAPICall(),
			getListAPICall(),
			flagCompletions,
		),
		command.NewExecuteCommand[model.VMPowerActionRequest, model.VMDetail, model.ListVM](
			service,
			component,
			"force-power-off",
			getForcePowerOffAPICall(),
			getListAPICall(),
			flagCompletions,
		),
		command.NewExecuteCommand[model.VMPowerActionRequest, model.VMDetail, model.ListVM](
			service,
			component,
			"reboot",
			getRebootAPICall(),
			getListAPICall(),
			flagCompletions,
		),
		command.NewExecuteCommand[model.VMUpscaleRequest, model.VMDetail, model.ListVM](
			service,
			component,
			"upscale",
			getUpscaleVMAPICall(),
			getListAPICall(),
			flagCompletions,
		),
		command.NewExecuteCommand[model.VMChangeNetworkRequest, model.VMDetail, model.ListVM](
			service,
			component,
			"change-network",
			getChangeNetworkVMAPICall(),
			getListAPICall(),
			flagCompletions,
		),
		command.NewNoInputExecuteCommand[commonmodel.Statistics, model.ListVM](
			service,
			component,
			"stats",
			getStatsAPICall(),
			getListAPICall(),
		),
	)

	CmdVirtualMachine.AddGroup(&cobra.Group{
		ID:    vmGroupID,
		Title: "VM object commands",
	})
	for _, c := range vmCompositeCommand.GetCommands() {
		c.GroupID = vmGroupID
		CmdVirtualMachine.AddCommand(c)
	}
	CmdVirtualMachine.AddCommand(console.CmdVirtualMachineConsole)
	CmdVirtualMachine.AddCommand(exec.CmdVirtualMachineExec)
	CmdVirtualMachine.AddCommand(push.CmdVirtualMachinePush)
	CmdVirtualMachine.AddGroup(&cobra.Group{
		ID:    vmImageGroupID,
		Title: "VM image sub commands",
	})
	image.CmdVMImage.GroupID = vmImageGroupID
	CmdVirtualMachine.AddCommand(image.CmdVMImage)

	CmdVirtualMachine.AddGroup(&cobra.Group{
		ID:    vmSnapshotGroupID,
		Title: "VM snapshot sub commands",
	})
	snapshot.CmdVMSnapshot.GroupID = vmSnapshotGroupID
	CmdVirtualMachine.AddCommand(snapshot.CmdVMSnapshot)

	CmdVirtualMachine.AddGroup(&cobra.Group{
		ID:    vmTemplateGroupID,
		Title: "VM template sub commands",
	})
	template.CmdVMTemplate.GroupID = vmTemplateGroupID
	CmdVirtualMachine.AddCommand(template.CmdVMTemplate)

	CmdVirtualMachine.AddGroup(&cobra.Group{
		ID:    vmGroupGroupID,
		Title: "VM groups sub commands",
	})
	group.CmdVMGroup.GroupID = vmGroupGroupID
	CmdVirtualMachine.AddCommand(group.CmdVMGroup)
}
