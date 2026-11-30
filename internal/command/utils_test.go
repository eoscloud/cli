package command

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.eoscloud.io/cli/internal/flags"
	cmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

func TestGetMapField(t *testing.T) {
	t.Run("extracts existing field", func(t *testing.T) {
		obj := struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}{ID: "abc-123", Name: "test"}

		val, ok := getMapField(obj, "id")
		assert.True(t, ok)
		assert.Equal(t, "abc-123", val)
	})

	t.Run("missing field returns false", func(t *testing.T) {
		obj := struct {
			Name string `json:"name"`
		}{Name: "test"}

		_, ok := getMapField(obj, "nonexistent")
		assert.False(t, ok)
	})

	t.Run("works with map input", func(t *testing.T) {
		obj := map[string]any{"id": "xyz", "count": 5}

		val, ok := getMapField(obj, "id")
		assert.True(t, ok)
		assert.Equal(t, "xyz", val)
	})

	t.Run("non-serializable returns false", func(t *testing.T) {
		_, ok := getMapField(make(chan int), "id")
		assert.False(t, ok)
	})
}

// mockLister implements api.Lister[T] for testing.
type mockLister[T any] struct {
	results []T
	err     error
}

func (m *mockLister[T]) List(_ context.Context, _ url.Values) (*api.Page[T], error) {
	if m.err != nil {
		return nil, m.err
	}
	return &api.Page[T]{Results: m.results}, nil
}

type idObject struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestBuildObjectIDCompletionFunc(t *testing.T) {
	t.Run("returns IDs from lister", func(t *testing.T) {
		mock := &mockLister[idObject]{
			results: []idObject{
				{ID: "id-1", Name: "a"},
				{ID: "id-2", Name: "b"},
			},
		}
		listFunc := func() api.Lister[idObject] { return mock }

		completionFunc := BuildObjectIDCompletionFunc(listFunc, url.Values{})
		cmd := &cobra.Command{}
		cmd.SetContext(context.Background())

		suggestions, directive := completionFunc(cmd, []string{}, "")
		assert.Equal(t, []string{"id-1\ta", "id-2\tb"}, suggestions)
		assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	})

	t.Run("falls back to description, slug and bare ID", func(t *testing.T) {
		type obj struct {
			ID          string  `json:"id"`
			Name        string  `json:"name,omitempty"`
			Description *string `json:"description,omitempty"`
			Slug        string  `json:"slug,omitempty"`
		}
		desc := "multi\nline  desc"
		mock := &mockLister[obj]{results: []obj{
			{ID: "1", Description: &desc},
			{ID: "2", Slug: "s"},
			{ID: "3"},
		}}
		completionFunc := BuildObjectIDCompletionFunc(func() api.Lister[obj] { return mock }, url.Values{})
		cmd := &cobra.Command{}
		cmd.SetContext(context.Background())

		suggestions, _ := completionFunc(cmd, []string{}, "")
		assert.Equal(t, []string{"1\tmulti line desc", "2\ts", "3\t"}, suggestions)
	})

	t.Run("returns ID fallback on error", func(t *testing.T) {
		mock := &mockLister[idObject]{err: errors.New("api error")}
		listFunc := func() api.Lister[idObject] { return mock }

		completionFunc := BuildObjectIDCompletionFunc(listFunc, url.Values{})
		cmd := &cobra.Command{}
		cmd.SetContext(context.Background())

		suggestions, directive := completionFunc(cmd, []string{}, "")
		assert.Equal(t, []string{"ID"}, suggestions)
		assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	})

	t.Run("returns nil when args already provided", func(t *testing.T) {
		mock := &mockLister[idObject]{}
		listFunc := func() api.Lister[idObject] { return mock }

		completionFunc := BuildObjectIDCompletionFunc(listFunc, url.Values{})
		cmd := &cobra.Command{}
		cmd.SetContext(context.Background())

		suggestions, directive := completionFunc(cmd, []string{"existing-arg"}, "")
		assert.Nil(t, suggestions)
		assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	})

	t.Run("returns nil when no results", func(t *testing.T) {
		mock := &mockLister[idObject]{results: []idObject{}}
		listFunc := func() api.Lister[idObject] { return mock }

		completionFunc := BuildObjectIDCompletionFunc(listFunc, url.Values{})
		cmd := &cobra.Command{}
		cmd.SetContext(context.Background())

		suggestions, directive := completionFunc(cmd, []string{}, "")
		assert.Nil(t, suggestions)
		assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	})

	t.Run("sets filter for partial completion", func(t *testing.T) {
		mock := &mockLister[idObject]{
			results: []idObject{{ID: "id-abc", Name: "x"}},
		}
		listFunc := func() api.Lister[idObject] { return mock }
		filter := url.Values{}

		completionFunc := BuildObjectIDCompletionFunc(listFunc, filter)
		cmd := &cobra.Command{}
		cmd.SetContext(context.Background())

		suggestions, _ := completionFunc(cmd, []string{}, "id-a")
		assert.Equal(t, []string{"id-abc\tx"}, suggestions)
		assert.Equal(t, "id-a", filter.Get("id__startswith"))
	})
}

