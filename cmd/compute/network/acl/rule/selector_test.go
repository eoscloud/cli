package rule

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

func buildPatch(t *testing.T, args ...string) (*model.PatchedACLRuleRequest, error) {
	t.Helper()
	sf := flags.NewStructFlags[model.PatchedACLRuleRequest]()
	cmd := &cobra.Command{Use: "patch"}
	sf.AttachFlags(cmd.Flags())
	require.NoError(t, cmd.ParseFlags(args))
	return sf.FlagValuesToObject(cmd)
}

func selectors(values ...model.ACLSelector) *[]model.ACLSelectorValue {
	out := make([]model.ACLSelectorValue, 0, len(values))
	for _, v := range values {
		out = append(out, model.NewACLSelector(v))
	}
	return &out
}

func TestSelectorFlags(t *testing.T) {
	t.Run("flags per field and type", func(t *testing.T) {
		cmd := &cobra.Command{Use: "patch"}
		flags.NewStructFlags[model.PatchedACLRuleRequest]().AttachFlags(cmd.Flags())
		for _, name := range []string{
			"source-ip", "source-vm", "source-group",
			"destination-ip", "destination-vm", "destination-group",
		} {
			assert.NotNil(t, cmd.Flags().Lookup(name), name)
		}
		assert.Nil(t, cmd.Flags().Lookup("sources"))
		assert.Nil(t, cmd.Flags().Lookup("destinations"))
	})

	t.Run("types combine within a field", func(t *testing.T) {
		req, err := buildPatch(t,
			"--source-ip", "10.0.0.0/24,192.168.1.5",
			"--source-vm", "vm-1",
			"--source-group", "grp-1",
			"--source-ip", "172.16.0.1",
		)
		require.NoError(t, err)
		assert.Equal(t, selectors(
			model.NewACLSelectorIP("10.0.0.0/24"),
			model.NewACLSelectorIP("192.168.1.5"),
			model.NewACLSelectorIP("172.16.0.1"),
			model.NewACLSelectorVM("vm-1"),
			model.NewACLSelectorGroup("grp-1"),
		), req.Sources)
		assert.Nil(t, req.Destinations, "untouched field stays omitted")
	})

	t.Run("sources and destinations are independent", func(t *testing.T) {
		req, err := buildPatch(t, "--source-vm", "vm-1", "--destination-ip", "10.0.0.1")
		require.NoError(t, err)
		assert.Equal(t, selectors(model.NewACLSelectorVM("vm-1")), req.Sources)
		assert.Equal(t, selectors(model.NewACLSelectorIP("10.0.0.1")), req.Destinations)
	})

	t.Run("empty value clears the list", func(t *testing.T) {
		req, err := buildPatch(t, "--source-ip", "")
		require.NoError(t, err)
		require.NotNil(t, req.Sources)
		assert.Empty(t, *req.Sources)
	})

	t.Run("unset omits both lists", func(t *testing.T) {
		req, err := buildPatch(t, "--name", "rule")
		require.NoError(t, err)
		assert.Nil(t, req.Sources)
		assert.Nil(t, req.Destinations)
		assert.Equal(t, "rule", req.Name)
	})

	t.Run("blank selector is rejected", func(t *testing.T) {
		_, err := buildPatch(t, "--destination-vm", "vm-1,,vm-2")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "--destination-vm")
		assert.Contains(t, err.Error(), "id is required")
	})

	t.Run("plain string lists are unaffected", func(t *testing.T) {
		req, err := buildPatch(t, "--source-ports", "80,443")
		require.NoError(t, err)
		require.NotNil(t, req.SourcePorts)
		assert.Equal(t, []string{"80", "443"}, *req.SourcePorts)
	})
}
