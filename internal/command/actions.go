package command

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/cli/internal/format"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

type actionsCommand[_, _, L any] struct {
	*cobra.Command
}

func (c *actionsCommand[_, _, L]) GetCommand() *cobra.Command {
	return c.Command
}

func NewActionsCommand[_, _, L any](
	service, component string,
	actionsAPICall func() api.ServerSideActionsFetcher,
	listAPICall func() api.Lister[L],
) Command {

	var outputFlags = &flags.OutputFormat{}

	var actionsCmd = &cobra.Command{
		Use:   "actions",
		Short: fmt.Sprintf("Show actions of a resource %s %s", service, component),
		Long:  fmt.Sprintf("Show EOS cloud resource actions %s %s.", service, component),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			objectID := args[0]

			o, template := outputFlags.GetValues()
			output := format.FormatterType(o)

			actions, actionsErr := actionsAPICall().Actions(cmd.Context(), objectID)
			if err := handleAPIError(actionsErr); err != nil {
				return err
			}
			return displayResult(
				cmd.OutOrStdout(),
				actions,
				actionsErr,
				output,
				template,
			)
		},
		ValidArgsFunction: BuildObjectIDCompletionFunc(listAPICall, url.Values{}),
	}

	outputFlagSet := pflag.NewFlagSet("output", pflag.ExitOnError)
	outputFlagSet.SortFlags = false
	outputFlags.AttachFlags(outputFlagSet)
	actionsCmd.Flags().AddFlagSet(outputFlagSet)

	return &actionsCommand[any, any, L]{
		actionsCmd,
	}
}
