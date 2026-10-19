package account

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/cli/internal/format"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/billingaccount"
	"go.eoscloud.io/go-eoscloud/eoscloud/billing/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const accountGroupID = "account"

var CmdAccount = &cobra.Command{
	Use:   "account",
	Short: "Inspect billing accounts",
	Long:  `Inspect eos cloud billing accounts. Read-only: accounts cannot be created, updated, or deleted through this CLI.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getAPICall() func() api.Getter[model.BillingAccountItem] {
	return func() api.Getter[model.BillingAccountItem] {
		return client.Instance.Billing.BillingAccount
	}
}

// listAPICall has no backing List operation (the billing account API only
// supports Get by id); it exists solely to drive shell ID-completion for the
// get command, which always needs a Lister to complete against.
func listAPICall() func() api.Lister[model.BillingAccountItem] {
	return func() api.Lister[model.BillingAccountItem] {
		return adapter.NewEmptyListerAdapter[model.BillingAccountItem]()
	}
}

var (
	productIDFlag    string
	milliCreditsFlag uint64
	microCreditsFlag uint64
)

var outputFlags = &flags.OutputFormat{}

// resolveAccountID returns the billing account id to fetch: the explicitly
// given id, or the current login's organization id if none was given (an
// organization's billing account id is its organization id).
func resolveAccountID(args []string) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	if scope, id := client.CurrentScope(); scope == client.ScopeOrganization {
		return id, nil
	}
	return "", fmt.Errorf("no billing account id given and the current login is not organization-scoped; pass an id explicitly")
}

var getOutputFlags = &flags.OutputFormat{}

var getCmd = &cobra.Command{
	Use:   "get [id]",
	Short: "Display a billing account resource",
	Long: `Displays a given eos cloud billing account resource.

If id is omitted, it defaults to the current login's organization id.`,
	Args: cobra.MaximumNArgs(1),
	PreRunE: func(cmd *cobra.Command, args []string) error {
		return getOutputFlags.MarkRequiredFlags(cmd)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := resolveAccountID(args)
		if err != nil {
			return err
		}

		output, template := getOutputFlags.GetValues()
		result, fetchErr := getAPICall()().Get(cmd.Context(), id, url.Values{})
		return command.DisplayResult(cmd.OutOrStdout(), result, fetchErr, format.FormatterType(output), template)
	},
	ValidArgsFunction: command.BuildObjectIDCompletionFunc(listAPICall(), url.Values{}),
}

var creditInfoCmd = &cobra.Command{
	Use:   "credit-info",
	Short: "Price a given amount of credits for a billing account",
	Long: `Prices a given amount of credits for a billing account.

Exactly one of --milli-credits or --micro-credits must be provided; the
service accepts either and combines them (milli-credits*1000 + micro-credits).`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := billingaccount.GetCreditInfoOptions{
			ProductID:    productIDFlag,
			MilliCredits: milliCreditsFlag,
			MicroCredits: microCreditsFlag,
		}
		result, err := client.Instance.Billing.BillingAccount.GetCreditInfo(cmd.Context(), args[0], opts)
		output, template := outputFlags.GetValues()
		return command.DisplayResult(cmd.OutOrStdout(), result, err, format.FormatterType(output), template)
	},
	ValidArgsFunction: command.BuildObjectIDCompletionFunc(listAPICall(), url.Values{}),
}

func init() {
	getOutputFlags.AttachFlags(getCmd.Flags())

	fs := creditInfoCmd.Flags()
	fs.StringVar(&productIDFlag, "product-id", "", "Product to price the credits for.")
	fs.Uint64Var(&milliCreditsFlag, "milli-credits", 0, "Amount of milli-credits to price.")
	fs.Uint64Var(&microCreditsFlag, "micro-credits", 0, "Amount of micro-credits to price.")
	outputFlags.AttachFlags(fs)

	CmdAccount.AddGroup(&cobra.Group{
		ID:    accountGroupID,
		Title: "Billing account commands",
	})
	getCmd.GroupID = accountGroupID
	CmdAccount.AddCommand(getCmd)

	creditInfoCmd.GroupID = accountGroupID
	CmdAccount.AddCommand(creditInfoCmd)
}
