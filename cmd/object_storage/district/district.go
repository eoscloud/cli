package district

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "object-storage"
	component = "district"
)

var CmdObjectStorageDistrict = &cobra.Command{
	Use:   "district",
	Short: "district",
	Long:  `eos cloud object storage district commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListObjectStorageDistrictsAPICall() func() api.Lister[model.District] {
	return func() api.Lister[model.District] {
		return client.Instance.ObjectStorage.District
	}
}

func init() {
	var objectStorageDistrictComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.District](
			service,
			component,
			getListObjectStorageDistrictsAPICall(),
		),
	)

	for _, c := range objectStorageDistrictComposite.GetCommands() {
		CmdObjectStorageDistrict.AddCommand(c)
	}
}
