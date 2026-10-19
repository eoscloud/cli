package block

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service      = "compute"
	component    = "block"
	blockGroupID = "block"
)

var CmdBlock = &cobra.Command{
	Use:   "block",
	Short: "Manage block resources",
	Long:  `Manage eos cloud block resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListAPICall() func() api.Lister[model.Block] {
	return func() api.Lister[model.Block] {
		return client.Instance.Compute.Block
	}
}

func init() {
	var azCompositeCommand = command.NewCompositeCommand(
		// Block commands
		command.NewListCommand[any, model.Block](
			service,
			component,
			getListAPICall(),
		),
	)

	CmdBlock.AddGroup(&cobra.Group{
		ID:    blockGroupID,
		Title: "Block object commands",
	})
	for _, c := range azCompositeCommand.GetCommands() {
		c.GroupID = blockGroupID
		CmdBlock.AddCommand(c)
	}
}
