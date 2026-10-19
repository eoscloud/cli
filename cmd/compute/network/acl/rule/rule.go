package rule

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
	service   = "compute"
	component = "acl-rule"
	groupID   = "acl-rule"
)

var CmdACLRule = &cobra.Command{
	Use:   "rule",
	Short: "Manage compute acl rule resources",
	Long:  "Manage eos cloud compute acl rule resources.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getCRUDClient() api.CRUDClient[
	model.ACLRuleList,
	model.ACLRuleRequest,
	model.ACLRuleRequest,
	model.PatchedACLRuleRequest,
	model.ACLRule,
] {
	return client.Instance.Compute.ACLRule
}

func getStatsAPICall() func() api.NoInputExecutor[commonmodel.Statistics] {
	return func() api.NoInputExecutor[commonmodel.Statistics] {
		return adapter.NewNoInputAdapter(client.Instance.Compute.ACLRule.Stats)
	}
}

func init() {
	// The selector handler has to be registered before NewCRUDCommand attaches
	// the request flags below.
	registerSelectorHandler()

	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)
	// The VM selector flags take VM IDs, so they complete like --vm-id.
	flagCompletions["source-vm"] = flagCompletions["vm-id"]
	flagCompletions["destination-vm"] = flagCompletions["vm-id"]
	// The group selector flags take VM group IDs.
	flagCompletions["source-group"] = flagCompletions["vm-group-id"]
	flagCompletions["destination-group"] = flagCompletions["vm-group-id"]
	flagCompletions["action"] = command.BuildStaticCompletionFunc(
		string(model.ActionAllow),
		string(model.ActionDrop),
	)
	flagCompletions["protocol"] = command.BuildStaticCompletionFunc(
		string(model.ProtocolTCP),
		string(model.ProtocolUDP),
		string(model.ProtocolICMP4),
		string(model.ProtocolICMP6),
		string(model.ProtocolAny),
	)

	var crud = command.NewCRUDCommand[
		model.ACLRuleList,
		model.ACLRuleRequest,
		model.ACLRuleRequest,
		model.PatchedACLRuleRequest,
		model.ACLRule,
	](
		service,
		component,
		getCRUDClient,
		flagCompletions,
	)

	var composite = command.NewCompositeCommand(append(crud.Commands(),
		command.NewNoInputExecuteCommand[commonmodel.Statistics, model.ACLRuleList](
			service,
			component,
			"stats",
			getStatsAPICall(),
			func() api.Lister[model.ACLRuleList] { return getCRUDClient() },
		),
	)...)

	CmdACLRule.AddGroup(&cobra.Group{
		ID:    groupID,
		Title: "ACL rule object commands",
	})
	for _, c := range composite.GetCommands() {
		c.GroupID = groupID
		CmdACLRule.AddCommand(c)
	}

}
