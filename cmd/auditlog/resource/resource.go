package resource

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/auditlog"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service         = "auditlog"
	component       = "resource"
	resourceGroupID = "resource"
)

var CmdResource = &cobra.Command{
	Use:   "resource",
	Short: "List audit log resources",
	Long:  `List the resources recorded in the eos cloud audit log, for use with "auditlog entry list --filter resource_id=...".`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[auditlog.Resource] {
	return func() api.Lister[auditlog.Resource] {
		return client.Instance.Auditlog.Resource
	}
}

func init() {
	var resourceComposite = command.NewCompositeCommand(
		command.NewListCommand[any, auditlog.Resource](
			service,
			component,
			listAPICall(),
		),
	)

	CmdResource.AddGroup(&cobra.Group{
		ID:    resourceGroupID,
		Title: "Resource commands",
	})
	for _, c := range resourceComposite.GetCommands() {
		c.GroupID = resourceGroupID
		CmdResource.AddCommand(c)
	}
}
