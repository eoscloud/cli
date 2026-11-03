package format

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sampleObject struct {
	Name     string `json:"name"`
	DiskSize int    `json:"disk_size"`
}

type sampleAddress struct {
	Street *string `json:"street,omitempty"`
	City   *string `json:"city,omitempty"`
}

type sampleItemWithEmbeddedPointer struct {
	ID string `json:"id"`
	*sampleAddress
}

type sampleItemWithEmbeddedValue struct {
	ID string `json:"id"`
	sampleAddress
}

func TestTopMap(t *testing.T) {
	t.Run("extracts json-tagged fields", func(t *testing.T) {
		obj := sampleObject{Name: "vm1", DiskSize: 50}
		m, err := topMap(obj, "json")
		require.NoError(t, err)
		assert.Equal(t, "vm1", m["name"])
		assert.Equal(t, 50, m["disk_size"])
	})

	t.Run("works with pointer", func(t *testing.T) {
		obj := &sampleObject{Name: "vm2", DiskSize: 100}
		m, err := topMap(obj, "json")
		require.NoError(t, err)
		assert.Equal(t, "vm2", m["name"])
	})

	t.Run("non-struct returns error", func(t *testing.T) {
		_, err := topMap("not a struct", "json")
		assert.Error(t, err)
	})

	t.Run("works with map", func(t *testing.T) {
		obj := map[string]interface{}{"vms_total_count": 3}
		m, err := topMap(obj, "json")
		require.NoError(t, err)
		assert.Equal(t, 3, m["vms_total_count"])
	})

	t.Run("works with map pointer", func(t *testing.T) {
		obj := &map[string]interface{}{"vms_total_count": 5}
		m, err := topMap(obj, "json")
		require.NoError(t, err)
		assert.Equal(t, 5, m["vms_total_count"])
	})

	t.Run("promotes fields of a non-nil embedded pointer struct", func(t *testing.T) {
		street := "Main St"
		obj := &sampleItemWithEmbeddedPointer{ID: "item-1", sampleAddress: &sampleAddress{Street: &street}}
		m, err := topMap(obj, "json")
		require.NoError(t, err)
		assert.Equal(t, "item-1", m["id"])
		if assert.Contains(t, m, "street") {
			assert.Equal(t, &street, m["street"])
		}
	})

	t.Run("drops fields of a nil embedded pointer struct", func(t *testing.T) {
		obj := &sampleItemWithEmbeddedPointer{ID: "item-1"}
		m, err := topMap(obj, "json")
		require.NoError(t, err)
		assert.Equal(t, "item-1", m["id"])
		assert.NotContains(t, m, "street")
	})

	t.Run("promotes fields of an embedded struct value", func(t *testing.T) {
		city := "Vienna"
		obj := &sampleItemWithEmbeddedValue{ID: "item-1", sampleAddress: sampleAddress{City: &city}}
		m, err := topMap(obj, "json")
		require.NoError(t, err)
		assert.Equal(t, "item-1", m["id"])
		if assert.Contains(t, m, "city") {
			assert.Equal(t, &city, m["city"])
		}
	})

	t.Run("works with named map type", func(t *testing.T) {
		type Statistics map[string]interface{}
		obj := &Statistics{"buckets_total_count": 7}
		m, err := topMap(obj, "json")
		require.NoError(t, err)
		assert.Equal(t, 7, m["buckets_total_count"])
	})
}

func TestPrettyFormatJSON(t *testing.T) {
	buf := &bytes.Buffer{}
	data := map[string]any{"name": "vm1", "size": 10}
	err := PrettyFormatJSON(buf, data)
	require.NoError(t, err)

	var result map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &result))
	assert.Equal(t, "vm1", result["name"])
	assert.Contains(t, buf.String(), "\n") // indented
}

func TestPrettyFormatYAML(t *testing.T) {
	buf := &bytes.Buffer{}
	data := map[string]any{"name": "vm1", "count": 5}
	err := PrettyFormatYAML(buf, data)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "name: vm1")
	assert.Contains(t, output, "count: 5")
}

func TestPrettyFormatTemplate(t *testing.T) {
	t.Run("renders template with data", func(t *testing.T) {
		buf := &bytes.Buffer{}
		data := map[string]any{"name": "vm1", "size": 50}
		err := PrettyFormatTemplate(buf, "Name: {{.name}}, Size: {{.size}}", data)
		require.NoError(t, err)
		assert.Equal(t, "Name: vm1, Size: 50\n", buf.String())
	})

	t.Run("large integers print as plain digits", func(t *testing.T) {
		buf := &bytes.Buffer{}
		data := map[string]any{"disk_size": 1000000, "ratio": 1.5}
		err := PrettyFormatTemplate(buf, "{{.disk_size}} {{.ratio}}", data)
		require.NoError(t, err)
		assert.Equal(t, "1000000 1.5\n", buf.String())
	})

	t.Run("invalid template returns error", func(t *testing.T) {
		buf := &bytes.Buffer{}
		data := map[string]any{"name": "vm1"}
		assert.Error(t, PrettyFormatTemplate(buf, "{{.invalid", data))
	})
}

func TestPrettyFormatListTemplate(t *testing.T) {
	t.Run("large integers print as plain digits", func(t *testing.T) {
		buf := &bytes.Buffer{}
		data := []sampleObject{{Name: "vm1", DiskSize: 1000000}}
		err := PrettyFormatListTemplate(buf, "{{range .}}{{.name}}={{.disk_size}}{{end}}", data)
		require.NoError(t, err)
		assert.Equal(t, "vm1=1000000\n", buf.String())
	})
}

