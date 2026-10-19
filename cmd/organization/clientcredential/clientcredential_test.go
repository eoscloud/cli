package clientcredential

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

func withFakeInstance(t *testing.T, claims *auth.TokenClaims, handler http.HandlerFunc) {
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	orig := client.Instance
	t.Cleanup(func() { client.Instance = orig })

	client.Instance = eoscloud.NewClient(
		api.WithBaseURL(srv.URL),
		api.WithTokenSource(&fakeTokenSource{claims: claims}),
	)
}

func TestListAPICall_DefaultsAssignmentIDFromScope(t *testing.T) {
	var gotQuery string
	withFakeInstance(t, &auth.TokenClaims{RealmID: "realm-1"}, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"count":0,"results":[]}`))
	})

	_, err := listAPICall()().List(context.Background(), url.Values{})
	require.NoError(t, err)
	require.Contains(t, gotQuery, "assignment_id=realm-1")
	require.Contains(t, gotQuery, "assignment_type=realm")
}

func TestListAPICall_ExplicitAssignmentIDOverridesScope(t *testing.T) {
	var gotQuery string
	withFakeInstance(t, &auth.TokenClaims{RealmID: "realm-1"}, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"count":0,"results":[]}`))
	})

	_, err := listAPICall()().List(context.Background(), url.Values{
		"assignment_id":   []string{"org-999"},
		"assignment_type": []string{"organization"},
	})
	require.NoError(t, err)
	require.Contains(t, gotQuery, "assignment_id=org-999")
	require.Contains(t, gotQuery, "assignment_type=organization")
}
