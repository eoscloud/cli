package flags

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testStruct struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	DiskSize    int      `json:"disk_size"`
	Enabled     bool     `json:"enabled,omitempty"`
	Count       uint     `json:"count,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

type testStructWithShortFlags struct {
	Name string `json:"name" shortflag:"n"`
	Size int    `json:"size" shortflag:"s"`
}

func TestToStructFields(t *testing.T) {
	t.Run("required and optional fields", func(t *testing.T) {
		s := testStruct{}
		required, optional, err := toStructFields(s)
		require.NoError(t, err)

		assert.Len(t, required, 2) // name, disk_size (no omitempty)
		assert.Len(t, optional, 4) // description, enabled, count, tags

		assert.Equal(t, "name", required[0].Name)
		assert.Equal(t, "name", required[0].FlagName)

		assert.Equal(t, "disk_size", required[1].Name)
		assert.Equal(t, "disk-size", required[1].FlagName) // underscore to hyphen
	})

	t.Run("pointer to struct", func(t *testing.T) {
		s := &testStruct{}
		required, optional, err := toStructFields(s)
		require.NoError(t, err)
		assert.Len(t, required, 2)
		assert.Len(t, optional, 4)
	})

	t.Run("non-struct returns error", func(t *testing.T) {
		_, _, err := toStructFields("not a struct")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "topMap only accepts struct")
	})

	t.Run("short completion tag", func(t *testing.T) {
		s := testStructWithShortFlags{}
		required, _, err := toStructFields(s)
		require.NoError(t, err)
		assert.Equal(t, "n", required[0].FlagShortName)
		assert.Equal(t, "s", required[1].FlagShortName)
	})
}

func TestStructFlags_AttachFlags(t *testing.T) {
	t.Run("creates correct completion types", func(t *testing.T) {
		sf := NewStructFlags[testStruct]()
		fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
		sf.AttachFlags(fs)

		f := fs.Lookup("name")
		require.NotNil(t, f)
		assert.Equal(t, "string", f.Value.Type())

		f = fs.Lookup("disk-size")
		require.NotNil(t, f)
		assert.Equal(t, "int", f.Value.Type())

		f = fs.Lookup("enabled")
		require.NotNil(t, f)
		assert.Equal(t, "bool", f.Value.Type())

		f = fs.Lookup("count")
		require.NotNil(t, f)
		assert.Equal(t, "uint", f.Value.Type())

		f = fs.Lookup("tags")
		require.NotNil(t, f)
		assert.Equal(t, "stringSlice", f.Value.Type())
	})

	t.Run("short flags are attached", func(t *testing.T) {
		sf := NewStructFlags[testStructWithShortFlags]()
		fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
		sf.AttachFlags(fs)

		f := fs.ShorthandLookup("n")
		require.NotNil(t, f)
		assert.Equal(t, "name", f.Name)

		f = fs.ShorthandLookup("s")
		require.NotNil(t, f)
		assert.Equal(t, "size", f.Name)
	})
}

func TestStructFlags_GetFlagNames(t *testing.T) {
	sf := NewStructFlags[testStruct]()
	required, optional := sf.GetFlagNames()

	assert.Equal(t, []string{"name", "disk-size"}, required)
	assert.Equal(t, []string{"description", "enabled", "count", "tags"}, optional)
}

func TestStructFlags_FlagValuesToObject(t *testing.T) {
	t.Run("converts changed flags to object", func(t *testing.T) {
		sf := NewStructFlags[testStruct]()
		cmd := &cobra.Command{}
		sf.AttachFlags(cmd.Flags())

		require.NoError(t, cmd.Flags().Set("name", "test-vm"))
		require.NoError(t, cmd.Flags().Set("disk-size", "50"))

		obj, err := sf.FlagValuesToObject(cmd)
		require.NoError(t, err)
		assert.Equal(t, "test-vm", obj.Name)
		assert.Equal(t, 50, obj.DiskSize)
		assert.Empty(t, obj.Description) // not set
	})

	t.Run("only includes changed flags", func(t *testing.T) {
		sf := NewStructFlags[testStruct]()
		cmd := &cobra.Command{}
		sf.AttachFlags(cmd.Flags())

		require.NoError(t, cmd.Flags().Set("name", "test"))

		obj, err := sf.FlagValuesToObject(cmd)
		require.NoError(t, err)
		assert.Equal(t, "test", obj.Name)
		assert.Equal(t, 0, obj.DiskSize) // unchanged, zero value
	})
}

type testFileBackedStruct struct {
	Name          string `json:"name"`
	CloudInitData string `json:"cloud_init_data,omitempty"`
}

func TestResolveFileFields(t *testing.T) {
	t.Run("reads file contents into named field", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "cloud-init.yaml")
		contents := "#cloud-config\nruncmd:\n  - echo hello\n"
		require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))

		obj := &testFileBackedStruct{Name: "vm-1", CloudInitData: "@" + path}
		err := ResolveFileFields(obj, []string{"cloud_init_data"})
		require.NoError(t, err)

		assert.Equal(t, contents, obj.CloudInitData) // @path replaced by contents
		assert.Equal(t, "vm-1", obj.Name)            // other fields untouched
	})

	t.Run("value without @ prefix is used verbatim", func(t *testing.T) {
		obj := &testFileBackedStruct{Name: "vm-1", CloudInitData: "#cloud-config\n"}
		err := ResolveFileFields(obj, []string{"cloud_init_data"})
		require.NoError(t, err)

		assert.Equal(t, "#cloud-config\n", obj.CloudInitData) // literal value, not a path
	})

	t.Run("empty field is left untouched", func(t *testing.T) {
		obj := &testFileBackedStruct{Name: "vm-1"}
		err := ResolveFileFields(obj, []string{"cloud_init_data"})
		require.NoError(t, err)
		assert.Empty(t, obj.CloudInitData)
	})

	t.Run("no field names is a no-op", func(t *testing.T) {
		obj := &testFileBackedStruct{CloudInitData: "/does/not/exist"}
		err := ResolveFileFields(obj, nil)
		require.NoError(t, err)
		assert.Equal(t, "/does/not/exist", obj.CloudInitData)
	})

	t.Run("missing file returns an error", func(t *testing.T) {
		obj := &testFileBackedStruct{CloudInitData: "@" + filepath.Join(t.TempDir(), "missing.yaml")}
		err := ResolveFileFields(obj, []string{"cloud_init_data"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "cloud_init_data")
	})
}
