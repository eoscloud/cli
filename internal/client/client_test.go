package client

import (
	"context"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func initWith(t *testing.T, baseDomain, authBaseURL string) error {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
	viper.Set(ViperKeyBaseDomain, baseDomain)
	viper.Set(ViperKeyAuthBaseURL, authBaseURL)
	viper.Set(ViperKeyClientID, DefaultClientID)
	viper.Set(ViperKeyTokenStoreDir, t.TempDir())

	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	return InitializeEosClient(cmd, "test")
}

func TestInitializeEosClient_BaseDomain(t *testing.T) {
	for _, bad := range []string{"", "localhost", "evil.com/path", "a.io:8080", "evil.com#", "a b.io"} {
		if err := initWith(t, bad, ""); err == nil {
			t.Errorf("base domain %q: expected error", bad)
		}
	}
	if err := initWith(t, "example.com", ""); err != nil {
		t.Errorf("valid base domain: unexpected error %v", err)
	}
}

func TestInitializeEosClient_AuthBaseURL(t *testing.T) {
	for _, bad := range []string{"http://auth.example.com", "auth.example.com", "https://", "ftp://x.example.com", "https://%zz"} {
		if err := initWith(t, "example.com", bad); err == nil {
			t.Errorf("auth base URL %q: expected error", bad)
		}
	}
	for _, good := range []string{"", "https://auth.example.com", "https://auth.example.com:8443/x"} {
		if err := initWith(t, "example.com", good); err != nil {
			t.Errorf("auth base URL %q: unexpected error %v", good, err)
		}
	}
}
