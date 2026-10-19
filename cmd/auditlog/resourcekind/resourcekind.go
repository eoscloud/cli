package resourcekind

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/auditlog"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service             = "auditlog"
	component           = "resource-kind"
	resourceKindGroupID = "resource-kind"
)

var CmdResourceKind = &cobra.Command{
	Use:   "resource-kind",
	Short: "List audit log resource kinds",
	Long:  `List the resource kinds recorded in the eos cloud audit log, for use with "auditlog entry list --filter resource_kind=...".`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[auditlog.ResourceKind] {
	return func() api.Lister[auditlog.ResourceKind] {
		return client.Instance.Auditlog.ResourceKind
	}
}

func init() {
	var resourceKindComposite = command.NewCompositeCommand(
		command.NewListCommand[any, auditlog.ResourceKind](
			service,
			component,
			listAPICall(),
		),
	)

	CmdResourceKind.AddGroup(&cobra.Group{
		ID:    resourceKindGroupID,
		Title: "Resource kind commands",
	})
	for _, c := range resourceKindComposite.GetCommands() {
		c.GroupID = resourceKindGroupID
		CmdResourceKind.AddCommand(c)
	}
}
