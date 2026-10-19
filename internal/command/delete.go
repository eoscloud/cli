package command

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

type deleteCommand[_, _, L any] struct {
	*cobra.Command
}

func (c *deleteCommand[_, _, L]) GetCommand() *cobra.Command {
	return c.Command
}

func NewDeleteCommand[_, _, L any](
	service, component string,
	deleteAPICall func() api.Deleter,
	listAPICall func() api.Lister[L],
) Command {

	var outputFlags = &flags.OutputFormat{}

	var deleteCmd = &cobra.Command{
		Use:   "delete",
		Short: fmt.Sprintf("Delete an existing %s %s resource", service, component),
		Long:  fmt.Sprintf("Deletes an EOS cloud %s %s resource.", service, component),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			objectID := args[0]

			deleteErr := deleteAPICall().Delete(cmd.Context(), objectID)
			if err := handleAPIError(deleteErr); err != nil {
				return err
			}
			cmd.Printf("Object '%s' deleted\n", objectID)
			return nil
		},
		ValidArgsFunction: BuildObjectIDCompletionFunc(listAPICall, url.Values{}),
	}

	outputFlagSet := pflag.NewFlagSet("output", pflag.ExitOnError)
	outputFlagSet.SortFlags = false
	outputFlags.AttachFlags(outputFlagSet)
	deleteCmd.Flags().AddFlagSet(outputFlagSet)

	return &deleteCommand[any, any, L]{
		deleteCmd,
	}
}
