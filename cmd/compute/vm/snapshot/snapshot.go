package snapshot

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
	service         = "compute"
	component       = "snapshot"
	snapshotGroupID = "snapshot"
)

var CmdVMSnapshot = &cobra.Command{
	Use:   "snapshot",
	Short: "VM snapshot",
	Long:  `eos cloud virtual machine snapshot commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listSnapshotsAPICall() func() api.Lister[model.Snapshot] {
	return func() api.Lister[model.Snapshot] {
		return client.Instance.Compute.VMSnapshot
	}
}

func createSnapshotAPICall() func() api.Creator[model.SnapshotRequest, model.Snapshot] {
	return func() api.Creator[model.SnapshotRequest, model.Snapshot] {
		return client.Instance.Compute.VMSnapshot
	}
}

func detailSnapshotAPICall() func() api.Getter[model.Snapshot] {
	return func() api.Getter[model.Snapshot] {
		return client.Instance.Compute.VMSnapshot
	}
}

func deleteSnapshotAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Compute.VMSnapshot
	}
}

func actionSnapshotAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Compute.VMSnapshot
	}
}

func restoreSnapshotAPICall() func() api.NoInputExecutor[model.Snapshot] {
	return func() api.NoInputExecutor[model.Snapshot] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.VMSnapshot.Restore)
	}
}

func updateSnapshotAPICall() func() api.Updater[model.PatchedSnapshotRequest, model.Snapshot] {
	return func() api.Updater[model.PatchedSnapshotRequest, model.Snapshot] {
		return client.Instance.Compute.VMSnapshot
	}
}

func patchSnapshotAPICall() func() api.PartialUpdater[model.PatchedSnapshotRequest, model.Snapshot] {
	return func() api.PartialUpdater[model.PatchedSnapshotRequest, model.Snapshot] {
		return client.Instance.Compute.VMSnapshot
	}
}

func statsSnapshotAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.VMSnapshot.Stats)
	}
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)

	var vmSnapshotComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Snapshot](
			service,
			component,
			listSnapshotsAPICall(),
		),
		command.NewCreateCommand[model.SnapshotRequest, model.Snapshot](
			service,
			component,
			createSnapshotAPICall(),
			flagCompletions,
		),
		command.NewGetCommand[any, model.Snapshot](
			service,
			component,
			detailSnapshotAPICall(),
			listSnapshotsAPICall(),
		),
		command.NewUpdateCommand[model.PatchedSnapshotRequest, model.Snapshot](
			service,
			component,
			updateSnapshotAPICall(),
			listSnapshotsAPICall(),
			flagCompletions,
		),
		command.NewPatchCommand[model.PatchedSnapshotRequest, model.Snapshot](
			service,
			component,
			patchSnapshotAPICall(),
			listSnapshotsAPICall(),
			flagCompletions,
		),
		command.NewDeleteCommand[any, any](
			service,
			component,
			deleteSnapshotAPICall(),
			listSnapshotsAPICall(),
		),
		command.NewActionsCommand[any, any, model.Snapshot](
			service,
			component,
			actionSnapshotAPICall(),
			listSnapshotsAPICall(),
		),
		command.NewNoInputExecuteCommand[model.Snapshot](
			service,
			component,
			"restore",
			restoreSnapshotAPICall(),
			listSnapshotsAPICall(),
		),
		command.NewNoInputExecuteCommand[commonmodel.Statistics](
			service,
			component,
			"stats",
			statsSnapshotAPICall(),
			listSnapshotsAPICall(),
		),
	)

	CmdVMSnapshot.AddGroup(&cobra.Group{
		ID:    snapshotGroupID,
		Title: "VM snapshot commands",
	})
	for _, c := range vmSnapshotComposite.GetCommands() {
		c.GroupID = snapshotGroupID
		CmdVMSnapshot.AddCommand(c)
	}
}
