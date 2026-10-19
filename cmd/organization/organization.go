package organization

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/organization/clientcredential"
	"go.eoscloud.io/cli/cmd/organization/invitation"
	"go.eoscloud.io/cli/cmd/organization/member"
	orgresource "go.eoscloud.io/cli/cmd/organization/organization"
	"go.eoscloud.io/cli/cmd/organization/realm"
	"go.eoscloud.io/cli/cmd/organization/role"
)

var Organization = &cobra.Command{
	Use:   "organization",
	Short: "Manage organization resources",
	Long:  `Manage eos cloud organization resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func Register(parent *cobra.Command) {
	Organization.AddCommand(orgresource.CmdOrganization)
	Organization.AddCommand(realm.CmdRealm)
	Organization.AddCommand(member.CmdMember)
	Organization.AddCommand(role.CmdRole)
	Organization.AddCommand(invitation.CmdInvitation)
	Organization.AddCommand(clientcredential.CmdClientCredential)
	parent.AddCommand(Organization)
}