func TestPrettyFormatTableObject(t *testing.T) {
	buf := &bytes.Buffer{}
	data := map[string]any{"name": "vm1", "disk_size": 50}
	err := PrettyFormatTableObject(buf, data)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "property")
	assert.Contains(t, output, "value")
	assert.Contains(t, output, "name")
	assert.Contains(t, output, "vm1")
}

func TestDisplayObject(t *testing.T) {
	obj := sampleObject{Name: "test", DiskSize: 25}

	t.Run("json format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObject(buf, JSON, "", obj)
		require.NoError(t, err)

		var result map[string]any
		require.NoError(t, json.Unmarshal(buf.Bytes(), &result))
		assert.Equal(t, "test", result["name"])
	})

	t.Run("yaml format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObject(buf, YAML, "", obj)
		require.NoError(t, err)
		assert.Contains(t, buf.String(), "name: test")
	})

	t.Run("template format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObject(buf, TEMPLATE, "{{.name}}", obj)
		require.NoError(t, err)
		assert.Equal(t, "test\n", buf.String())
	})

	t.Run("table format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObject(buf, TABLE, "", obj)
		require.NoError(t, err)
		assert.Contains(t, buf.String(), "name")
	})

	t.Run("unknown format returns error", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObject(buf, "xml", "", obj)
		assert.EqualError(t, err, "unknown formatter")
	})

	t.Run("non-struct returns error", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObject(buf, JSON, "", "not a struct")
		assert.Error(t, err)
	})
}

func TestDisplayObjects(t *testing.T) {
	objs := []any{
		sampleObject{Name: "vm1", DiskSize: 10},
		sampleObject{Name: "vm2", DiskSize: 20},
	}

	t.Run("json format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObjects(buf, JSON, "", objs)
		require.NoError(t, err)
		assert.Contains(t, buf.String(), "vm1")
		assert.Contains(t, buf.String(), "vm2")
	})

	t.Run("yaml format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObjects(buf, YAML, "", objs)
		require.NoError(t, err)
		assert.Contains(t, buf.String(), "vm1")
		assert.Contains(t, buf.String(), "vm2")
	})

	t.Run("table format empty list", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObjects(buf, TABLE, "", []any{})
		require.NoError(t, err)
		assert.Equal(t, "no objects found\n", buf.String())
	})

	t.Run("template format empty list", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObjects(buf, TEMPLATE, "{{.name}}", []any{})
		require.NoError(t, err)
		assert.Equal(t, "no objects found\n", buf.String())
	})

	t.Run("unknown format returns error", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := DisplayObjects(buf, "xml", "", objs)
		assert.EqualError(t, err, "unknown formatter")
	})
}

func TestGetValueString(t *testing.T) {
	assert.Equal(t, "hello", getValueString("hello"))
	assert.Equal(t, "42", getValueString(42))
	assert.True(t, strings.Contains(getValueString(true), "true"))

	t.Run("integral floats print as plain digits", func(t *testing.T) {
		assert.Equal(t, "1000000", getValueString(float64(1000000)))
		assert.Equal(t, "-1000000", getValueString(float64(-1000000)))
		assert.Equal(t, "0", getValueString(float64(0)))
		assert.Equal(t, "1099511627776", getValueString(float64(1<<40)))
	})

	t.Run("fractional floats keep their value", func(t *testing.T) {
		assert.Equal(t, "1.5", getValueString(1.5))
		assert.Equal(t, "1e-06", getValueString(0.000001))
	})

	t.Run("nested numbers are rewritten too", func(t *testing.T) {
		value := map[string]any{"disk_size": float64(1000000)}
		assert.Equal(t, "disk_size: 1000000", getValueString(value))
		assert.Equal(t, "- 1000000", getValueString([]any{float64(1000000)}))
	})

	// Wrapping is left to the table renderer; the encoder must not fold long
	// strings at its own line width.
	t.Run("long strings are not folded", func(t *testing.T) {
		long := strings.TrimSpace(strings.Repeat("word ", 30))
		assert.Equal(t, long, getValueString(long))
		assert.Equal(t, "description: "+long, getValueString(map[string]any{"description": long}))
		assert.Equal(t, "- "+long, getValueString([]any{long}))
	})
}

func TestTemplateNoHTMLEscaping(t *testing.T) {
	data := map[string]any{"name": `a&b "q" <x>`}
	buf := new(bytes.Buffer)
	require.NoError(t, PrettyFormatTemplate(buf, "{{.name}}", data))
	assert.Equal(t, "a&b \"q\" <x>\n", buf.String())

	buf.Reset()
	require.NoError(t, PrettyFormatListTemplate(buf, "{{range .}}{{.name}}{{end}}", []any{data}))
	assert.Equal(t, "a&b \"q\" <x>\n", buf.String())
}

func TestTemplateParseErrorReturned(t *testing.T) {
	err := PrettyFormatTemplate(new(bytes.Buffer), "{{.bad", map[string]any{})
	require.ErrorContains(t, err, "parse template")
	err = PrettyFormatListTemplate(new(bytes.Buffer), "{{.bad", []any{map[string]any{}})
	require.ErrorContains(t, err, "parse template")
}
