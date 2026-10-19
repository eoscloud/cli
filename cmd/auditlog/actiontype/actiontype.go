package actiontype

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/auditlog"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service           = "auditlog"
	component         = "action-type"
	actionTypeGroupID = "action-type"
)

var CmdActionType = &cobra.Command{
	Use:   "action-type",
	Short: "List audit log action types",
	Long:  `List the action types recorded in the eos cloud audit log, for use with "auditlog entry list --filter type=...".`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[auditlog.ActionType] {
	return func() api.Lister[auditlog.ActionType] {
		return client.Instance.Auditlog.ActionType
	}
}

func init() {
	var actionTypeComposite = command.NewCompositeCommand(
		command.NewListCommand[any, auditlog.ActionType](
			service,
			component,
			listAPICall(),
		),
	)

	CmdActionType.AddGroup(&cobra.Group{
		ID:    actionTypeGroupID,
		Title: "Action type commands",
	})
	for _, c := range actionTypeComposite.GetCommands() {
		c.GroupID = actionTypeGroupID
		CmdActionType.AddCommand(c)
	}
}
