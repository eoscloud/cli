package invoiceitem

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service            = "billing"
	component          = "invoice-item"
	invoiceItemGroupID = "invoice-item"
)

var CmdInvoiceItem = &cobra.Command{
	Use:   "invoice-item",
	Short: "Inspect invoice items",
	Long: `Inspect eos cloud invoice items.

Filterable attributes: invoice_id, realm_id, resource_id, product_id.

Read-only: invoice items cannot be created, updated, or deleted through this CLI.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[model.InvoiceItem] {
	return func() api.Lister[model.InvoiceItem] {
		return client.Instance.Billing.InvoiceItem
	}
}

func init() {
	var invoiceItemComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.InvoiceItem](
			service,
			component,
			listAPICall(),
		),
	)

	CmdInvoiceItem.AddGroup(&cobra.Group{
		ID:    invoiceItemGroupID,
		Title: "Invoice item commands",
	})
	for _, c := range invoiceItemComposite.GetCommands() {
		c.GroupID = invoiceItemGroupID
		CmdInvoiceItem.AddCommand(c)
	}
}
