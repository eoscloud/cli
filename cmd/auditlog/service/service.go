package service

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/auditlog"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service        = "auditlog"
	component      = "service"
	serviceGroupID = "service"
)

var CmdService = &cobra.Command{
	Use:   "service",
	Short: "List audit log services",
	Long:  `List the services recorded in the eos cloud audit log, for use with "auditlog entry list --filter service=...".`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[auditlog.Service] {
	return func() api.Lister[auditlog.Service] {
		return client.Instance.Auditlog.Service
	}
}

func init() {
	var serviceComposite = command.NewCompositeCommand(
		command.NewListCommand[any, auditlog.Service](
			service,
			component,
			listAPICall(),
		),
	)

	CmdService.AddGroup(&cobra.Group{
		ID:    serviceGroupID,
		Title: "Service commands",
	})
	for _, c := range serviceComposite.GetCommands() {
		c.GroupID = serviceGroupID
		CmdService.AddCommand(c)
	}
}
