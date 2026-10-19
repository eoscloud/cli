// Package paths resolves eosctl's on-disk locations from the XDG base
// directories and migrates them from the layout used before XDG conformance.
package paths

import (
	"os"
	"path/filepath"

	"go.eoscloud.io/cli/internal/xdg"
)

const (
	// ConfigName and ConfigType are the viper config name and extension, so
	// the resolved file is <dir>/config.yaml.
	ConfigName = "config"
	ConfigType = "yaml"

	// appDirName is fixed rather than derived from the binary name: eosctl and
	// eosctl-dev have always shared one configuration, and this matches
	// go-eoscloud's own defaultConfigDirName.
	appDirName = "eosctl"

	// tokenStoreDirName is the directory below the config directory holding
	// per-service token files.
	tokenStoreDirName = "tokens"

	// legacyAppDirName is the dot-directory used before XDG conformance.
	legacyAppDirName = ".eosctl"
)

// ConfigDir returns the directory holding the user's writable configuration.
func ConfigDir() (string, error) {
	home, err := xdg.ConfigHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, appDirName), nil
}

// ConfigFile returns the path of the user's writable configuration file. This
// is the only file eosctl writes configuration to.
func ConfigFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ConfigName+"."+ConfigType), nil
}

// SearchDirs returns the configuration directories in precedence order: the
// user's writable directory first, then the read-only system directories from
// $XDG_CONFIG_DIRS.
func SearchDirs() ([]string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return nil, err
	}

	dirs := []string{dir}
	for _, systemDir := range xdg.ConfigDirs() {
		dirs = append(dirs, filepath.Join(systemDir, appDirName))
	}
	return dirs, nil
}

// TokenStoreDir returns the directory used for file-based token storage when
// the OS keyring is unavailable.
//
// This intentionally overrides auth.DefaultTokenStoreDir, which resolves via
// os.UserConfigDir and would place tokens under ~/Library/Application Support
// on darwin while the configuration lives in ~/.config. Keeping both under the
// same directory means one documented location per platform.
func TokenStoreDir() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, tokenStoreDirName), nil
}

// legacyConfigFile returns the pre-XDG configuration path, ~/.eosctl/config.yaml.
func legacyConfigFile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, legacyAppDirName, ConfigName+"."+ConfigType), nil
}

// legacyTokenStoreDirs returns the token directories used by earlier releases,
// newest first.
//
// go-eoscloud has moved this default once already: it was
// <UserConfigDir>/.eosctl/tokens before v0.0.0-20260827082908-cc09b3663eca and
// <UserConfigDir>/eosctl/tokens after. Both are candidates, because a build
// carrying that bump but not XDG conformance writes to the latter. On linux
// without XDG_CONFIG_HOME the latter is also the current target, so callers
// must skip candidates equal to it.
func legacyTokenStoreDirs() []string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil
	}

	return []string{
		filepath.Join(dir, appDirName, tokenStoreDirName),
		filepath.Join(dir, legacyAppDirName, tokenStoreDirName),
	}
}
