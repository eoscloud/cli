package entry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/go-eoscloud/eoscloud"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
	"golang.org/x/oauth2"
)

type fakeTokenSource struct {
	claims *auth.TokenClaims
}

func (f *fakeTokenSource) Token() (*oauth2.Token, error) {
	return &oauth2.Token{AccessToken: "fake", Expiry: time.Now().Add(time.Hour)}, nil
}

func (f *fakeTokenSource) TokenClaims() (*auth.TokenClaims, error) {
	return f.claims, nil
}

func (f *fakeTokenSource) ClearTokenStore() error {
	return nil
}

func withFakeInstance(t *testing.T, handler http.HandlerFunc) {
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	orig := client.Instance
	t.Cleanup(func() { client.Instance = orig })

	client.Instance = eoscloud.NewClient(
		api.WithBaseURL(srv.URL),
		api.WithTokenSource(&fakeTokenSource{claims: &auth.TokenClaims{RealmID: "realm-1"}}),
	)
}

func TestListAPICall(t *testing.T) {
	var gotQuery string
	withFakeInstance(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"count":0,"results":[]}`))
	})

	_, err := listAPICall()().List(context.Background(), url.Values{"service": []string{"compute"}})
	require.NoError(t, err)
	require.Contains(t, gotQuery, "service=compute")
}

func TestGetAPICall(t *testing.T) {
	var gotPath string
	withFakeInstance(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"entry-1","service":"compute"}`))
	})

	result, err := getAPICall()().Get(context.Background(), "entry-1", url.Values{})
	require.NoError(t, err)
	require.Contains(t, gotPath, "entry-1")
	require.Equal(t, "entry-1", result.ID)
}
