package loadbalancer

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/client"
	"go.eoscloud.io/cli/internal/command"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

const (
	service   = "compute"
	component = "load-balancer-product"
)

var CmdLoadBalancerProduct = &cobra.Command{
	Use:   "loadbalancer",
	Short: "load balancer product",
	Long:  `eos cloud compute load balancer product commands`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func getListLoadBalancerProductsAPICall() func() api.Lister[model.LoadBalancerProduct] {
	return func() api.Lister[model.LoadBalancerProduct] {
		return client.Instance.Compute.LoadBalancerProduct
	}
}

func getLoadBalancerProductAPICall() func() api.Getter[model.LoadBalancerProduct] {
	return func() api.Getter[model.LoadBalancerProduct] {
		return client.Instance.Compute.LoadBalancerProduct
	}
}

func init() {
	var composite = command.NewCompositeCommand(
		command.NewListCommand[any, model.LoadBalancerProduct](
			service,
			component,
			getListLoadBalancerProductsAPICall(),
		),
		command.NewGetCommand[any, model.LoadBalancerProduct](
			service,
			component,
			getLoadBalancerProductAPICall(),
			getListLoadBalancerProductsAPICall(),
		),
	)

	for _, c := range composite.GetCommands() {
		CmdLoadBalancerProduct.AddCommand(c)
	}
}
