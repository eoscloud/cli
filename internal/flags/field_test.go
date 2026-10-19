package flags

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pair is a field type with no single-value flag representation; the test
// handler splits it into --pair-left and --pair-right.
type pair struct {
	Left  string
	Right string
}

type pairStruct struct {
	Name string `json:"name"`
	Pair *pair  `json:"pair,omitempty" shortflag:"p"`
}

type pairHandler struct {
	left, right string
	short       string
}

func (h *pairHandler) Attach(fs *pflag.FlagSet, short, usage string) {
	h.short = short
	fs.StringVarP(&h.left, "pair-left", short, "", usage)
	fs.StringVar(&h.right, "pair-right", "", usage)
}

func (h *pairHandler) FlagNames() []string { return []string{"pair-left", "pair-right"} }

func (h *pairHandler) Value(cmd *cobra.Command) (any, error) {
	if !cmd.Flags().Changed("pair-left") && !cmd.Flags().Changed("pair-right") {
		return nil, nil
	}
	return &pair{Left: h.left, Right: h.right}, nil
}

func TestFieldHandler(t *testing.T) {
	RegisterFieldHandler(reflect.TypeOf((*pair)(nil)), func(string) FieldHandler { return &pairHandler{} })
	t.Cleanup(func() { delete(fieldHandlers, reflect.TypeOf((*pair)(nil))) })

	build := func(t *testing.T, args ...string) (*pairStruct, *cobra.Command) {
		t.Helper()
		sf := NewStructFlags[pairStruct]()
		cmd := &cobra.Command{Use: "x"}
		sf.AttachFlags(cmd.Flags())
		require.NoError(t, cmd.ParseFlags(args))
		obj, err := sf.FlagValuesToObject(cmd)
		require.NoError(t, err)
		return obj, cmd
	}

	t.Run("stand-in flags replace the field flag", func(t *testing.T) {
		_, cmd := build(t)
		assert.Nil(t, cmd.Flags().Lookup("pair"))
		assert.NotNil(t, cmd.Flags().Lookup("pair-left"))
		assert.NotNil(t, cmd.Flags().Lookup("pair-right"))
		assert.NotNil(t, cmd.Flags().ShorthandLookup("p"), "shortflag tag is passed to the handler")
	})

	t.Run("flag names expand to the stand-in flags", func(t *testing.T) {
		required, optional := NewStructFlags[pairStruct]().GetFlagNames()
		assert.Equal(t, []string{"name"}, required)
		assert.Equal(t, []string{"pair-left", "pair-right"}, optional)
	})

	t.Run("value is set from the stand-in flags", func(t *testing.T) {
		obj, _ := build(t, "--name", "n", "--pair-left", "l", "--pair-right", "r")
		assert.Equal(t, "n", obj.Name)
		assert.Equal(t, &pair{Left: "l", Right: "r"}, obj.Pair)
	})

	t.Run("unset flags leave the field nil", func(t *testing.T) {
		obj, _ := build(t, "--name", "n")
		assert.Nil(t, obj.Pair)
	})

	t.Run("unregistered type is a plain flag", func(t *testing.T) {
		cmd := &cobra.Command{Use: "x"}
		NewStructFlags[testStruct]().AttachFlags(cmd.Flags())
		assert.NotNil(t, cmd.Flags().Lookup("name"))
	})
}
