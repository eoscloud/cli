package cmd

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"

	"github.com/getsentry/sentry-go"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.eoscloud.io/cli/cmd/auditlog"
	"go.eoscloud.io/cli/cmd/billing"
	"go.eoscloud.io/cli/cmd/compute"
	objectstorage "go.eoscloud.io/cli/cmd/object_storage"
	"go.eoscloud.io/cli/cmd/organization"
	"go.eoscloud.io/cli/internal/client"
	eosflags "go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/cli/internal/of"
	"go.eoscloud.io/cli/internal/paths"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
)

var Transaction *sentry.Span

// RootCmd represents the base command when called without any subcommands
var RootCmd = &cobra.Command{
	// Use os.Args[0] so that shell completions generated via "completion <shell>"
	// register for the actual binary name (e.g. eosctl-dev when invoked as eosctl-dev).
	Use:   path.Base(os.Args[0]),
	Short: "eos cloud CLI",
	Long: `eosctl is a command line tool for eos cloud.
It allows you to manage your eos cloud resources.
Use "eosctl help [command]" for more information about a command.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	// PersistentPreRunE, not PersistentPreRun: cobra only runs the closest
	// PersistentPreRun(E) hook in the ancestor chain (unless
	// EnableTraverseRunHooks is set, which we don't do), so this hook must stay
	// on RootCmd and must not be shadowed by a hook on any subcommand - it is
	// what initializes client.Instance for every command.
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		options := []sentry.SpanOption{
			sentry.WithTransactionSource(sentry.SourceURL),
			sentry.WithOpName("CLI"),
		}
		Transaction = sentry.StartTransaction(
			cmd.Context(),
			cmd.CommandPath(),
			options...,
		)

		cmd.SetContext(Transaction.Context())
		if err := client.InitializeEosClient(cmd, Version); err != nil {
			return err
		}

		for p := cmd; p != nil; p = p.Parent() {
			switch p {
			case compute.Compute:
				return client.RequireRealmScope("compute")
			case objectstorage.ObjectStorage:
				return client.RequireRealmScope("object-storage")
			}
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	cobra.EnableCommandSorting = false
	RootCmd.SetOut(os.Stdout)
	setupConfigPath()

	if err := openfeature.SetProviderAndWait(of.NewViperFeatureProvider(viper.GetViper())); err != nil {
		panic(err)
	}
	flags := openfeature.NewClient("eosctl")

	compute.Register(RootCmd, flags)
	objectstorage.Register(RootCmd)
	organization.Register(RootCmd)
	billing.Register(RootCmd)
	auditlog.Register(RootCmd)

	eosflags.RegisterOutputCompletions(RootCmd)
}

func setupConfigPath() {
	viper.SetDefault(client.ViperKeyClientID, client.DefaultClientID)
	viper.SetDefault(client.ViperKeyBaseDomain, client.DefaultBaseDomain)
	viper.SetDefault(client.ViperKeyTokenStoreDir, defaultTokenStoreDir())

	bindEnvAndFlags()
	bindFeatureFlagsToEnv()

	paths.MigrateLegacyPaths(os.Stderr)

	resolveConfigFile()
	readConfigIfExists()
}

// defaultTokenStoreDir resolves the file-based token store location, deferring
// to the library default only when the XDG base directories are unavailable —
// $HOME unset, as in some containers and CI runners — where
// auth.DefaultTokenStoreDir falls back to a temporary directory.
func defaultTokenStoreDir() string {
	dir, err := paths.TokenStoreDir()
	if err != nil {
		return auth.DefaultTokenStoreDir()
	}
	return dir
}

func bindEnvAndFlags() {
	client.MigrateDeprecatedEnv()
	mustBindEnv(client.ViperKeyBaseDomain, client.EnvNameBaseDomain)
	mustBindEnv(client.ViperKeyTokenStoreDir, client.EnvNameTokenStoreDir)

	mustBindEnv(client.ViperKeyClientID, client.EnvNameClientID)
	mustBindEnv(client.ViperKeyClientSecret, client.EnvNameClientSecret)
}

func bindFeatureFlagsToEnv() {
	// network load balancer feature
	mustBindEnv("features.compute.network.load_balancer", "EOSCTL_FEATURES_COMPUTE_NETWORK_LOAD_BALANCERS")
	// network peering feature
	mustBindEnv("features.compute.network.peering", "EOSCTL_FEATURES_COMPUTE_NETWORK_PEERINGS")
}

func mustBindEnv(key, envVar string) {
	if err := viper.BindEnv(key, envVar); err != nil {
		log.Fatal(err)
	}
}

func resolveConfigFile() {
	viper.SetConfigName(paths.ConfigName)
	viper.SetConfigType(paths.ConfigType)

	searchDirs, err := paths.SearchDirs()
	if err != nil {
		log.Fatal(err)
	}

	// Preference order: the user's writable directory, then the read-only
	// system directories. viper returns the first match. Nothing is created
	// here — the directory is only made when there is something to write.
	for _, dir := range searchDirs {
		viper.AddConfigPath(dir)
	}
}

func readConfigIfExists() {
	err := viper.ReadInConfig()
	if err == nil {
		return
	}

	// Having no config file at all is the normal first-run case. Which error
	// reports it depends on whether the search directories exist, so both are
	// tolerated.
	if _, ok := errors.AsType[viper.ConfigFileNotFoundError](err); ok {
		return
	}
	if errors.Is(err, fs.ErrNotExist) {
		return
	}

	panic(err)
}

func writeConfigWithoutDefaults() error {
	defaults := map[string]any{
		client.ViperKeyClientID:      client.DefaultClientID,
		client.ViperKeyBaseDomain:    client.DefaultBaseDomain,
		client.ViperKeyTokenStoreDir: defaultTokenStoreDir(),
	}

	// Deliberately not viper.ConfigFileUsed(): that is empty when no file was
	// found, and may point into a read-only $XDG_CONFIG_DIRS entry, which must
	// never be written to.
	target, err := paths.ConfigFile()
	if err != nil {
		return err
	}

	cfg := viper.New()
	for k, v := range viper.AllSettings() {
		if v == nil || v == "" || defaults[k] == v {
			continue
		}
		cfg.Set(k, v)
	}
	cfg.SetConfigFile(target)

	if len(cfg.AllKeys()) == 0 {
		// Nothing worth persisting. The file may never have existed, since it
		// is only created on demand.
		if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(target), paths.DirMode); err != nil {
		return err
	}
	if err := cfg.WriteConfig(); err != nil {
		return err
	}

	// viper writes 0644; the file can hold an OAuth2 client secret.
	return os.Chmod(target, paths.FileMode)
}
