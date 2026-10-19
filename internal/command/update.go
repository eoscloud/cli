package command

import (
	"fmt"
	"net/url"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/cli/internal/format"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

type updateCommand[I, O, L any] struct {
	updateOutputFlags *flags.OutputFormat
	updateFileFlags   *flags.File
	updateObjetFlags  *flags.StructFlags[I]
	*cobra.Command
}

func (c *updateCommand[I, O, L]) GetCommand() *cobra.Command {
	return c.Command
}

func NewUpdateCommand[I, O, L any](
	service, component string,
	updateAPICall func() api.Updater[I, O],
	listAPICall func() api.Lister[L],
	flagCompletions map[string]cobra.CompletionFunc,
) Command {

	var outputFlags = &flags.OutputFormat{}
	var fileFlags = &flags.File{}
	var objectFlags = flags.NewStructFlags[I]()

	var updateCmd = &cobra.Command{
		Use:   "update",
		Short: fmt.Sprintf("Update an existing %s %s resource", service, component),
		Long:  fmt.Sprintf("Updates a given EOS cloud %s %s resource.", service, component),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {

			model, err := buildObject[I](cmd, fileFlags, objectFlags)
			if err != nil {
				return err
			}

			output, template := outputFlags.GetValues()
			result, updateErr := updateAPICall().Update(cmd.Context(), args[0], model)

			return displayResult(
				cmd.OutOrStdout(),
				result,
				updateErr,
				format.FormatterType(output),
				template,
			)
		},
		ValidArgsFunction: BuildObjectIDCompletionFunc(listAPICall, url.Values{}),
	}

	updateCmd.Flags().SortFlags = false

	outputFlagSet := pflag.NewFlagSet("output", pflag.ExitOnError)
	outputFlagSet.SortFlags = false
	outputFlags.AttachFlags(outputFlagSet)
	updateCmd.Flags().AddFlagSet(outputFlagSet)

	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	generalFlagSet.SortFlags = false
	fileFlags.AttachFlags(generalFlagSet)
	updateCmd.Flags().AddFlagSet(generalFlagSet)

	objectSpecificFlagSet := pflag.NewFlagSet("object", pflag.ExitOnError)
	objectSpecificFlagSet.SortFlags = false
	objectFlags.AttachFlags(objectSpecificFlagSet)
	updateCmd.Flags().AddFlagSet(objectSpecificFlagSet)

	if markErr := markRequiredFlags(updateCmd, outputFlags, objectFlags); markErr != nil {
		_, _ = fmt.Fprintln(os.Stderr, markErr)
	}

	for flagName, completionFunc := range flagCompletions {
		flag := updateCmd.Flag(flagName)
		if flag == nil {
			continue
		}
		if regErr := updateCmd.RegisterFlagCompletionFunc(flagName, completionFunc); regErr != nil {
			_, _ = fmt.Fprintln(os.Stderr, regErr)
		}
	}

	return &updateCommand[I, O, L]{
		updateOutputFlags: outputFlags,
		updateFileFlags:   fileFlags,
		updateObjetFlags:  objectFlags,
		Command:           updateCmd,
	}
}
