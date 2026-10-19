package identity

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/auditlog"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service         = "auditlog"
	component       = "identity"
	identityGroupID = "identity"
)

var CmdIdentity = &cobra.Command{
	Use:   "identity",
	Short: "List audit log identities",
	Long:  `List the identities recorded in the eos cloud audit log, for use with "auditlog entry list --filter identity_id=...".`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[auditlog.Identity] {
	return func() api.Lister[auditlog.Identity] {
		return client.Instance.Auditlog.Identity
	}
}

func init() {
	var identityComposite = command.NewCompositeCommand(
		command.NewListCommand[any, auditlog.Identity](
			service,
			component,
			listAPICall(),
		),
	)

	CmdIdentity.AddGroup(&cobra.Group{
		ID:    identityGroupID,
		Title: "Identity commands",
	})
	for _, c := range identityComposite.GetCommands() {
		c.GroupID = identityGroupID
		CmdIdentity.AddCommand(c)
	}
}
