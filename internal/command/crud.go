package command

import (
	"github.com/spf13/cobra"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

type Command interface {
	GetCommand() *cobra.Command
}

type CompositeCommand struct {
	elements []Command
}

func (c *CompositeCommand) GetCommands() []*cobra.Command {
	result := make([]*cobra.Command, len(c.elements))
	for i, element := range c.elements {
		result[i] = element.GetCommand()
	}
	return result
}

func NewCompositeCommand(commands ...Command) *CompositeCommand {
	r := &CompositeCommand{
		elements: make([]Command, len(commands)),
	}
	copy(r.elements, commands)
	return r
}

func (c *CompositeCommand) Add(commands ...Command) {
	c.elements = append(c.elements, commands...)
}

type CRUDCommand[L, C, U, P, D any] struct {
	list        Command
	create      Command
	get         Command
	update      Command
	updateParts Command
	delete      Command
	actions     Command
}

func (c *CRUDCommand[L, C, U, P, D]) GetCommands() []*cobra.Command {
	return []*cobra.Command{
		c.list.GetCommand(),
		c.create.GetCommand(),
		c.get.GetCommand(),
		c.update.GetCommand(),
		c.updateParts.GetCommand(),
		c.delete.GetCommand(),
		c.actions.GetCommand(),
	}
}

func (c *CRUDCommand[L, C, U, P, D]) Commands() []Command {
	return []Command{c.list, c.create, c.get, c.update, c.updateParts, c.delete, c.actions}
}

func NewCRUDCommand[L, C, U, P, D any](
	service, component string,
	getAPIClient func() api.CRUDClient[L, C, U, P, D],
	flagCompletions map[string]cobra.CompletionFunc,
) *CRUDCommand[L, C, U, P, D] {

	var listAPICall = func() api.Lister[L] {
		return getAPIClient()
	}

	var createAPICall = func() api.Creator[C, D] {
		return getAPIClient()
	}

	var getAPICall = func() api.Getter[D] {
		return getAPIClient()
	}

	var deleteAPICall = func() api.Deleter {
		return getAPIClient()
	}

	var updateAPICall = func() api.Updater[U, D] {
		return getAPIClient()
	}

	var partialUpdateAPICall = func() api.PartialUpdater[P, D] {
		return getAPIClient()
	}

	var actionsAPICall = func() api.ServerSideActionsFetcher {
		return getAPIClient()
	}

	list := NewListCommand[any, L](
		service,
		component,
		listAPICall,
	)
	create := NewCreateCommand[C, D](
		service,
		component,
		createAPICall,
		flagCompletions,
	)
	get := NewGetCommand[any, D, L](
		service,
		component,
		getAPICall,
		listAPICall,
	)
	update := NewUpdateCommand[U, D, L](
		service,
		component,
		updateAPICall,
		listAPICall,
		flagCompletions,
	)
	updatePartial := NewPatchCommand[P, D, L](
		service,
		component,
		partialUpdateAPICall,
		listAPICall,
		flagCompletions,
	)
	del := NewDeleteCommand[any, any, L](
		service,
		component,
		deleteAPICall,
		listAPICall,
	)
	actions := NewActionsCommand[any, any, L](
		service,
		component,
		actionsAPICall,
		listAPICall,
	)

	return &CRUDCommand[L, C, U, P, D]{
		list:        list,
		create:      create,
		get:         get,
		update:      update,
		updateParts: updatePartial,
		delete:      del,
		actions:     actions,
	}
}
