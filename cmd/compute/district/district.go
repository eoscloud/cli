package district

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service         = "compute"
	component       = "district"
	districtGroupID = "district"
)

var CmdDistrict = &cobra.Command{
	Use:   "district",
	Short: "Manage district resources",
	Long:  `Manage eos cloud district resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListAPICall() func() api.Lister[model.District] {
	return func() api.Lister[model.District] {
		return client.Instance.Compute.District
	}
}

func init() {
	var azCompositeCommand = command.NewCompositeCommand(
		// Block commands
		command.NewListCommand[any, model.District](
			service,
			component,
			getListAPICall(),
		),
	)

	CmdDistrict.AddGroup(&cobra.Group{
		ID:    districtGroupID,
		Title: "District object commands",
	})
	for _, c := range azCompositeCommand.GetCommands() {
		c.GroupID = districtGroupID
		CmdDistrict.AddCommand(c)
	}
}
