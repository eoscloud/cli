package image

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service      = "compute"
	component    = "image"
	imageGroupID = "image"
)

var CmdVMImage = &cobra.Command{
	Use:   "image",
	Short: "VM image",
	Long:  `eos cloud virtual machine image commands.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListVMImagesAPICall() func() api.Lister[model.VMImage] {
	return func() api.Lister[model.VMImage] {
		return client.Instance.Compute.VMImage
	}
}

func init() {
	var vmProductComposite = command.NewCompositeCommand(
		command.NewListCommand[any, model.VMImage](
			service,
			component,
			getListVMImagesAPICall(),
		),
	)

	CmdVMImage.AddGroup(&cobra.Group{
		ID:    imageGroupID,
		Title: "VM image commands",
	})
	for _, c := range vmProductComposite.GetCommands() {
		c.GroupID = imageGroupID
		CmdVMImage.AddCommand(c)
	}
}
