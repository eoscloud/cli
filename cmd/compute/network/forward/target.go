package forward

import (
	"fmt"
	"reflect"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

const (
	targetIPFlag = "target-ip"
	targetVMFlag = "target-vm"
)

// targetHandler represents the polymorphic port forward target as two flags,
// one per supported target type. Setting either to an empty value yields an
// explicit null target, which clears the target on patch.
type targetHandler struct {
	ip string
	vm string
}

// The field flag name is ignored: a request has exactly one target field.
func newTargetHandler(string) flags.FieldHandler {
	return &targetHandler{}
}

func (h *targetHandler) Attach(fs *pflag.FlagSet, short, usage string) {
	fs.StringVarP(&h.ip, targetIPFlag, short, "", usage+" (target of type ip; empty clears the target)")
	fs.StringVar(&h.vm, targetVMFlag, "", usage+" (target of type vm, given as VM ID; empty clears the target)")
}

func (h *targetHandler) FlagNames() []string {
	return []string{targetIPFlag, targetVMFlag}
}

func (h *targetHandler) Value(cmd *cobra.Command) (any, error) {
	ipSet := cmd.Flags().Changed(targetIPFlag)
	vmSet := cmd.Flags().Changed(targetVMFlag)

	var value *model.PortForwardTargetValue
	switch {
	case ipSet && vmSet:
		return nil, fmt.Errorf("flags --%s and --%s are mutually exclusive", targetIPFlag, targetVMFlag)
	case ipSet && h.ip != "":
		value = model.NewPortForwardTarget(model.NewPortForwardTargetIP(h.ip))
	case vmSet && h.vm != "":
		value = model.NewPortForwardTarget(model.NewPortForwardTargetVM(h.vm))
	case ipSet || vmSet:
		value = model.NullPortForwardTarget()
	default:
		return nil, nil
	}

	if err := value.Validate(); err != nil {
		return nil, err
	}
	return value, nil
}

// registerTargetHandler must run before the port forward commands build their
// flags; it is called explicitly from the command init rather than from its
// own init, since init order between files is not something to rely on.
func registerTargetHandler() {
	flags.RegisterFieldHandler(reflect.TypeOf((*model.PortForwardTargetValue)(nil)), newTargetHandler)
}
