package role

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/organization/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service     = "organization"
	component   = "role"
	roleGroupID = "role"
)

var CmdRole = &cobra.Command{
	Use:   "role",
	Short: "Manage roles",
	Long:  `Manage eos cloud organization assignable roles.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[model.Role] {
	return func() api.Lister[model.Role] {
		return client.Instance.Organization.Role
	}
}

func init() {
	var roleComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Role](
			service,
			component,
			listAPICall(),
		),
	)

	CmdRole.AddGroup(&cobra.Group{
		ID:    roleGroupID,
		Title: "Role object commands",
	})
	for _, c := range roleComposite.GetCommands() {
		c.GroupID = roleGroupID
		CmdRole.AddCommand(c)
	}
}
