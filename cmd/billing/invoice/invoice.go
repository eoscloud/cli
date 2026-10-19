package invoice

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service        = "billing"
	component      = "invoice"
	invoiceGroupID = "invoice"
)

var CmdInvoice = &cobra.Command{
	Use:   "invoice",
	Short: "Inspect invoices",
	Long:  `Inspect eos cloud invoices. Read-only: invoices cannot be created, updated, or deleted through this CLI.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[model.Invoice] {
	return func() api.Lister[model.Invoice] {
		return client.Instance.Billing.Invoice
	}
}

func getAPICall() func() api.Getter[model.Invoice] {
	return func() api.Getter[model.Invoice] {
		return client.Instance.Billing.Invoice
	}
}

func init() {
	var invoiceComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Invoice](
			service,
			component,
			listAPICall(),
		),
		command.NewGetCommand[any, model.Invoice, model.Invoice](
			service,
			component,
			getAPICall(),
			listAPICall(),
		),
	)

	CmdInvoice.AddGroup(&cobra.Group{
		ID:    invoiceGroupID,
		Title: "Invoice commands",
	})
	for _, c := range invoiceComposite.GetCommands() {
		c.GroupID = invoiceGroupID
		CmdInvoice.AddCommand(c)
	}
}
