package cmd

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login to eos cloud",
	Long:  `Login to eos cloud and save baseURL in configuration.`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {

		baseDomain := viper.GetString(client.ViperKeyBaseDomain)
		if len(args) == 1 {
			if !client.IsValidDomain(args[0]) {
				_, _ = fmt.Fprintf(
					cmd.ErrOrStderr(),
					"Invalid domain: '%s'",
					args[0],
				)
				return nil
			}
			baseDomain = args[0]
		}
		viper.Set(client.ViperKeyBaseDomain, baseDomain)

		clientID := viper.GetString(client.ViperKeyClientID)
		clientSecret := viper.GetString(client.ViperKeyClientSecret)
		if clientSecret != "" && clientID != client.DefaultClientID {
			// Client credentials flow configured
			_, _ = fmt.Fprintln(
				cmd.ErrOrStderr(),
				"Client credentials flow is configured. To logout, run: 'eosctl logout'",
			)
			return nil
		}

		// Device flow configured
		tokenStoreDir := viper.GetString(client.ViperKeyTokenStoreDir)
		store := auth.NewTokenStore(client.KeyRingServiceNameDeviceFlow, tokenStoreDir)
		token, loadErr := store.Get(auth.DefaultClientCredentialsFlowTokenKey)
		if loadErr != nil && token != "" {
			_, _ = fmt.Fprintln(
				cmd.ErrOrStderr(),
				"Device flow configured and already logged in, run: 'eosctl logout'",
			)
			return nil
		}

		if err := client.InitializeEosClient(cmd, Version); err != nil {
			return err
		}

		// perform login - just call anything without a realm
		if _, err := client.Instance.Compute.VMProduct.List(cmd.Context(), url.Values{}); err != nil {
			_, _ = cmd.ErrOrStderr().Write([]byte("Login failed.\n"))
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(),
				"Login to '%s' failed with error: '%s'.\n",
				client.ServiceBaseURL(),
				err.Error(),
			)
			return nil
		}
		cmd.Println("Login successful.")
		if scope, id := client.CurrentScope(); scope == client.ScopeOrganization {
			cmd.Printf("Organization-scoped: %s\n", id)
			cmd.Println("Note: compute and object-storage commands are unavailable in this scope. Run 'eosctl scope switch' to switch to a realm.")
		}
		return writeConfigWithoutDefaults()
	},
	ValidArgsFunction: cobra.NoFileCompletions,
}

func init() {
	RootCmd.AddCommand(loginCmd)
}
