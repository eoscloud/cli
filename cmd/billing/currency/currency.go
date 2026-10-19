package currency

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service         = "billing"
	component       = "currency"
	currencyGroupID = "currency"
)

var CmdCurrency = &cobra.Command{
	Use:   "currency",
	Short: "List billing currencies",
	Long:  `List the currencies available for billing (i.e. that have a defined credit price).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func listAPICall() func() api.Lister[model.Currency] {
	return func() api.Lister[model.Currency] {
		return client.Instance.Billing.Currency
	}
}

func init() {
	var currencyComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.Currency](
			service,
			component,
			listAPICall(),
		),
	)

	CmdCurrency.AddGroup(&cobra.Group{
		ID:    currencyGroupID,
		Title: "Currency commands",
	})
	for _, c := range currencyComposite.GetCommands() {
		c.GroupID = currencyGroupID
		CmdCurrency.AddCommand(c)
	}
}
