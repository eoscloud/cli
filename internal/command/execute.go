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

const (
	descriptionLong  = "Executes %s on an EOS cloud %s %s resource."
	descriptionShort = "Executes %s on %s %s resource"
)

type executeCommand[I, O, L any] struct {
	outputFlags *flags.OutputFormat
	objectFlags *flags.StructFlags[I]
	*cobra.Command
}

func (e *executeCommand[I, O, L]) GetCommand() *cobra.Command {
	return e.Command
}

func NewExecuteCommand[I, O, L any](
	service, component, action string,
	executeAPICall func() api.Executor[I, O],
	listAPICall func() api.Lister[L],
	flagCompletions map[string]cobra.CompletionFunc,
) Command {

	var outputFlags = &flags.OutputFormat{}
	var fileFlags = &flags.File{}
	var objectFlags = flags.NewStructFlags[I]()

	var executeCmd = &cobra.Command{
		Use:   action,
		Short: fmt.Sprintf(descriptionShort, action, service, component),
		Long:  fmt.Sprintf(descriptionLong, action, service, component),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {

			vmID := args[0]
			input, err := buildObject[I](cmd, fileFlags, objectFlags)
			if err != nil {
				return err
			}

			output, template := outputFlags.GetValues()
			result, fetchErr := executeAPICall().Execute(cmd.Context(), &vmID, input)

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

	executeCmd.Flags().SortFlags = false

	groups := map[*pflag.FlagSet]string{}
	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	generalFlagSet.SortFlags = false
	outputFlags.AttachFlags(generalFlagSet)
	fileFlags.AttachFlags(generalFlagSet)
	executeCmd.Flags().AddFlagSet(generalFlagSet)
	groups[generalFlagSet] = "general"

	objectSpecificFlagSet := pflag.NewFlagSet("object", pflag.ExitOnError)
	objectSpecificFlagSet.SortFlags = false
	objectFlags.AttachFlags(objectSpecificFlagSet)
	executeCmd.Flags().AddFlagSet(objectSpecificFlagSet)
	groups[objectSpecificFlagSet] = "object"

	if markErr := markRequiredFlags(executeCmd, outputFlags, objectFlags); markErr != nil {
		_, _ = fmt.Fprintln(os.Stderr, markErr)
	}

	for flagName, completionFunc := range flagCompletions {
		flag := executeCmd.Flag(flagName)
		if flag == nil {
			continue
		}
		if regErr := executeCmd.RegisterFlagCompletionFunc(flagName, completionFunc); regErr != nil {
			_, _ = fmt.Fprintln(os.Stderr, regErr)
		}
	}

	return &executeCommand[I, O, L]{
		outputFlags: outputFlags,
		objectFlags: objectFlags,
		Command:     executeCmd,
	}
}

type noInputExecuteCommand[O, L any] struct {
	outputFlags *flags.OutputFormat
	*cobra.Command
}

func (e *noInputExecuteCommand[O, L]) GetCommand() *cobra.Command {
	return e.Command
}

func NewNoInputExecuteCommand[O, L any](
	service, component, action string,
	getExecutorCall func() api.NoInputExecutor[O],
	listAPICall func() api.Lister[L],
) Command {

	var outputFlags = &flags.OutputFormat{}

	var executeCmd = &cobra.Command{
		Use:   action,
		Short: fmt.Sprintf(descriptionShort, action, service, component),
		Long:  fmt.Sprintf(descriptionLong, action, service, component),
		Args:  cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return outputFlags.MarkRequiredFlags(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {

			snapshotID := args[0]

			result, fetchErr := getExecutorCall().Execute(cmd.Context(), &snapshotID)
			if fetchErr != nil {
				return fetchErr
			}

			output, template := outputFlags.GetValues()
			return format.DisplayObject(cmd.OutOrStdout(), format.FormatterType(output), template, result)
		},
		ValidArgsFunction: BuildObjectIDCompletionFunc(listAPICall, url.Values{}),
	}

	executeCmd.Flags().SortFlags = false
	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	outputFlags.AttachFlags(generalFlagSet)
	executeCmd.Flags().AddFlagSet(generalFlagSet)

	return &noInputExecuteCommand[O, L]{
		outputFlags: outputFlags,
		Command:     executeCmd,
	}
}

type noIOExecuteCommand[L any] struct {
	*cobra.Command
}

func (e *noIOExecuteCommand[L]) GetCommand() *cobra.Command {
	return e.Command
}

func NewNoIOExecuteCommand[L any](
	service, component, action string,
	getExecutorCall func() api.NoIOExecutor,
	listAPICall func() api.Lister[L],
) Command {

	var outputFlags = &flags.OutputFormat{}

	var executeCmd = &cobra.Command{
		Use:   action,
		Short: fmt.Sprintf(descriptionShort, action, service, component),
		Long:  fmt.Sprintf(descriptionLong, action, service, component),
		Args:  cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return outputFlags.MarkRequiredFlags(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {

			objectID := new(args[0])
			execErr := getExecutorCall().Execute(cmd.Context(), objectID)
			if execErr != nil {
				return execErr
			}

			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Successfully executed %s on %s %s resource.\n", action, service, component)
			return nil
		},
		ValidArgsFunction: BuildObjectIDCompletionFunc(listAPICall, url.Values{}),
	}

	executeCmd.Flags().SortFlags = false
	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	outputFlags.AttachFlags(generalFlagSet)
	executeCmd.Flags().AddFlagSet(generalFlagSet)

	return &noIOExecuteCommand[L]{
		Command: executeCmd,
	}
}

type noOutputExecuteCommand[I, L any] struct {
	fileFlags   *flags.File
	objectFlags *flags.StructFlags[I]
	*cobra.Command
}

func (e *noOutputExecuteCommand[I, L]) GetCommand() *cobra.Command {
	return e.Command
}

func NewNoOutputExecuteCommand[I, L any](
	service, component, action string,
	getExecutorCall func() api.NoResultExecutor[I],
	listAPICall func() api.Lister[L],
) Command {

	var fileFlags = &flags.File{}
	var objectFlags = flags.NewStructFlags[I]()

	var executeCmd = &cobra.Command{
		Use:   action,
		Short: fmt.Sprintf(descriptionShort, action, service, component),
		Long:  fmt.Sprintf(descriptionLong, action, service, component),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {

			model, err := buildObject[I](cmd, fileFlags, objectFlags)
			if err != nil {
				return err
			}

			return getExecutorCall().Execute(cmd.Context(), new(args[0]), model)
		},
		ValidArgsFunction: BuildObjectIDCompletionFunc(listAPICall, url.Values{}),
	}

	executeCmd.Flags().SortFlags = false
	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	generalFlagSet.SortFlags = false
	fileFlags.AttachFlags(generalFlagSet)
	executeCmd.Flags().AddFlagSet(generalFlagSet)

	objectSpecificFlagSet := pflag.NewFlagSet("object", pflag.ExitOnError)
	objectSpecificFlagSet.SortFlags = false
	objectFlags.AttachFlags(objectSpecificFlagSet)
	executeCmd.Flags().AddFlagSet(objectSpecificFlagSet)

	return &noOutputExecuteCommand[I, L]{
		fileFlags:   fileFlags,
		objectFlags: objectFlags,
		Command:     executeCmd,
	}
}

type noIDNoInputExecuteCommand[L any] struct {
	*cobra.Command
}

func (e *noIDNoInputExecuteCommand[L]) GetCommand() *cobra.Command {
	return e.Command
}

func NewNoIDNoInputExecuteCommand[O, L any](
	service, component, action string,
	getExecutorCall func() api.NoInputExecutor[O],
	listAPICall func() api.Lister[L],
) Command {

	var outputFlags = &flags.OutputFormat{}

	var executeCmd = &cobra.Command{
		Use:   action,
		Short: fmt.Sprintf(descriptionShort, action, service, component),
		Long:  fmt.Sprintf(descriptionLong, action, service, component),
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return outputFlags.MarkRequiredFlags(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {

			result, execErr := getExecutorCall().Execute(cmd.Context(), nil)
			if execErr != nil {
				return execErr
			}

			output, template := outputFlags.GetValues()
			return format.DisplayObject(cmd.OutOrStdout(), format.FormatterType(output), template, result)
		},
		ValidArgsFunction: BuildObjectIDCompletionFunc(listAPICall, url.Values{}),
	}

	executeCmd.Flags().SortFlags = false
	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	outputFlags.AttachFlags(generalFlagSet)
	executeCmd.Flags().AddFlagSet(generalFlagSet)

	return &noIDNoInputExecuteCommand[L]{
		Command: executeCmd,
	}
}
