package object

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testObject struct {
	Name     string `json:"name" yaml:"name"`
	DiskSize int    `json:"disk_size" yaml:"disk_size"`
	Enabled  bool   `json:"enabled,omitempty" yaml:"enabled,omitempty"`
}

func TestBuildObject_FromJSONFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"name":"vm1","disk_size":50}`), 0644))

	obj, err := BuildObject[testObject](path, nil)
	require.NoError(t, err)
	assert.Equal(t, "vm1", obj.Name)
	assert.Equal(t, 50, obj.DiskSize)
}

func TestBuildObject_FromYAMLFile(t *testing.T) {
	dir := t.TempDir()

	yamlContent := "name: vm2\ndisk_size: 100\n"

	for _, ext := range []string{".yaml", ".yml"} {
		t.Run("extension"+ext, func(t *testing.T) {
			path := filepath.Join(dir, "test"+ext)
			require.NoError(t, os.WriteFile(path, []byte(yamlContent), 0644))

			obj, err := BuildObject[testObject](path, nil)
			require.NoError(t, err)
			assert.Equal(t, "vm2", obj.Name)
			assert.Equal(t, 100, obj.DiskSize)
		})
	}
}

func TestBuildObject_UnsupportedExtension(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	require.NoError(t, os.WriteFile(path, []byte("name: vm"), 0644))

	_, err := BuildObject[testObject](path, nil)
	assert.EqualError(t, err, "unsupported file format")
}

func TestBuildObject_FileNotFound(t *testing.T) {
	_, err := BuildObject[testObject]("/nonexistent/file.json", nil)
	assert.Error(t, err)
}

func TestBuildObject_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	require.NoError(t, os.WriteFile(path, []byte(`{invalid`), 0644))

	_, err := BuildObject[testObject](path, nil)
	assert.Error(t, err)
}

func TestBuildObject_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	require.NoError(t, os.WriteFile(path, []byte(":\n  :\n    - ]["), 0644))

	_, err := BuildObject[testObject](path, nil)
	assert.Error(t, err)
}

func TestBuildObject_FromPropertyObject(t *testing.T) {
	prop := &testObject{Name: "vm3", DiskSize: 200, Enabled: true}

	obj, err := BuildObject[testObject]("", prop)
	require.NoError(t, err)
	assert.Equal(t, "vm3", obj.Name)
	assert.Equal(t, 200, obj.DiskSize)
	assert.True(t, obj.Enabled)
}

func TestBuildObject_NilPropertyAndNoFile(t *testing.T) {
	_, err := BuildObject[testObject]("", nil)
	assert.EqualError(t, err, "invalid property object")
}

func TestBuildObject_FilePathTakesPrecedence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"name":"from-file","disk_size":10}`), 0644))

	prop := &testObject{Name: "from-prop", DiskSize: 999}

	obj, err := BuildObject[testObject](path, prop)
	require.NoError(t, err)
	assert.Equal(t, "from-file", obj.Name)
	assert.Equal(t, 10, obj.DiskSize)
}
