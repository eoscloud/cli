package command

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/cli/internal/format"
	"go.eoscloud.io/cli/internal/page"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

type listCommand[_, O any] struct {
	listOutputFlags *flags.OutputFormat
	listFilterFlags *flags.Filter
	listPageFlags   *flags.Page
	*cobra.Command
}

func (c *listCommand[_, O]) GetCommand() *cobra.Command {
	return c.Command
}

func NewListCommand[_, O any](
	service, component string,
	listAPICall func() api.Lister[O],
) Command {

	var listFilterFlags = &flags.Filter{}
	var listOutputFlags = &flags.OutputFormat{}
	var listPageFlags = &flags.Page{}

	var listCmd = &cobra.Command{
		Use:   "list",
		Short: fmt.Sprintf("List %s %s resources", service, component),
		Long:  fmt.Sprintf("Listing EOS cloud %s %s resources.", service, component),
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return listOutputFlags.MarkRequiredFlags(cmd)
		},
		RunE: func(cmd *cobra.Command, args []string) error {

			filterValues := listFilterFlags.GetValues()
			startPage, followPages := listPageFlags.GetValues()
			filterValues[flags.PageFlagName] = []string{fmt.Sprintf("%d", startPage)}
			f, t := listOutputFlags.GetValues()

			objects, err := page.RetrievePagedResults(
				cmd.Context(),
				listAPICall(),
				filterValues,
				startPage,
				followPages,
			)
			if err != nil {
				return err
			}

			result := make([]any, len(objects))
			for i, o := range objects {
				result[i] = o
			}
			return format.DisplayObjects(cmd.OutOrStdout(), format.FormatterType(f), t, result)
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
	}

	listCmd.Flags().SortFlags = false

	generalFlagSet := pflag.NewFlagSet("general", pflag.ExitOnError)
	generalFlagSet.SortFlags = false
	listPageFlags.AttachFlags(generalFlagSet)
	listFilterFlags.AttachFlags(generalFlagSet)
	listOutputFlags.AttachFlags(generalFlagSet)
	listCmd.Flags().AddFlagSet(generalFlagSet)

	return &listCommand[any, O]{
		listOutputFlags: listOutputFlags,
		listFilterFlags: listFilterFlags,
		listPageFlags:   listPageFlags,
		Command:         listCmd,
	}
}
