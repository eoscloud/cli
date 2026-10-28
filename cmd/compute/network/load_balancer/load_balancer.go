package load_balancer

import (
	"net/url"
	"strconv"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/cmd/compute/completion"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "load-balancer"
	groupID   = "load-balancer"
)

var CmdLoadBalancer = &cobra.Command{
	Use:   "load-balancer",
	Short: "Manage compute network load-balancer resources",
	Long:  `Manage eos cloud compute network load-balancer resources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getLoadBalancerCRUDClient() api.CRUDClient[
	model.LoadBalancer,
	model.LoadBalancerRequest,
	model.LoadBalancerRequest,
	model.PatchedLoadBalancerRequest,
	model.LoadBalancer,
] {
	return client.Instance.Compute.LoadBalancer
}

func init() {
	flagFilters := map[string]url.Values{}
	flagCompletions := completion.BuildComputeFlagCompletions(flagFilters)
	flagCompletions["ip-family"] = command.BuildStaticCompletionFunc(
		strconv.Itoa(int(model.IpFamily4)),
		strconv.Itoa(int(model.IpFamily6)),
	)
	// load balancers target a vm group
	flagCompletions["target-group-id"] = command.BuildObjectIDCompletionFunc(
		func() api.Lister[model.VMGroup] {
			return client.Instance.Compute.VMGroup
		},
		url.Values{},
	)

	var crud = command.NewCRUDCommand[
		model.LoadBalancer,
		model.LoadBalancerRequest,
		model.LoadBalancerRequest,
		model.PatchedLoadBalancerRequest,
		model.LoadBalancer,
	](
		service,
		component,
		getLoadBalancerCRUDClient,
		flagCompletions,
	)

	var composite = command.NewCompositeCommand(crud.Commands()...)

	CmdLoadBalancer.AddGroup(&cobra.Group{
		ID:    groupID,
		Title: "Load balancer object commands",
	})
	for _, c := range composite.GetCommands() {
		c.GroupID = groupID
		CmdLoadBalancer.AddCommand(c)
	}
}
