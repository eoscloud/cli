package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Logout from eos cloud",
	Long:  `Logout from eos cloud environment and cleanup.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {

		clientID := viper.GetString(client.ViperKeyClientID)
		clientSecret := viper.GetString(client.ViperKeyClientSecret)
		tokenStoreDir := viper.GetString(client.ViperKeyTokenStoreDir)

		if clientSecret != "" && clientID != client.DefaultClientID {
			// Logout with client credentials flow
			store := auth.NewTokenStore(client.KeyRingServiceNameClientCredentialsFlow, tokenStoreDir)
			_ = store.DeleteAll()
			viper.Set(client.ViperKeyClientID, "")
			viper.Set(client.ViperKeyClientSecret, "")
		} else {
			// Logout with device flow
			store := auth.NewTokenStore(client.KeyRingServiceNameDeviceFlow, tokenStoreDir)
			_ = store.DeleteAll()
		}

		viper.Set(client.ViperKeyBaseDomain, "")

		cmd.Println("Logout successful.")
		return writeConfigWithoutDefaults()
	},
	ValidArgsFunction: cobra.NoFileCompletions,
}

func init() {
	RootCmd.AddCommand(logoutCmd)
}
