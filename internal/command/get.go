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

type getCommand[_, O, L any] struct {
	getOutput *flags.OutputFormat
	*cobra.Command
}

func (c *getCommand[_, O, L]) GetCommand() *cobra.Command {
	return c.Command
}

func NewGetCommand[_, O, L any](
	service, component string,
	getAPICall func() api.Getter[O],
	listAPICall func() api.Lister[L],
) Command {
	var getOutput = flags.OutputFormat{}

	var getCmd = &cobra.Command{
		Use:   "get",
		Short: fmt.Sprintf("Display a %s %s resource", component, service),
		Long:  fmt.Sprintf("Displays a given eos cloud %s %s resource.", component, service),
		Args:  cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return getOutput.MarkRequiredFlags(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {

			output, template := getOutput.GetValues()
			result, fetchErr := getAPICall().Get(cmd.Context(), args[0], url.Values{})
			return displayResult(
				cmd.OutOrStdout(),
				result,
				fetchErr,
				format.FormatterType(output),
				template,
			)
		},
		ValidArgsFunction: BuildObjectIDCompletionFunc(listAPICall, url.Values{}),
	}

	getCmd.Flags().SortFlags = false

	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	getOutput.AttachFlags(generalFlagSet)
	getCmd.Flags().AddFlagSet(generalFlagSet)

	return &getCommand[any, O, L]{
		getOutput: &getOutput,
		Command:   getCmd,
	}
}
