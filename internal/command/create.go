package command

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/cli/internal/format"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

type createCommand[C, D any] struct {
	createObjectOutput *flags.OutputFormat
	createFileFlags    *flags.File
	createObjetFlags   *flags.StructFlags[C]
	*cobra.Command
}

func (c *createCommand[C, D]) GetCommand() *cobra.Command {
	return c.Command
}

func NewCreateCommand[C, D any](
	service, component string,
	createAPICall func() api.Creator[C, D],
	flagCompletions map[string]cobra.CompletionFunc,
	fileFields ...string,
) Command {

	var outputFlags = &flags.OutputFormat{}
	var fileFlags = &flags.File{}
	var objectFlags = flags.NewStructFlags[C]()

	var createCmd = &cobra.Command{
		Use:   "create",
		Short: fmt.Sprintf("Create a new %s %s resource", service, component),
		Long:  fmt.Sprintf("Creates an EOS cloud %s %s resource.", service, component),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {

			model, err := buildObject[C](cmd, fileFlags, objectFlags, fileFields...)
			if err != nil {
				return err
			}

			output, template := outputFlags.GetValues()
			result, createErr := createAPICall().Create(cmd.Context(), model)

			return displayResult(
				cmd.OutOrStdout(),
				result,
				createErr,
				format.FormatterType(output),
				template,
			)
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
	}

	createCmd.Flags().SortFlags = false

	outputFlagSet := pflag.NewFlagSet("output", pflag.ExitOnError)
	outputFlagSet.SortFlags = false
	outputFlags.AttachFlags(outputFlagSet)
	createCmd.Flags().AddFlagSet(outputFlagSet)

	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	generalFlagSet.SortFlags = false
	fileFlags.AttachFlags(generalFlagSet)
	createCmd.Flags().AddFlagSet(generalFlagSet)

	objectSpecificFlagSet := pflag.NewFlagSet("object", pflag.ExitOnError)
	objectSpecificFlagSet.SortFlags = false
	objectFlags.AttachFlags(objectSpecificFlagSet)
	createCmd.Flags().AddFlagSet(objectSpecificFlagSet)

	if markErr := markRequiredFlags(createCmd, outputFlags, objectFlags); markErr != nil {
		_, _ = fmt.Fprintln(os.Stderr, markErr)
	}

	for flagName, completionFunc := range flagCompletions {
		flag := createCmd.Flag(flagName)
		if flag == nil {
			continue
		}
		if regErr := createCmd.RegisterFlagCompletionFunc(flagName, completionFunc); regErr != nil {
			_, _ = fmt.Fprintln(os.Stderr, regErr)
		}
	}

	return &createCommand[C, D]{
		createObjectOutput: outputFlags,
		createFileFlags:    fileFlags,
		createObjetFlags:   objectFlags,
		Command:            createCmd,
	}
}
