package client

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.eoscloud.io/go-eoscloud/eoscloud"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
)

const (
	DefaultClientID   = auth.DefaultClientID
	DefaultBaseDomain = "eoscloud.io"

	UserAgentName = "eosctl"

	KeyRingServiceNameClientCredentialsFlow = "eosctl-client-credentials-flow"
	KeyRingServiceNameDeviceFlow            = "eosctl-device-flow"
)

// Instance is the singleton EOS client initialised during PersistentPreRun.
var Instance *eoscloud.Client

// InitializeEosClient creates Instance; version is reported to the API in the User-Agent.
func InitializeEosClient(cmd *cobra.Command, version string) error {
	if baseDomain := viper.GetString(ViperKeyBaseDomain); !IsValidDomain(baseDomain) {
		return fmt.Errorf("invalid base domain %q", baseDomain)
	}
	authBaseURL := viper.GetString(ViperKeyAuthBaseURL)
	if err := validateAuthBaseURL(authBaseURL); err != nil {
		return err
	}
	serviceBaseURL := ServiceBaseURL()
	clientID := viper.GetString(ViperKeyClientID)
	clientSecret := viper.GetString(ViperKeyClientSecret)
	tokenStoreDir := viper.GetString(ViperKeyTokenStoreDir)

	var options []api.Option
	if serviceBaseURL != "" {
		options = append(options, api.WithBaseURL(serviceBaseURL))
	}

	httpClient := NewSentryHTTPClient(nil)
	httpClient.Timeout = 60 * time.Second
	options = append(options, api.WithHTTPClient(httpClient))
	ctx := cmd.Context()

	// if clientSecret is set and is not DefaultClientSecret, use ClientCredentials flow
	if clientSecret != "" && clientID != DefaultClientID {
		credentialFlowOptions := []auth.ClientCredentialsConfigOption{
			auth.WithClientCredentialsKeyringServiceName(KeyRingServiceNameClientCredentialsFlow),
			auth.WithClientCredentialsFallbackTokenStoreDir(tokenStoreDir),
			auth.WithAllowOrganizationScope(),
		}
		if authBaseURL != "" {
			credentialFlowOptions = append(credentialFlowOptions, auth.WithClientCredentialsAuthBaseURL(authBaseURL))
		} else {
			credentialFlowOptions = append(credentialFlowOptions, auth.WithClientCredentialsAuthBaseURL(
				strings.ReplaceAll(serviceBaseURL, "{service}", "auth"),
			))
		}
		options = append(options,
			api.WithClientCredentialsFlow(ctx, clientID, clientSecret, credentialFlowOptions...),
		)
	} else {
		deviceFlowOptions := []auth.DeviceFlowConfigOption{
			auth.WithDeviceFlowClientID(clientID),
			auth.WithDeviceFlowKeyringServiceName(KeyRingServiceNameDeviceFlow),
			auth.WithDeviceFlowFallbackTokenStoreDir(tokenStoreDir),
		}

		if authBaseURL != "" {
			deviceFlowOptions = append(deviceFlowOptions, auth.WithDeviceFlowAuthBaseURL(authBaseURL))
		} else {
			deviceFlowOptions = append(deviceFlowOptions,
				auth.WithDeviceFlowAuthBaseURL(
					strings.ReplaceAll(serviceBaseURL, "{service}", "auth"),
				),
			)
		}
		options = append(options,
			api.WithDeviceFlow(ctx, deviceFlowOptions...),
		)
	}

	userAgent, err := api.WithUserAgent(UserAgentName, version)
	if err != nil {
		return fmt.Errorf("creating EOS client: %w", err)
	}
	options = append(options, userAgent)

	Instance = eoscloud.NewClient(options...)
	return nil
}

// validateAuthBaseURL accepts an empty value (derived from the base domain)
// or an https URL with a host, so credentials never go to a plain-text or
// malformed endpoint.
func validateAuthBaseURL(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid auth base URL: %w", err)
	}
	if u.Scheme != "https" || u.Hostname() == "" {
		return errors.New("invalid auth base URL: must be an https URL with a host")
	}
	return nil
}
