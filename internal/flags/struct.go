package flags

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

type StructFlags[T any] struct {
	object *T
	values map[string]any
	// handlers holds the registered FieldHandler for each field (by json
	// name) that is represented by stand-in flags instead of a single one.
	handlers map[string]FieldHandler
}

type structField struct {
	Name          string
	FlagName      string
	FlagShortName string
	Value         any
}

func toStructFields(in interface{}) (requiredFields []structField, optionalFields []structField, err error) {
	v := reflect.ValueOf(in)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct { // Non-structural return error
		return nil, nil, fmt.Errorf("topMap only accepts struct or struct pointer; got %T", v)
	}

	t := v.Type()
	// Traversing structure fields
	// Specify the tagName value as the key in the map; the field value as the value in the map
	for i := 0; i < v.NumField(); i++ {
		fi := t.Field(i)
		if tagValue := fi.Tag.Get("json"); tagValue != "" {
			tagValues := strings.SplitN(tagValue, ",", 2)
			fieldName := tagValues[0]
			flagName := strings.ReplaceAll(fieldName, "_", "-")
			flagShortName := ""
			if shortFlagTagValue := fi.Tag.Get("shortflag"); shortFlagTagValue != "" {
				flagShortName = shortFlagTagValue
			}
			sf := structField{
				Name:          fieldName,
				FlagName:      flagName,
				FlagShortName: flagShortName,
				Value:         v.Field(i).Interface(),
			}

			if slices.Contains(tagValues[1:], "omitempty") {
				optionalFields = append(optionalFields, sf)
			} else {
				requiredFields = append(requiredFields, sf)
			}
		}
	}
	return requiredFields, optionalFields, nil
}

func (f *StructFlags[T]) attachFlags(fs *pflag.FlagSet, requiredFlags []structField, required bool) {
	usage := "Required object property"
	if !required {
		usage = "Optional object property"
	}

	r := flagRegistrar{fs: fs, usage: usage}
	for _, sf := range requiredFlags {
		if h, ok := newFieldHandler(sf); ok {
			h.Attach(fs, sf.FlagShortName, usage)
			f.handlers[sf.Name] = h
			continue
		}
		switch sf.Value.(type) {
		case bool, *bool:
			f.values[sf.Name] = r.registerBool(sf)
		case int, *int, int8, *int8, int16, *int16, int32, *int32, int64, *int64, model.IpFamilyEnum:
			f.values[sf.Name] = r.registerInt(sf)
		case uint, *uint, uint8, *uint8, uint16, *uint16, uint32, *uint32, uint64, *uint64:
			f.values[sf.Name] = r.registerUint(sf)
		case []string, *[]string:
			f.values[sf.Name] = r.registerStringSlice(sf)
		default:
			f.values[sf.Name] = r.registerString(sf)
		}
	}
}

type flagRegistrar struct {
	fs    *pflag.FlagSet
	usage string
}

func (r *flagRegistrar) registerString(sf structField) any {
	if sf.FlagShortName != "" {
		return r.fs.StringP(sf.FlagName, sf.FlagShortName, "", r.usage)
	}
	return r.fs.String(sf.FlagName, "", r.usage)
}

func (r *flagRegistrar) registerBool(sf structField) any {
	if sf.FlagShortName != "" {
		return r.fs.BoolP(sf.FlagName, sf.FlagShortName, false, r.usage)
	}
	return r.fs.Bool(sf.FlagName, false, r.usage)
}

func (r *flagRegistrar) registerInt(sf structField) any {
	if sf.FlagShortName != "" {
		return r.fs.IntP(sf.FlagName, sf.FlagShortName, 0, r.usage)
	}
	return r.fs.Int(sf.FlagName, 0, r.usage)
}

func (r *flagRegistrar) registerUint(sf structField) any {
	if sf.FlagShortName != "" {
		return r.fs.UintP(sf.FlagName, sf.FlagShortName, 0, r.usage)
	}
	return r.fs.Uint(sf.FlagName, 0, r.usage)
}

