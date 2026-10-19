package ip

import (
	"net/url"
	"strconv"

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
	service   = "compute"
	component = "public-ip"
	groupID   = "public-ip"
)

var CmdPublicIP = &cobra.Command{
	Use:   "public-ip",
	Short: "Manage compute network public-ip resources",
	Long:  `Manage eos cloud compute network public-ip resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {

	var getListAPICall = func() api.Lister[model.PublicIP] {
		return client.Instance.Compute.PublicIP
	}
	var getCreateAPICall = func() api.Creator[model.PublicIPRequest, model.PublicIP] {
		return client.Instance.Compute.PublicIP
	}
	var getGetAPICall = func() api.Getter[model.PublicIP] {
		return client.Instance.Compute.PublicIP
	}
	var getDeleteAPICall = func() api.Deleter {
		return client.Instance.Compute.PublicIP
	}
	var getUpdateAPICall = func() api.Updater[model.PatchedPublicIPRequest, model.PublicIP] {
		return client.Instance.Compute.PublicIP
	}
	var getPartialUpdateAPICall = func() api.PartialUpdater[model.PatchedPublicIPRequest, model.PublicIP] {
		return client.Instance.Compute.PublicIP
	}
	var getAttachAPICall = func() api.Executor[model.PublicIPAttachRequest, model.PublicIP] {
		return adapter.NewIOExecutorAdapter(client.Instance.Compute.PublicIP.Attach)
	}
	var getDetachAPICall = func() api.NoInputExecutor[model.PublicIP] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.PublicIP.Detach)
	}
	var getStatsAPICall = func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.PublicIP.Stats)
	}

	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)
	flagCompletions["ip-family"] = command.BuildStaticCompletionFunc(
		strconv.Itoa(int(model.IpFamily4)),
		strconv.Itoa(int(model.IpFamily6)),
	)

	var composite = command.NewCompositeCommand(
		command.NewListCommand[any, model.PublicIP](
			service,
			component,
			getListAPICall,
		),
		command.NewCreateCommand[model.PublicIPRequest, model.PublicIP](
			service,
			component,
			getCreateAPICall,
			flagCompletions,
		),
		command.NewGetCommand[any, model.PublicIP](
			service,
			component,
			getGetAPICall,
			getListAPICall,
		),
		command.NewUpdateCommand[model.PatchedPublicIPRequest, model.PublicIP](
			service,
			component,
			getUpdateAPICall,
			getListAPICall,
			flagCompletions,
		),
		command.NewPatchCommand[model.PatchedPublicIPRequest, model.PublicIP](
			service,
			component,
			getPartialUpdateAPICall,
			getListAPICall,
			flagCompletions,
		),
		command.NewDeleteCommand[any, any](
			service,
			component,
			getDeleteAPICall,
			getListAPICall,
		),
		command.NewExecuteCommand[model.PublicIPAttachRequest, model.PublicIP](
			service,
			component,
			"attach-vm",
			getAttachAPICall,
			getListAPICall,
			flagCompletions,
		),
		command.NewNoInputExecuteCommand[model.PublicIP](
			service,
			component,
			"detach-vm",
			getDetachAPICall,
			getListAPICall,
		),
		command.NewNoInputExecuteCommand[commonmodel.Statistics](
			service,
			component,
			"stats",
			getStatsAPICall,
			getListAPICall,
		),
	)

	CmdPublicIP.AddGroup(&cobra.Group{
		ID:    groupID,
		Title: "Public IP object commands",
	})
	for _, c := range composite.GetCommands() {
		c.GroupID = groupID
		CmdPublicIP.AddCommand(c)
	}
}