func TestDisplayResult(t *testing.T) {
	type testObj struct {
		Name string `json:"name"`
	}

	t.Run("displays result on success", func(t *testing.T) {
		stdout := &safeBuffer{}
		obj := testObj{Name: "test"}

		err := displayResult(stdout, obj, nil, "json", "")
		require.NoError(t, err)
		assert.Contains(t, stdout.String(), "test")
	})

	t.Run("returns error on API failure", func(t *testing.T) {
		stdout := &safeBuffer{}

		err := displayResult(stdout, nil, errors.New("connection refused"), "json", "")
		assert.EqualError(t, err, "connection refused")
	})
}

// safeBuffer is a simple bytes.Buffer wrapper that implements io.Writer.
type safeBuffer struct {
	data []byte
}

func (b *safeBuffer) Write(p []byte) (n int, err error) {
	b.data = append(b.data, p...)
	return len(p), nil
}

func (b *safeBuffer) String() string {
	return string(b.data)
}

func TestBuildObjectFileBackedField(t *testing.T) {
	contents := "#cloud-config\nruncmd:\n  - echo hello\n"

	newCmd := func(t *testing.T) (*cobra.Command, *flags.File, *flags.StructFlags[model.VMRequest]) {
		t.Helper()
		fileFlags := &flags.File{}
		objectFlags := flags.NewStructFlags[model.VMRequest]()

		cmd := &cobra.Command{Use: "create"}
		fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
		fileFlags.AttachFlags(fs)
		objectFlags.AttachFlags(fs)
		cmd.Flags().AddFlagSet(fs)
		return cmd, fileFlags, objectFlags
	}

	t.Run("flag value is a path; model holds raw contents encoded once on the wire", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "cloudinit.yaml")
		require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))

		cmd, fileFlags, objectFlags := newCmd(t)
		require.NoError(t, cmd.Flags().Set("name", "vm-1"))
		require.NoError(t, cmd.Flags().Set("user-data", "@"+path))

		m, err := buildObject[model.VMRequest](cmd, fileFlags, objectFlags, "user_data")
		require.NoError(t, err)

		// In-memory model carries the verbatim file contents (not the path, not base64).
		assert.Equal(t, contents, m.UserData)
		assert.Equal(t, "vm-1", m.Name)

		// The wire encoder base64-encodes exactly once.
		wire, err := json.Marshal(m)
		require.NoError(t, err)
		assert.Contains(t, string(wire), base64.StdEncoding.EncodeToString([]byte(contents)))
	})

	t.Run("flag value without @ prefix is used verbatim", func(t *testing.T) {
		cmd, fileFlags, objectFlags := newCmd(t)
		require.NoError(t, cmd.Flags().Set("name", "vm-1"))
		require.NoError(t, cmd.Flags().Set("user-data", contents))

		m, err := buildObject[model.VMRequest](cmd, fileFlags, objectFlags, "user_data")
		require.NoError(t, err)

		// Literal value is carried as-is (not treated as a file path).
		assert.Equal(t, contents, m.UserData)

		// The wire encoder still base64-encodes exactly once.
		wire, err := json.Marshal(m)
		require.NoError(t, err)
		assert.Contains(t, string(wire), base64.StdEncoding.EncodeToString([]byte(contents)))
	})

	t.Run("missing file surfaces an error", func(t *testing.T) {
		cmd, fileFlags, objectFlags := newCmd(t)
		require.NoError(t, cmd.Flags().Set("name", "vm-1"))
		require.NoError(t, cmd.Flags().Set("user-data", "@"+filepath.Join(t.TempDir(), "nope.yaml")))

		_, err := buildObject[model.VMRequest](cmd, fileFlags, objectFlags, "user_data")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "user_data")
	})
}

func TestHandleAPIErrorTable(t *testing.T) {
	apiErr := &cmodel.APIError{
		Type:       "validation_error",
		RequestID:  "req-1",
		StatusCode: 422,
		Errors:     []cmodel.APIErrorMessage{{Path: "id", Kind: "invalid", Message: "invalid UUID length: 5"}},
	}
	unexpected := &api.UnexpectedHttpStatusError{StatusCode: 502, URL: "https://example.invalid", Body: "bad gateway"}

	for name, in := range map[string]error{"APIError": apiErr, "UnexpectedHttpStatusError": unexpected} {
		t.Run(name+" renders without mangled escapes", func(t *testing.T) {
			err := handleAPIError(in)
			require.Error(t, err)
			assert.NotContains(t, err.Error(), "�")
			assert.NotRegexp(t, `(^|[^\x1b])\[\d+(;\d+)*m`, err.Error())
			assert.Contains(t, err.Error(), "\x1b[")
		})
	}

	t.Run("UnexpectedHttpStatusError shows its details", func(t *testing.T) {
		err := handleAPIError(unexpected)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "bad gateway")
		assert.Contains(t, err.Error(), "502")
	})

	t.Run("control characters in server fields are neutralized", func(t *testing.T) {
		evil := &cmodel.APIError{
			Type:      "x\x1b[31mred",
			RequestID: "id\x07",
			Errors:    []cmodel.APIErrorMessage{{Message: "m\x1b]0;title\x07", Context: map[string]string{"k\x1b": "v\x9b"}}},
		}
		err := handleAPIError(evil)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "\x1b[31m")
		assert.NotContains(t, err.Error(), "\x07")
		assert.NotContains(t, err.Error(), "\x9b")

		err = handleAPIError(&api.UnexpectedHttpStatusError{StatusCode: 500, Body: "b\x1b[2Jody"})
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "\x1b[2J")
	})
}