func (r *flagRegistrar) registerStringSlice(sf structField) any {
	if sf.FlagShortName != "" {
		return r.fs.StringSliceP(sf.FlagName, sf.FlagShortName, nil, r.usage)
	}
	return r.fs.StringSlice(sf.FlagName, nil, r.usage)
}

func (f *StructFlags[T]) GetFlagNames() ([]string, []string) {

	requiredFlags, optionalFlags, err := toStructFields(f.object)
	if err != nil {
		panic(err)
	}

	return flagNames(requiredFlags), flagNames(optionalFlags)
}

// flagNames returns the flag names for the fields, expanding a field with a
// registered FieldHandler into the names of its stand-in flags.
func flagNames(fields []structField) []string {
	names := make([]string, 0, len(fields))
	for _, sf := range fields {
		if h, ok := newFieldHandler(sf); ok {
			names = append(names, h.FlagNames()...)
			continue
		}
		names = append(names, sf.FlagName)
	}
	return names
}

func (f *StructFlags[T]) AttachFlags(fs *pflag.FlagSet) {
	requiredFlags, optionalFlags, err := toStructFields(f.object)
	if err != nil {
		panic(err)
	}

	f.attachFlags(fs, requiredFlags, true)
	f.attachFlags(fs, optionalFlags, false)
}

func (f *StructFlags[T]) FlagValuesToObject(cmd *cobra.Command) (*T, error) {

	intermediate := map[string]any{}
	for k, y := range f.values {
		if cmd.Flags().Lookup(strings.ReplaceAll(k, "_", "-")).Changed {
			intermediate[k] = y
		}
	}

	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(intermediate); err != nil {
		return nil, err
	}

	result := new(T)
	dec := json.NewDecoder(bytes.NewReader(buf.Bytes()))
	if err := dec.Decode(&result); err != nil {
		return nil, err
	}

	if err := f.applyHandlers(cmd, result); err != nil {
		return nil, err
	}

	return result, nil
}

// applyHandlers sets every field with a registered FieldHandler from its
// stand-in flags. Fields whose flags were not set are left untouched.
func (f *StructFlags[T]) applyHandlers(cmd *cobra.Command, obj *T) error {
	if len(f.handlers) == 0 {
		return nil
	}

	v := reflect.ValueOf(obj).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		fieldName, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		h, ok := f.handlers[fieldName]
		if !ok {
			continue
		}
		value, err := h.Value(cmd)
		if err != nil {
			return err
		}
		if value == nil {
			continue
		}
		v.Field(i).Set(reflect.ValueOf(value))
	}

	return nil
}

// ResolveFileFields resolves the named string fields (identified by their json
// tag name, e.g. "user_data"): for each such field whose value starts with "@",
// the "@" is stripped and the file at the remaining path is read, its contents
// replacing the field value. Values without an "@" prefix are left unchanged.
// This lets a flag accept either a literal value or an "@path" reference while
// the request field itself carries the resolved contents as a string.
func ResolveFileFields[T any](obj *T, fieldNames []string) error {
	if obj == nil || len(fieldNames) == 0 {
		return nil
	}

	want := make(map[string]struct{}, len(fieldNames))
	for _, name := range fieldNames {
		want[name] = struct{}{}
	}

	v := reflect.ValueOf(obj).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		fieldName, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if _, ok := want[fieldName]; !ok {
			continue
		}
		if err := resolveFileField(v.Field(i), fieldName); err != nil {
			return err
		}
	}

	return nil
}

// resolveFileField replaces an "@path" value with the referenced file's
// contents. Non-string, empty, and values without an "@" prefix are left
// unchanged.
func resolveFileField(fv reflect.Value, fieldName string) error {
	if fv.Kind() != reflect.String {
		return nil
	}
	path, ok := strings.CutPrefix(fv.String(), "@")
	if !ok {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s file: %w", fieldName, err)
	}
	fv.SetString(string(data))
	return nil
}

func NewStructFlags[T any]() *StructFlags[T] {
	return &StructFlags[T]{
		object:   new(T),
		values:   make(map[string]any),
		handlers: make(map[string]FieldHandler),
	}
}
