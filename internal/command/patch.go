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

type patchCommand[I, O, L any] struct {
	updatePartialOutputFlags *flags.OutputFormat
	updatePartialFileFlags   *flags.File

	*cobra.Command
}

func (c *patchCommand[I, O, L]) GetCommand() *cobra.Command {
	return c.Command
}

func NewPatchCommand[I, O, L any](
	service, component string,
	updatePartialAPICall func() api.PartialUpdater[I, O],
	listAPICall func() api.Lister[L],
	flagCompletions map[string]cobra.CompletionFunc,
) Command {

	var outputFlags = &flags.OutputFormat{}
	var fileFlags = &flags.File{}
	var objectFlags = flags.NewStructFlags[I]()

	var patchCmd = &cobra.Command{
		Use:   "patch",
		Short: fmt.Sprintf("Patches an existing %s %s resource", service, component),
		Long:  fmt.Sprintf("Patches a given EOS cloud %s %s resource.", service, component),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {

			m, err := buildObject[I](cmd, fileFlags, objectFlags)
			if err != nil {
				return err
			}
			output, template := outputFlags.GetValues()
			result, updateErr := updatePartialAPICall().UpdatePartial(cmd.Context(), args[0], m)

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

	patchCmd.Flags().SortFlags = false

	outputFlagSet := pflag.NewFlagSet("output", pflag.ExitOnError)
	outputFlagSet.SortFlags = false
	outputFlags.AttachFlags(outputFlagSet)
	patchCmd.Flags().AddFlagSet(outputFlagSet)

	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	generalFlagSet.SortFlags = false
	fileFlags.AttachFlags(generalFlagSet)
	patchCmd.Flags().AddFlagSet(generalFlagSet)

	objectSpecificFlagSet := pflag.NewFlagSet("object", pflag.ExitOnError)
	objectSpecificFlagSet.SortFlags = false
	objectFlags.AttachFlags(objectSpecificFlagSet)
	patchCmd.Flags().AddFlagSet(objectSpecificFlagSet)

	if markErr := markRequiredFlags(patchCmd, outputFlags, objectFlags); markErr != nil {
		_, _ = fmt.Fprintln(os.Stderr, markErr)
	}

	for flagName, completionFunc := range flagCompletions {
		flag := patchCmd.Flag(flagName)
		if flag == nil {
			continue
		}
		if regErr := patchCmd.RegisterFlagCompletionFunc(flagName, completionFunc); regErr != nil {
			_, _ = fmt.Fprintln(os.Stderr, regErr)
		}
	}

	return &patchCommand[I, O, L]{
		updatePartialOutputFlags: outputFlags,
		updatePartialFileFlags:   fileFlags,
		Command:                  patchCmd,
	}
}
