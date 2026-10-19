package client

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// unsetForTest unsets an env var for the duration of the test, restoring the
// previous value on cleanup. t.Setenv only handles setting, not unsetting.
func unsetForTest(t *testing.T, name string) {
	t.Helper()
	prev, had := os.LookupEnv(name)
	if err := os.Unsetenv(name); err != nil {
		t.Fatalf("os.Unsetenv(%s): %v", name, err)
	}
	t.Cleanup(func() {
		if had {
			_ = os.Setenv(name, prev)
		} else {
			_ = os.Unsetenv(name)
		}
	})
}

func TestMigrateDeprecatedEnv_OldSetNewUnset(t *testing.T) {
	t.Setenv("EOSCTL_CLIENT_ID", "legacy-id")
	unsetForTest(t, "EOS_CLIENT_ID")

	var buf bytes.Buffer
	migrateDeprecatedEnv(&buf)

	if got := os.Getenv("EOS_CLIENT_ID"); got != "legacy-id" {
		t.Fatalf("EOS_CLIENT_ID = %q, want %q", got, "legacy-id")
	}
	if !strings.Contains(buf.String(), "EOSCTL_CLIENT_ID is deprecated; use EOS_CLIENT_ID instead") {
		t.Fatalf("expected deprecation warning, got: %s", buf.String())
	}
}

func TestMigrateDeprecatedEnv_BothSet(t *testing.T) {
	t.Setenv("EOSCTL_CLIENT_ID", "legacy-id")
	t.Setenv("EOS_CLIENT_ID", "current-id")

	var buf bytes.Buffer
	migrateDeprecatedEnv(&buf)

	if got := os.Getenv("EOS_CLIENT_ID"); got != "current-id" {
		t.Fatalf("EOS_CLIENT_ID = %q, want %q (new value must win)", got, "current-id")
	}
	if !strings.Contains(buf.String(), "EOS_CLIENT_ID is also set and takes precedence") {
		t.Fatalf("expected 'takes precedence' warning, got: %s", buf.String())
	}
}

func TestMigrateDeprecatedEnv_NeitherSet(t *testing.T) {
	unsetForTest(t, "EOSCTL_CLIENT_ID")
	unsetForTest(t, "EOS_CLIENT_ID")

	var buf bytes.Buffer
	migrateDeprecatedEnv(&buf)

	if strings.Contains(buf.String(), "EOSCTL_CLIENT_ID") {
		t.Fatalf("expected no warning when nothing is set, got: %s", buf.String())
	}
}

func TestMigrateDeprecatedEnv_ServiceBaseURLPattern(t *testing.T) {
	t.Setenv("EOSCTL_SERVICE_BASE_URL", "https://{service}.example.com")
	unsetForTest(t, "EOS_BASE_DOMAIN")

	var buf bytes.Buffer
	migrateDeprecatedEnv(&buf)

	if got := os.Getenv("EOS_BASE_DOMAIN"); got != "example.com" {
		t.Fatalf("EOS_BASE_DOMAIN = %q, want %q", got, "example.com")
	}
	if !strings.Contains(buf.String(), "EOSCTL_SERVICE_BASE_URL is deprecated") {
		t.Fatalf("expected deprecation warning, got: %s", buf.String())
	}
}

func TestMigrateDeprecatedEnv_ServiceBaseURLUnparseable(t *testing.T) {
	t.Setenv("EOSCTL_SERVICE_BASE_URL", "not-a-url")
	unsetForTest(t, "EOS_BASE_DOMAIN")

	var buf bytes.Buffer
	migrateDeprecatedEnv(&buf)

	if _, set := os.LookupEnv("EOS_BASE_DOMAIN"); set {
		t.Fatalf("EOS_BASE_DOMAIN should remain unset on unparseable input")
	}
	if !strings.Contains(buf.String(), "could not be migrated") {
		t.Fatalf("expected 'could not be migrated' warning, got: %s", buf.String())
	}
}

func TestWarnRemovedEnv_Set(t *testing.T) {
	t.Setenv("EOS_CONFIG", "/somewhere/config.yaml")
	unsetForTest(t, "EOSCTL_CONFIG")

	var buf bytes.Buffer
	warnRemovedEnv(&buf)

	if !strings.Contains(buf.String(), "EOS_CONFIG is no longer supported") {
		t.Fatalf("expected a removal warning, got: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "XDG_CONFIG_HOME") {
		t.Fatalf("expected the warning to name the replacement, got: %s", buf.String())
	}
}

func TestWarnRemovedEnv_LegacyNameAlsoReported(t *testing.T) {
	unsetForTest(t, "EOS_CONFIG")
	t.Setenv("EOSCTL_CONFIG", "/somewhere/config.yaml")

	var buf bytes.Buffer
	warnRemovedEnv(&buf)

	if !strings.Contains(buf.String(), "EOSCTL_CONFIG is no longer supported") {
		t.Fatalf("expected a removal warning, got: %s", buf.String())
	}
}

func TestWarnRemovedEnv_Unset(t *testing.T) {
	unsetForTest(t, "EOS_CONFIG")
	unsetForTest(t, "EOSCTL_CONFIG")

	var buf bytes.Buffer
	warnRemovedEnv(&buf)

	if buf.Len() != 0 {
		t.Fatalf("expected no output, got: %s", buf.String())
	}
}

// The removed names must not be resurrected by the EOSCTL_* -> EOS_* shim.
func TestMigrateDeprecatedEnv_DoesNotPromoteRemovedConfig(t *testing.T) {
	t.Setenv("EOSCTL_CONFIG", "/somewhere/config.yaml")
	unsetForTest(t, "EOS_CONFIG")

	var buf bytes.Buffer
	migrateDeprecatedEnv(&buf)

	if _, ok := os.LookupEnv("EOS_CONFIG"); ok {
		t.Fatal("EOSCTL_CONFIG was promoted to EOS_CONFIG, but both are removed")
	}
}
