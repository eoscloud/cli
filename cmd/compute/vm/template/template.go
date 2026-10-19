package template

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
	component       = "template"
	templateGroupID = "template"
)

var CmdVMTemplate = &cobra.Command{
	Use:   "template",
	Short: "VM template",
	Long:  `eos cloud virtual machine template commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listTemplateAPICall() func() api.Lister[model.Template] {
	return func() api.Lister[model.Template] {
		return client.Instance.Compute.VMTemplate
	}
}

func createTemplateAPICall() func() api.Creator[model.TemplateRequest, model.Template] {
	return func() api.Creator[model.TemplateRequest, model.Template] {
		return client.Instance.Compute.VMTemplate
	}
}

func detailTemplateAPICall() func() api.Getter[model.Template] {
	return func() api.Getter[model.Template] {
		return client.Instance.Compute.VMTemplate
	}
}

func deleteTemplateAPICall() func() api.Deleter {
	return func() api.Deleter {
		return client.Instance.Compute.VMTemplate
	}
}

func actionTemplateAPICall() func() api.ServerSideActionsFetcher {
	return func() api.ServerSideActionsFetcher {
		return client.Instance.Compute.VMTemplate
	}
}

func updateTemplateAPICall() func() api.Updater[model.PatchedTemplateRequest, model.Template] {
	return func() api.Updater[model.PatchedTemplateRequest, model.Template] {
		return client.Instance.Compute.VMTemplate
	}
}

func patchTemplateAPICall() func() api.PartialUpdater[model.PatchedTemplateRequest, model.Template] {
	return func() api.PartialUpdater[model.PatchedTemplateRequest, model.Template] {
		return client.Instance.Compute.VMTemplate
	}
}

func statsTemplateAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.VMTemplate.Stats)
	}
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)

	var vmTemplateComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Template](
			service,
			component,
			listTemplateAPICall(),
		),
		command.NewCreateCommand[model.TemplateRequest, model.Template](
			service,
			component,
			createTemplateAPICall(),
			flagCompletions,
		),
		command.NewGetCommand[any, model.Template](
			service,
			component,
			detailTemplateAPICall(),
			listTemplateAPICall(),
		),
		command.NewUpdateCommand[model.PatchedTemplateRequest, model.Template](
			service,
			component,
			updateTemplateAPICall(),
			listTemplateAPICall(),
			flagCompletions,
		),
		command.NewPatchCommand[model.PatchedTemplateRequest, model.Template](
			service,
			component,
			patchTemplateAPICall(),
			listTemplateAPICall(),
			flagCompletions,
		),
		command.NewDeleteCommand[any, any](
			service,
			component,
			deleteTemplateAPICall(),
			listTemplateAPICall(),
		),
		command.NewActionsCommand[any, any, model.Template](
			service,
			component,
			actionTemplateAPICall(),
			listTemplateAPICall(),
		),
		command.NewNoInputExecuteCommand[commonmodel.Statistics](
			service,
			component,
			"stats",
			statsTemplateAPICall(),
			listTemplateAPICall(),
		),
	)

	CmdVMTemplate.AddGroup(&cobra.Group{
		ID:    templateGroupID,
		Title: "VM template commands",
	})
	for _, c := range vmTemplateComposite.GetCommands() {
		c.GroupID = templateGroupID
		CmdVMTemplate.AddCommand(c)
	}
}
