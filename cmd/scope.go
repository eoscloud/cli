package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
)

var scopeCmd = &cobra.Command{
	Use:   "scope",
	Short: "Show or switch the token scope",
	Long:  `Show or switch the realm/organization scope of the current login.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var scopeShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show the current token scope",
	Long:  `Shows whether the current token is realm-scoped or organization-scoped.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		scope, id := client.CurrentScope()
		switch scope {
		case client.ScopeRealm:
			cmd.Printf("Realm-scoped: %s\n", id)
		case client.ScopeOrganization:
			cmd.Printf("Organization-scoped: %s\n", id)
			cmd.Println("Note: compute and object-storage commands are unavailable in this scope. Run 'eosctl scope switch' to switch to a realm.")
		default:
			cmd.Println("Scope could not be determined. Try 'eosctl login' first.")
		}
		return nil
	},
	ValidArgsFunction: cobra.NoFileCompletions,
}

var scopeSwitchCmd = &cobra.Command{
	Use:   "switch",
	Short: "Switch the token scope",
	Long:  `Switches the realm/organization scope of the current login by re-authenticating.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		clientID := viper.GetString(client.ViperKeyClientID)
		clientSecret := viper.GetString(client.ViperKeyClientSecret)
		if clientSecret != "" && clientID != client.DefaultClientID {
			return fmt.Errorf(
				"scope is fixed by the client credential in use and cannot be switched; " +
					"configure a different realm- or organization-scoped client id/secret instead",
			)
		}

		tokenStoreDir := viper.GetString(client.ViperKeyTokenStoreDir)
		store := auth.NewTokenStore(client.KeyRingServiceNameDeviceFlow, tokenStoreDir)
		if err := store.DeleteAll(); err != nil {
			return fmt.Errorf("clearing cached token: %w", err)
		}

		if err := client.InitializeEosClient(cmd, Version); err != nil {
			return err
		}

		scope, id := client.CurrentScope()
		switch scope {
		case client.ScopeRealm:
			cmd.Printf("Switched. Realm-scoped: %s\n", id)
		case client.ScopeOrganization:
			cmd.Printf("Switched. Organization-scoped: %s\n", id)
			cmd.Println("Note: compute and object-storage commands are unavailable in this scope.")
		default:
			cmd.Println("Switched, but the new scope could not be determined.")
		}
		return nil
	},
	ValidArgsFunction: cobra.NoFileCompletions,
}

func init() {
	scopeCmd.AddCommand(scopeShowCmd)
	scopeCmd.AddCommand(scopeSwitchCmd)
	RootCmd.AddCommand(scopeCmd)
}
