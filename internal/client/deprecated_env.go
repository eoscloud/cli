package client

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

// deprecatedEnvPair maps a deprecated EOSCTL_* environment variable to its
// current EOS_* counterpart. A non-nil transform allows the value to be
// rewritten before being applied (used for EOSCTL_SERVICE_BASE_URL, whose
// format changed from a URL pattern to a bare domain).
type deprecatedEnvPair struct {
	old       string
	current   string
	transform func(string) (string, error)
}

var serviceBaseURLPattern = regexp.MustCompile(`^https://\{service\}\.(.+?)/?$`)

// transformServiceBaseURL extracts the domain portion of the legacy
// EOSCTL_SERVICE_BASE_URL pattern (https://{service}.<domain>) so it can be
// applied to EOS_BASE_DOMAIN.
func transformServiceBaseURL(value string) (string, error) {
	m := serviceBaseURLPattern.FindStringSubmatch(value)
	if m == nil {
		return "", fmt.Errorf("expected pattern https://{service}.<domain>, got %q", value)
	}
	return m[1], nil
}

var deprecatedEnvPairs = []deprecatedEnvPair{
	{old: "EOSCTL_TOKEN_STORE_DIR", current: EnvNameTokenStoreDir},
	{old: "EOSCTL_CLIENT_ID", current: EnvNameClientID},
	{old: "EOSCTL_CLIENT_SECRET", current: EnvNameClientSecret},
	{old: "EOSCTL_SERVICE_BASE_URL", current: EnvNameBaseDomain, transform: transformServiceBaseURL},
}

// migrateDeprecatedEnv consumes deprecated EOSCTL_* environment variables and,
// where the corresponding EOS_* variable is unset, promotes the deprecated
// value (optionally transformed) to its current name. A deprecation warning is
// written to warn for every deprecated variable encountered.
func migrateDeprecatedEnv(warn io.Writer) {
	for _, p := range deprecatedEnvPairs {
		oldValue, ok := os.LookupEnv(p.old)
		if !ok {
			continue
		}
		if _, currentSet := os.LookupEnv(p.current); currentSet {
			_, _ = fmt.Fprintf(warn, "warning: %s is deprecated; %s is also set and takes precedence — unset %s to silence this warning\n", p.old, p.current, p.old)
			continue
		}
		newValue := oldValue
		if p.transform != nil {
			transformed, err := p.transform(oldValue)
			if err != nil {
				_, _ = fmt.Fprintf(warn, "warning: %s is deprecated and could not be migrated to %s (%v); ignoring\n", p.old, p.current, err)
				continue
			}
			newValue = transformed
		}
		if err := os.Setenv(p.current, newValue); err != nil {
			_, _ = fmt.Fprintf(warn, "warning: failed to migrate %s to %s: %v\n", p.old, p.current, err)
			continue
		}
		_, _ = fmt.Fprintf(warn, "warning: %s is deprecated; use %s instead\n", p.old, p.current)
	}
}

// removedEnvVars are variables that are no longer honored at all. They are
// reported rather than silently ignored: a user who still sets one would
// otherwise see eosctl quietly read a different configuration file than the
// one they asked for.
var removedEnvVars = []string{"EOS_CONFIG", "EOSCTL_CONFIG"}

// warnRemovedEnv reports any removed variable that is still set.
func warnRemovedEnv(warn io.Writer) {
	for _, name := range removedEnvVars {
		if _, ok := os.LookupEnv(name); !ok {
			continue
		}
		_, _ = fmt.Fprintf(warn,
			"warning: %s is no longer supported and is ignored; set XDG_CONFIG_HOME to choose the configuration directory\n",
			name,
		)
	}
}

// MigrateDeprecatedEnv is the public entry point used by cmd/root.go to apply
// the EOSCTL_* → EOS_* shim and report removed variables, before environment
// bindings are evaluated.
func MigrateDeprecatedEnv() {
	migrateDeprecatedEnv(os.Stderr)
	warnRemovedEnv(os.Stderr)
}
