package flags

import (
	"net/url"
	"strings"

	"github.com/spf13/pflag"
)

const FilterFlagName = "filter"

type Filter struct {
	filter *[]string
}

func (o *Filter) GetValues() (filter url.Values) {
	filter = url.Values{}
	for _, f := range *o.filter {
		parts := strings.SplitN(f, "=", 2)
		key, value := parts[0], parts[1]
		filter[key] = []string{value}
	}
	return
}

func (o *Filter) AttachFlags(fs *pflag.FlagSet) {
	o.filter = fs.StringSliceP(
		FilterFlagName,
		"q",
		[]string{},
		"Filter output",
	)
}
