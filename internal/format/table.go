package format

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"strings"

	"github.com/mattn/go-runewidth"
	"github.com/pterm/pterm"
	orderedmap "github.com/wk8/go-ordered-map/v2"
	"go.yaml.in/yaml/v3"
)

func toMap(data interface{}) (map[string]any, error) {
	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	enc.SetIndent("", "  ")

	if err := enc.Encode(data); err != nil {
		return nil, err
	}

	result := map[string]any{}
	dec := json.NewDecoder(bytes.NewReader(buf.Bytes()))
	if err := dec.Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func toList(data interface{}) ([]map[string]any, error) {
	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	enc.SetIndent("", "  ")

	if err := enc.Encode(data); err != nil {
		return nil, err
	}

	result := make([]map[string]any, 0)
	dec := json.NewDecoder(bytes.NewReader(buf.Bytes()))
	if err := dec.Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func toOrderedMap(data interface{}) (*orderedmap.OrderedMap[string, any], error) {
	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	enc.SetIndent("", "  ")

	if err := enc.Encode(data); err != nil {
		return nil, err
	}

	result := orderedmap.New[string, any]()
	dec := json.NewDecoder(bytes.NewReader(buf.Bytes()))
	if err := dec.Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

// Beyond 2^53 a float64 no longer represents every integer exactly, so values
// that large are left to the YAML encoder rather than printed as plain digits
// that would only look precise.
const maxExactFloatInt = 1 << 53

// plainIntegers replaces integral float64 values with int64 so the YAML encoder
// writes them as plain digits. The JSON round-trip in toMap/toList/toOrderedMap
// turns every number into a float64, and yaml encodes large ones in scientific
// notation (1000000 as "1e+06"). Nested maps and slices are rewritten too.
func plainIntegers(v any) any {
	switch value := v.(type) {
	case float64:
		if value == math.Trunc(value) && math.Abs(value) < maxExactFloatInt {
			return int64(value)
		}
	case map[string]any:
		for key, item := range value {
			value[key] = plainIntegers(item)
		}
	case []any:
		for i, item := range value {
			value[i] = plainIntegers(item)
		}
	case []map[string]any:
		for _, item := range value {
			plainIntegers(item)
		}
	}
	return v
}

func getValueString(v any) string {
	buf := new(bytes.Buffer)

	enc := yaml.NewEncoder(buf)
	defer func() {
		_ = enc.Close()
	}()

	if err := enc.Encode(plainIntegers(v)); err != nil {
		// should never happen
		panic(err)
	}
	return strings.ReplaceAll(strings.TrimSuffix(buf.String(), "\n"), "\"", "")
}

// Box borders and padding (1+1+1+1) plus the " | " column separator that
// pterm.DefaultTable puts between the property and the value column.
const tableChromeWidth = 4 + 3

// The property column may claim at most this share of the available width, so
// that one long key cannot squeeze the value column into a sliver.
const propertyWidthShare = 40

const minColumnWidth = 8

// columnWidths splits totalWidth between the property and the value column.
// Both are zero when totalWidth is zero, meaning "do not wrap".
func columnWidths(properties *orderedmap.OrderedMap[string, any], totalWidth int) (property, value int) {
	if totalWidth <= 0 {
		return 0, 0
	}

	available := max(totalWidth-tableChromeWidth, 2*minColumnWidth)

	widest := runewidth.StringWidth("property")
	for pair := properties.Oldest(); pair != nil; pair = pair.Next() {
		widest = max(widest, runewidth.StringWidth(pair.Key))
	}

	property = min(widest, max(available*propertyWidthShare/100, minColumnWidth))
	return property, available - property
}

func PrettyFormatTableObject[T any](writer io.Writer, data T) error {
	return prettyFormatTableObject(writer, data, pterm.GetTerminalWidth())
}

// prettyFormatTableObject renders the object table into at most totalWidth
// display columns, wrapping cells that do not fit. A totalWidth of zero or less
// disables wrapping.
func prettyFormatTableObject[T any](writer io.Writer, data T, totalWidth int) error {
	properties, mapErr := toOrderedMap(data)
	if mapErr != nil {
		return mapErr
	}

	propertyWidth, valueWidth := columnWidths(properties, totalWidth)

	tableData := pterm.TableData{}
	header := []string{"property", "value"}
	tableData = append(tableData, header)
	for pair := properties.Oldest(); pair != nil; pair = pair.Next() {
		row := []string{
			wrapCell(SanitizeTerminal(pair.Key), propertyWidth),
			wrapCell(SanitizeTerminalLines(getValueString(pair.Value)), valueWidth),
		}
		tableData = append(tableData, row)
	}

	return pterm.DefaultTable.
		WithWriter(writer).
		WithHasHeader().
		WithHeaderRowSeparator("-").
		WithBoxed().
		WithData(tableData).
		Render()
}
