package volume

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/completion"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service       = "compute"
	component     = "volume"
	volumeGroupID = "volume"
)

var CmdVolume = &cobra.Command{
	Use:   "volume",
	Short: "Manage compute volume resources",
	Long:  `Manage eos cloud compute volume resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[model.ListVolume] {
	return func() api.Lister[model.ListVolume] {
		return client.Instance.Compute.Volume
	}
}

func createAPICall() func() api.Creator[model.VolumeRequest, model.VolumeDetail] {
	return func() api.Creator[model.VolumeRequest, model.VolumeDetail] {
		return client.Instance.Compute.Volume
	}
}

func getAPICall() func() api.Getter[model.VolumeDetail] {
	return func() api.Getter[model.VolumeDetail] {
		return client.Instance.Compute.Volume
	}
}

func updateAPICall() func() api.Updater[model.PatchedVolumeRequest, model.VolumeDetail] {
	return func() api.Updater[model.PatchedVolumeRequest, model.VolumeDetail] {
		return client.Instance.Compute.Volume
	}
}

func partialUpdateAPICall() func() api.PartialUpdater[model.PatchedVolumeRequest, model.VolumeDetail] {
	return func() api.PartialUpdater[model.PatchedVolumeRequest, model.VolumeDetail] {
		return client.Instance.Compute.Volume
	}
}

func deleteAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Compute.Volume
	}
}

func actionsAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Compute.Volume
	}
}

func attachAPICall() func() api.Executor[model.VolumeAttachRequest, model.VolumeDetail] {
	return func() api.Executor[model.VolumeAttachRequest, model.VolumeDetail] {
		return adapter.NewIOExecutorAdapter(client.Instance.Compute.Volume.Attach)
	}
}

func detachAPICall() func() api.NoInputExecutor[model.VolumeDetail] {
	return func() api.NoInputExecutor[model.VolumeDetail] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.Volume.Detach)
	}
}

func growAPICall() func() api.Executor[model.GrowVolumeRequest, model.VolumeDetail] {
	return func() api.Executor[model.GrowVolumeRequest, model.VolumeDetail] {
		return adapter.NewIOExecutorAdapter(client.Instance.Compute.Volume.Grow)
	}
}

func statsAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.Volume.Stats)
	}
}

func init() {

	flagFilters := map[string]url.Values{
		"vm-id": {
			"root_disk": {
				"false",
			},
		},
	}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)
	flagCompletions["storage-type"] = command.BuildStaticCompletionFunc(
		string(model.StorageTypeStandard),
		string(model.StorageTypeLocal),
	)

	var volumeCompositeCommand = command.NewCompositeCommand(
		// Volume CRUD commands
		command.NewListCommand[any, model.ListVolume](
			service,
			component,
			listAPICall(),
		),
		command.NewCreateCommand[model.VolumeRequest, model.VolumeDetail](
			service,
			component,
			createAPICall(),
			flagCompletions,
		),
		command.NewGetCommand[any, model.VolumeDetail](
			service,
			component,
			getAPICall(),
			listAPICall(),
		),
		command.NewUpdateCommand[model.PatchedVolumeRequest, model.VolumeDetail](
			service,
			component,
			updateAPICall(),
			listAPICall(),
			flagCompletions,
		),
		command.NewPatchCommand[model.PatchedVolumeRequest, model.VolumeDetail](
			service,
			component,
			partialUpdateAPICall(),
			listAPICall(),
			flagCompletions,
		),
		command.NewDeleteCommand[any, any](
			service,
			component,
			deleteAPICall(),
			listAPICall(),
		),
		// Volume action command
		command.NewActionsCommand[any, any, model.ListVolume](
			service,
			component,
			actionsAPICall(),
			listAPICall(),
		),
		// Volume action commands
		command.NewExecuteCommand[model.VolumeAttachRequest, model.VolumeDetail](
			service,
			component,
			"attach",
			attachAPICall(),
			listAPICall(),
			flagCompletions,
		),
		command.NewNoInputExecuteCommand[model.VolumeDetail](
			service,
			component,
			"detach",
			detachAPICall(),
			listAPICall(),
		),
		command.NewExecuteCommand[model.GrowVolumeRequest, model.VolumeDetail](
			service,
			component,
			"grow",
			growAPICall(),
			listAPICall(),
			flagCompletions,
		),
		command.NewNoInputExecuteCommand[commonmodel.Statistics, model.ListVolume](
			service,
			component,
			"stats",
			statsAPICall(),
			listAPICall(),
		),
	)

	CmdVolume.AddGroup(&cobra.Group{
		ID:    volumeGroupID,
		Title: "Volume object commands",
	})
	for _, c := range volumeCompositeCommand.GetCommands() {
		c.GroupID = volumeGroupID
		CmdVolume.AddCommand(c)
	}

}
