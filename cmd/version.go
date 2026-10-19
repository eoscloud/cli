package cmd

import (
	"github.com/spf13/cobra"
)

var Version = "dev"
var Revision = "none"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Prints the version of the CLI",
	Long:  `Prints the version of the CLI to stdout.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Printf("Version: %s\n", Version)
		cmd.Printf("Revision: %s\n", Revision)
	},
}

func init() {
	RootCmd.AddCommand(versionCmd)
}
