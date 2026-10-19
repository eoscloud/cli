package auditlog

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/auditlog/actiontype"
	"go.eoscloud.io/cli/cmd/auditlog/entry"
	"go.eoscloud.io/cli/cmd/auditlog/identity"
	"go.eoscloud.io/cli/cmd/auditlog/resource"
	"go.eoscloud.io/cli/cmd/auditlog/resourcekind"
	"go.eoscloud.io/cli/cmd/auditlog/service"
)

var AuditLog = &cobra.Command{
	Use:   "auditlog",
	Short: "Inspect the audit log",
	Long:  `Inspect eos cloud audit log entries and their filterable attribute values.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func Register(parent *cobra.Command) {
	AuditLog.AddCommand(entry.CmdEntry)
	AuditLog.AddCommand(actiontype.CmdActionType)
	AuditLog.AddCommand(identity.CmdIdentity)
	AuditLog.AddCommand(resource.CmdResource)
	AuditLog.AddCommand(resourcekind.CmdResourceKind)
	AuditLog.AddCommand(service.CmdService)
	parent.AddCommand(AuditLog)
}
