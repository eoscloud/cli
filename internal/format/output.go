package format

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
)

type FormatterType string

const TABLE = FormatterType("table")
const JSON = FormatterType("json")
const YAML = FormatterType("yaml")
const TEMPLATE = FormatterType("template")

func topMap(in interface{}, tagName string) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	v := reflect.ValueOf(in)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Map:
		// Maps (e.g. common/model.Statistics) are already key/value data; copy them as-is.
		for _, key := range v.MapKeys() {
			result[fmt.Sprint(key.Interface())] = v.MapIndex(key).Interface()
		}
		return result, nil
	case reflect.Struct:
		if err := addStructFields(result, v, tagName); err != nil {
			return nil, err
		}
		return result, nil
	default:
		return nil, fmt.Errorf("topMap only accepts struct, struct pointer, map, or map pointer; got %T", in)
	}
}

// addStructFields fills result with v's tagged fields, keyed by their tag
// name. An anonymous field with no tag of its own (e.g. an embedded struct
// like model.BillingAccountItem's *BillingAccount) is not itself a
// displayable value - mirroring how encoding/json promotes its fields to the
// enclosing object, its fields are merged into result instead of being
// dropped. A nil embedded pointer contributes nothing.
func addStructFields(result map[string]interface{}, v reflect.Value, tagName string) error {
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		fi := t.Field(i)
		fv := v.Field(i)

		if tagValue := fi.Tag.Get(tagName); tagValue != "" {
			tagValues := strings.SplitN(tagValue, ",", 2)
			result[tagValues[0]] = fv.Interface()
			continue
		}

		if !fi.Anonymous {
			continue
		}

		ev := fv
		if ev.Kind() == reflect.Pointer {
			if ev.IsNil() {
				continue
			}
			ev = ev.Elem()
		}
		if ev.Kind() != reflect.Struct {
			continue
		}
		if err := addStructFields(result, ev, tagName); err != nil {
			return err
		}
	}
	return nil
}

func DisplayObject(writer io.Writer, formatter FormatterType, template string, obj any) error {
	displayObject, decodeErr := topMap(obj, "json")
	if decodeErr != nil {
		return decodeErr
	}
	switch formatter {
	case JSON:
		return PrettyFormatJSON(writer, displayObject)
	case YAML:
		return PrettyFormatYAML(writer, displayObject)
	case TEMPLATE:
		return PrettyFormatTemplate(writer, template, displayObject)
	case TABLE:
		return PrettyFormatTableObject(writer, displayObject)
	default:
		return errors.New("unknown formatter")
	}
}

func DisplayObjects(writer io.Writer, formatter FormatterType, template string, objs []any) error {
	displayObjects, err := toDisplayObjects(objs)
	if err != nil {
		return err
	}

	switch formatter {
	case JSON:
		return PrettyFormatJSON(writer, displayObjects)
	case YAML:
		return PrettyFormatYAML(writer, displayObjects)
	case TEMPLATE:
		return formatListTemplate(writer, template, displayObjects)
	case TABLE:
		return formatTable(writer, displayObjects)
	default:
		return errors.New("unknown formatter")
	}
}

func toDisplayObjects(objs []any) ([]any, error) {
	displayObjects := make([]any, len(objs))
	for i, o := range objs {
		displayObject, err := topMap(o, "json")
		if err != nil {
			return nil, err
		}
		displayObjects[i] = displayObject
	}
	return displayObjects, nil
}

func writeNoObjectsFound(writer io.Writer) error {
	_, err := writer.Write([]byte("no objects found\n"))
	return err
}

func formatListTemplate(writer io.Writer, template string, objs []any) error {
	if len(objs) == 0 {
		return writeNoObjectsFound(writer)
	}
	return PrettyFormatListTemplate(writer, template, objs)
}

func formatTable(writer io.Writer, objs []any) error {
	if len(objs) == 0 {
		return writeNoObjectsFound(writer)
	}
	for _, o := range objs {
		if err := PrettyFormatTableObject(writer, o); err != nil {
			return err
		}
		_, _ = writer.Write([]byte("\n"))
	}
	return nil
}
