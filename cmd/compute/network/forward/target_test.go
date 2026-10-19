package forward

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

func buildPatch(t *testing.T, args ...string) (*model.PatchedPortForwardRequest, error) {
	t.Helper()
	sf := flags.NewStructFlags[model.PatchedPortForwardRequest]()
	cmd := &cobra.Command{Use: "patch"}
	sf.AttachFlags(cmd.Flags())
	require.NoError(t, cmd.ParseFlags(args))
	return sf.FlagValuesToObject(cmd)
}

func TestTargetFlags(t *testing.T) {
	t.Run("ip target", func(t *testing.T) {
		req, err := buildPatch(t, "--target-ip", "10.0.0.1")
		require.NoError(t, err)
		require.NotNil(t, req.Target)
		assert.Equal(t, model.NewPortForwardTargetIP("10.0.0.1"), req.Target.PortForwardTarget)
	})

	t.Run("short flag is ip target", func(t *testing.T) {
		req, err := buildPatch(t, "-T", "10.0.0.1")
		require.NoError(t, err)
		require.NotNil(t, req.Target)
		assert.Equal(t, model.NewPortForwardTargetIP("10.0.0.1"), req.Target.PortForwardTarget)
	})

	t.Run("vm target", func(t *testing.T) {
		req, err := buildPatch(t, "--target-vm", "vm-1")
		require.NoError(t, err)
		require.NotNil(t, req.Target)
		assert.Equal(t, model.NewPortForwardTargetVM("vm-1"), req.Target.PortForwardTarget)
	})

	t.Run("empty value clears target", func(t *testing.T) {
		req, err := buildPatch(t, "--target-vm", "")
		require.NoError(t, err)
		require.NotNil(t, req.Target)
		assert.Nil(t, req.Target.PortForwardTarget)
	})

	t.Run("unset omits target", func(t *testing.T) {
		req, err := buildPatch(t, "--name", "fwd")
		require.NoError(t, err)
		assert.Nil(t, req.Target)
		assert.Equal(t, "fwd", req.Name)
	})

	t.Run("both flags are mutually exclusive", func(t *testing.T) {
		_, err := buildPatch(t, "--target-ip", "10.0.0.1", "--target-vm", "vm-1")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "mutually exclusive")
	})

	t.Run("no plain target flag", func(t *testing.T) {
		cmd := &cobra.Command{Use: "patch"}
		flags.NewStructFlags[model.PatchedPortForwardRequest]().AttachFlags(cmd.Flags())
		assert.Nil(t, cmd.Flags().Lookup("target"))
		assert.NotNil(t, cmd.Flags().Lookup(targetIPFlag))
		assert.NotNil(t, cmd.Flags().Lookup(targetVMFlag))
	})
}
