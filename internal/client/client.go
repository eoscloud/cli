package client

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.eoscloud.io/go-eoscloud/eoscloud"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
	"golang.org/x/oauth2"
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
	serviceBaseURL := ServiceBaseURL()
	authBaseURL := viper.GetString(ViperKeyAuthBaseURL)
	clientID := viper.GetString(ViperKeyClientID)
	clientSecret := viper.GetString(ViperKeyClientSecret)
	tokenStoreDir := viper.GetString(ViperKeyTokenStoreDir)

	var options []api.Option
	if serviceBaseURL != "" {
		options = append(options, api.WithBaseURL(serviceBaseURL))
	}

	httpClient := NewSentryHTTPClient(nil)
	ctx := context.WithValue(cmd.Context(), oauth2.HTTPClient, httpClient)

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
