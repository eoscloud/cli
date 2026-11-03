package main

import (
	"fmt"
	"os"
	"strings"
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

	// Error reporting only in builds that carry a DSN (release builds), and
	// never when the user opted out.
	if SentryDSN != "" && !telemetryDisabled(os.Getenv) {
		if err := sentry.Init(
			sentry.ClientOptions{
				Dsn: SentryDSN,
				DataCollection: &sentry.DataCollection{
					UserInfo: sentry.Set(false),
				},
				EnableTracing:    true,
				TracesSampleRate: 0.1,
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

// telemetryDisabled reports whether the user opted out of error reporting via
// EOS_NO_TELEMETRY (any non-empty value except "0" or "false") or DO_NOT_TRACK=1.
func telemetryDisabled(getenv func(string) string) bool {
	switch strings.ToLower(getenv("EOS_NO_TELEMETRY")) {
	case "", "0", "false":
	default:
		return true
	}
	return getenv("DO_NOT_TRACK") == "1"
}
