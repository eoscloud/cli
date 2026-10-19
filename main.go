package main

import (
	"fmt"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
	"go.eoscloud.io/cli/cmd"
)

// Set at build time with -ldflags -X (see .goreleaser.yaml). Without a DSN,
// for example in your own build, nothing is reported.
var (
	Environment = "local"
	SentryDSN   = ""
)

func main() {

	// Error reporting only in builds that carry a DSN (release builds).
	if SentryDSN != "" {
		if err := sentry.Init(
			sentry.ClientOptions{
				Dsn: SentryDSN,
				DataCollection: &sentry.DataCollection{
					UserInfo: sentry.Set(true),
				},
				EnableTracing:    true,
				TracesSampleRate: 1.0,
				Release:          cmd.Version,
				Environment:      Environment,
			}); err != nil {
			fmt.Println(fmt.Errorf("sentry.Init: %s", err))
			os.Exit(1)
		}
		defer sentry.Flush(2 * time.Second)
	}

	// sentry panic handler
	defer func() {
		err := recover()
		if err != nil {
			sentry.CurrentHub().Recover(err)
			sentry.Flush(time.Second * 5)
		}
	}()

	defer func() {
		if cmd.Transaction != nil {
			cmd.Transaction.Finish()
		}
	}()

	// Execute root command
	if err := cmd.RootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

}
