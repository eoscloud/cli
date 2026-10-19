package user

import (
	"net/url"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/object_storage/completion"
	"go.eoscloud.io/cli/internal/adapter"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/object_storage/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service    = "object-storage"
	component  = "user"
	keyGroupID = "user"
)

var CmdUser = &cobra.Command{
	Use:   "user",
	Short: "Manage object storage user resources",
	Long:  `Manage eos cloud object storage user resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getKeyCrudAPICall() api.CRUDClient[
	model.User,
	model.UserRequest,
	model.PatchedUserRequest,
	model.PatchedUserRequest,
	model.User,
] {
	return client.Instance.ObjectStorage.User
}

func getUserResetAPICall() api.NoInputExecutor[model.User] {
	return adapter.NewNoInputAdapter[model.User](client.Instance.ObjectStorage.User.Reset)
}

func getUserListAPICall() api.Lister[model.User] {
	return client.Instance.ObjectStorage.User
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildObjectStorageFlagCompletions(flagFilters)

	crud := command.NewCRUDCommand[
		model.User,
		model.UserRequest,
		model.PatchedUserRequest,
		model.PatchedUserRequest,
		model.User,
	](
		service,
		component,
		getKeyCrudAPICall,
		flagCompletions,
	)

	reset := command.NewNoInputExecuteCommand[model.User](
		service,
		component,
		"reset",
		getUserResetAPICall,
		getUserListAPICall,
	)

	compositeCommand := make([]*cobra.Command, 0)
	compositeCommand = append(compositeCommand, crud.GetCommands()...)
	compositeCommand = append(compositeCommand, reset.GetCommand())

	CmdUser.AddGroup(&cobra.Group{
		ID:    keyGroupID,
		Title: "Object storage user commands",
	})
	for _, c := range compositeCommand {
		c.GroupID = keyGroupID
		CmdUser.AddCommand(c)
	}
}
