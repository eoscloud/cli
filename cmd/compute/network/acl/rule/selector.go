package rule

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
)

// selectorHandler represents a polymorphic ACL selector list (sources or
// destinations) as one repeatable flag per selector type, e.g. --source-ip,
// --source-vm and --source-group. The flags combine: a rule may select IPs,
// VMs and groups at once. Setting any of them to an empty value with no other
// selectors yields an explicitly empty list, which clears the field on patch.
type selectorHandler struct {
	ipFlag, vmFlag, groupFlag string
	ips, vms, groups          []string
}

// newSelectorHandler derives the flag names from the field's flag name:
// "sources" becomes --source-ip, --source-vm and --source-group.
func newSelectorHandler(fieldFlagName string) flags.FieldHandler {
	prefix := strings.TrimSuffix(fieldFlagName, "s")
	return &selectorHandler{
		ipFlag:    prefix + "-ip",
		vmFlag:    prefix + "-vm",
		groupFlag: prefix + "-group",
	}
}

func (h *selectorHandler) Attach(fs *pflag.FlagSet, short, usage string) {
	fs.StringSliceVarP(&h.ips, h.ipFlag, short, nil, usage+" (selectors of type ip; empty clears the list)")
	fs.StringSliceVar(&h.vms, h.vmFlag, nil, usage+" (selectors of type vm, given as VM IDs; empty clears the list)")
	fs.StringSliceVar(&h.groups, h.groupFlag, nil, usage+" (selectors of type group, given as group IDs; empty clears the list)")
}

func (h *selectorHandler) FlagNames() []string {
	return []string{h.ipFlag, h.vmFlag, h.groupFlag}
}

func (h *selectorHandler) Value(cmd *cobra.Command) (any, error) {
	changed := cmd.Flags().Changed
	if !changed(h.ipFlag) && !changed(h.vmFlag) && !changed(h.groupFlag) {
		return nil, nil
	}

	// A non-nil, possibly empty slice: the pointer makes the field serialize
	// as [] rather than being omitted.
	selectors := make([]model.ACLSelectorValue, 0, len(h.ips)+len(h.vms)+len(h.groups))
	for _, ip := range h.ips {
		selectors = append(selectors, model.NewACLSelector(model.NewACLSelectorIP(ip)))
	}
	for _, id := range h.vms {
		selectors = append(selectors, model.NewACLSelector(model.NewACLSelectorVM(id)))
	}
	for _, id := range h.groups {
		selectors = append(selectors, model.NewACLSelector(model.NewACLSelectorGroup(id)))
	}

	for _, s := range selectors {
		if err := s.Validate(); err != nil {
			return nil, fmt.Errorf("--%s: %w", h.flagFor(s), err)
		}
	}
	return &selectors, nil
}

func (h *selectorHandler) flagFor(s model.ACLSelectorValue) string {
	switch s.SelectorType() {
	case model.ACLSelectorTypeVM:
		return h.vmFlag
	case model.ACLSelectorTypeGroup:
		return h.groupFlag
	default:
		return h.ipFlag
	}
}

// registerSelectorHandler must run before the ACL rule commands build their
// flags; it is called explicitly from the command init rather than from its
// own init, since init order between files is not something to rely on.
func registerSelectorHandler() {
	flags.RegisterFieldHandler(reflect.TypeOf((*[]model.ACLSelectorValue)(nil)), newSelectorHandler)
}
