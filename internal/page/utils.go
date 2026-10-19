package page

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

func RetrievePagedResults[T any](
	ctx context.Context,
	lister api.Lister[T],
	filterValues url.Values,
	startPage,
	followPages uint,
) ([]T, error) {

	objects := make([]T, 0)
	count := 0
	for {
		count++
		page, fetchErr := lister.List(ctx, filterValues)
		if fetchErr != nil {
			return nil, fetchErr
		}
		if page == nil {
			return nil, errors.New("page is nil")
		}
		objects = append(objects, page.Results...)
		if page.Next == nil || count >= int(followPages) {
			break
		}
		filterValues[flags.PageFlagName] = []string{fmt.Sprintf("%d", startPage+uint(count))}
	}
	return objects, nil
}
