package entry

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/auditlog"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service      = "auditlog"
	component    = "entry"
	entryGroupID = "entry"
)

var CmdEntry = &cobra.Command{
	Use:   "entry",
	Short: "Inspect audit log entries",
	Long: `Inspect eos cloud audit log entries.

Filterable attributes: resource_id, resource_kind, type, service, realm_id,
timestamp__gte, timestamp__lte.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[auditlog.Entry] {
	return func() api.Lister[auditlog.Entry] {
		return client.Instance.Auditlog.AuditLog
	}
}

func getAPICall() func() api.Getter[auditlog.Entry] {
	return func() api.Getter[auditlog.Entry] {
		return adapter.NewGetterAdapter(client.Instance.Auditlog.AuditLog.Get)
	}
}

func init() {
	var entryComposite = command.NewCompositeCommand(
		command.NewListCommand[any, auditlog.Entry](
			service,
			component,
			listAPICall(),
		),
		command.NewGetCommand[any, auditlog.Entry, auditlog.Entry](
			service,
			component,
			getAPICall(),
			listAPICall(),
		),
	)

	CmdEntry.AddGroup(&cobra.Group{
		ID:    entryGroupID,
		Title: "Audit log entry commands",
	})
	for _, c := range entryComposite.GetCommands() {
		c.GroupID = entryGroupID
		CmdEntry.AddCommand(c)
	}
}
