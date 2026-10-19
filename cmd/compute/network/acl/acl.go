package acl

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/completion"
	"go.eoscloud.io/cli/cmd/compute/network/acl/rule"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "acl"
	groupID   = "acl"
)

var CmdACL = &cobra.Command{
	Use:   "acl",
	Short: "Manage compute ACL resources",
	Long:  `Manage eos cloud compute ACL resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getCRUDClient() api.CRUDClient[
	model.ACL,
	model.ACLRequest,
	model.ACLRequest,
	model.ACLRequest,
	model.ACL,
] {
	return client.Instance.Compute.ACL
}

func getStatsAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.ACL.Stats)
	}
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)

	var crud = command.NewCRUDCommand[
		model.ACL,
		model.ACLRequest,
		model.ACLRequest,
		model.ACLRequest,
		model.ACL,
	](
		service,
		component,
		getCRUDClient,
		flagCompletions,
	)

	var composite = command.NewCompositeCommand(append(crud.Commands(),
		command.NewNoInputExecuteCommand[commonmodel.Statistics, model.ACL](
			service,
			component,
			"stats",
			getStatsAPICall(),
			func() api.Lister[model.ACL] { return getCRUDClient() },
		),
	)...)

	CmdACL.AddGroup(&cobra.Group{
		ID:    groupID,
		Title: "ACL object commands",
	})
	for _, c := range composite.GetCommands() {
		c.GroupID = groupID
		CmdACL.AddCommand(c)
	}

	CmdACL.AddGroup(&cobra.Group{
		ID:    "acl-sub",
		Title: "ACL related sub commands",
	})
	rule.CmdACLRule.GroupID = "acl-sub"
	CmdACL.AddCommand(rule.CmdACLRule)
}
