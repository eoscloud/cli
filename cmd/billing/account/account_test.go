package account

import (
	"bytes"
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
	withFakeInstanceClaims(t, &auth.TokenClaims{RealmID: "realm-1"}, handler)
}

func withFakeInstanceClaims(t *testing.T, claims *auth.TokenClaims, handler http.HandlerFunc) {
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	orig := client.Instance
	t.Cleanup(func() { client.Instance = orig })

	client.Instance = eoscloud.NewClient(
		api.WithBaseURL(srv.URL),
		api.WithTokenSource(&fakeTokenSource{claims: claims}),
	)
}

func TestGetAPICall(t *testing.T) {
	var gotPath string
	withFakeInstance(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"ba-1"}`))
	})

	result, err := getAPICall()().Get(context.Background(), "ba-1", url.Values{})
	require.NoError(t, err)
	require.Contains(t, gotPath, "ba-1")
	require.Equal(t, "ba-1", result.ID)
}

func TestGetCmd_DefaultsIDFromOrganizationScope(t *testing.T) {
	var gotPath string
	withFakeInstanceClaims(t, &auth.TokenClaims{OrganizationID: "org-123"}, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"org-123"}`))
	})

	CmdAccount.SetArgs([]string{"get", "-o", "json"})
	buf := new(bytes.Buffer)
	CmdAccount.SetOut(buf)
	CmdAccount.SetErr(buf)
	err := CmdAccount.Execute()
	require.NoError(t, err)
	require.Contains(t, gotPath, "org-123")
}

func TestGetCmd_ExplicitIDOverridesScope(t *testing.T) {
	var gotPath string
	withFakeInstanceClaims(t, &auth.TokenClaims{OrganizationID: "org-123"}, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"ba-999"}`))
	})

	CmdAccount.SetArgs([]string{"get", "ba-999", "-o", "json"})
	buf := new(bytes.Buffer)
	CmdAccount.SetOut(buf)
	CmdAccount.SetErr(buf)
	err := CmdAccount.Execute()
	require.NoError(t, err)
	require.Contains(t, gotPath, "ba-999")
}

func TestGetCmd_NoIDAndNotOrganizationScoped(t *testing.T) {
	withFakeInstanceClaims(t, &auth.TokenClaims{RealmID: "realm-1"}, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("no request should be made when the id cannot be resolved")
	})

	CmdAccount.SetArgs([]string{"get"})
	buf := new(bytes.Buffer)
	CmdAccount.SetOut(buf)
	CmdAccount.SetErr(buf)
	err := CmdAccount.Execute()
	require.Error(t, err)
}

func TestCreditInfoCmd_SendsOptions(t *testing.T) {
	var gotQuery string
	withFakeInstance(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"net":1,"gross":1.19,"vat_rate":19,"vat":0.19,"currency":"EUR"}`))
	})

	CmdAccount.SetArgs([]string{"credit-info", "ba-1", "--product-id", "prod-1", "--micro-credits", "1000", "-o", "json"})
	buf := new(bytes.Buffer)
	CmdAccount.SetOut(buf)
	CmdAccount.SetErr(buf)
	err := CmdAccount.Execute()
	require.NoError(t, err)
	require.Contains(t, gotQuery, "product_id=prod-1")
	require.Contains(t, gotQuery, "micro_credits=1000")
	require.Contains(t, buf.String(), "EUR")
}
