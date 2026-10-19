package billing

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/billing/account"
	"go.eoscloud.io/cli/cmd/billing/currency"
	"go.eoscloud.io/cli/cmd/billing/invoice"
	"go.eoscloud.io/cli/cmd/billing/invoiceitem"
	"go.eoscloud.io/cli/cmd/billing/invoiceposition"
)

var Billing = &cobra.Command{
	Use:   "billing",
	Short: "Inspect billing resources (read-only)",
	Long:  `Inspect eos cloud billing accounts, invoices and related resources. This is a read-only view; billing resources cannot be created, updated, or deleted through this CLI.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func Register(parent *cobra.Command) {
	Billing.AddCommand(account.CmdAccount)
	Billing.AddCommand(invoice.CmdInvoice)
	Billing.AddCommand(invoiceitem.CmdInvoiceItem)
	Billing.AddCommand(invoiceposition.CmdInvoicePosition)
	Billing.AddCommand(currency.CmdCurrency)
	parent.AddCommand(Billing)
}
