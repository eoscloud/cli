package invoiceposition

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service                = "billing"
	component              = "invoice-position"
	invoicePositionGroupID = "invoice-position"
)

var CmdInvoicePosition = &cobra.Command{
	Use:   "invoice-position",
	Short: "Inspect invoice positions",
	Long: `Inspect eos cloud invoice positions.

Filterable attributes: invoice_id, product_id, period__gte, period__lte.

Read-only: invoice positions cannot be created, updated, or deleted through this CLI.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[model.InvoicePosition] {
	return func() api.Lister[model.InvoicePosition] {
		return client.Instance.Billing.InvoicePosition
	}
}

func init() {
	var invoicePositionComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.InvoicePosition](
			service,
			component,
			listAPICall(),
		),
	)

	CmdInvoicePosition.AddGroup(&cobra.Group{
		ID:    invoicePositionGroupID,
		Title: "Invoice position commands",
	})
	for _, c := range invoicePositionComposite.GetCommands() {
		c.GroupID = invoicePositionGroupID
		CmdInvoicePosition.AddCommand(c)
	}
}
