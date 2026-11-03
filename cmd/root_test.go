package cmd

import (
	"os"
	"runtime"
	"testing"

	"github.com/spf13/viper"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/paths"
)

func TestWriteConfigWithoutDefaults_FileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	viper.Reset()
	t.Cleanup(viper.Reset)
	viper.Set(client.ViperKeyClientSecret, "s3cret")

	target, err := paths.ConfigFile()
	if err != nil {
		t.Fatal(err)
	}

	check := func(label string) {
		t.Helper()
		if err := writeConfigWithoutDefaults(); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		fi, err := os.Stat(target)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if fi.Mode().Perm() != paths.FileMode {
			t.Errorf("%s: mode %v, want %v", label, fi.Mode().Perm(), paths.FileMode)
		}
	}
	check("new file")

	if err := os.Chmod(target, 0o644); err != nil {
		t.Fatal(err)
	}
	check("existing wide file")
}
