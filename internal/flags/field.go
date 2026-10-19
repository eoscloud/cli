package flags

import (
	"reflect"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// FieldHandler stands in for a request field that has no single-value flag
// representation, e.g. a polymorphic object. It registers one or more flags
// in place of the field and builds the field's value from them.
type FieldHandler interface {
	// Attach registers the stand-in flags. short is the field's shortflag tag
	// (possibly empty) and usage the text used for the field's sibling flags.
	Attach(fs *pflag.FlagSet, short, usage string)
	// FlagNames returns the names of the flags Attach registers, so they can
	// be marked required or optional like the field they replace.
	FlagNames() []string
	// Value returns the field's value, or nil when none of the flags was set.
	// The returned value must be assignable to the field's type.
	Value(cmd *cobra.Command) (any, error)
}

// FieldHandlerFactory creates the handler for one field. fieldFlagName is the
// flag name the field would have had (its json name with "_" replaced by
// "-"), so a handler serving several fields of the same type can derive
// distinct flag names from it.
type FieldHandlerFactory func(fieldFlagName string) FieldHandler

var fieldHandlers = map[reflect.Type]FieldHandlerFactory{}

// RegisterFieldHandler makes every StructFlags field of type t be represented
// by the handler newHandler returns instead of a single flag. It is meant to
// be called from init.
func RegisterFieldHandler(t reflect.Type, newHandler FieldHandlerFactory) {
	fieldHandlers[t] = newHandler
}

func newFieldHandler(sf structField) (FieldHandler, bool) {
	newHandler, ok := fieldHandlers[reflect.TypeOf(sf.Value)]
	if !ok {
		return nil, false
	}
	return newHandler(sf.FlagName), true
}
