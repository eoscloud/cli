package flags

import (
	"github.com/spf13/pflag"
)

const PageFlagName = "page"
const PageFollowFlagName = "page-follow"

type Page struct {
	startPage   *uint
	followPages *uint
}

func (o *Page) GetValues() (startPage, followPages uint) {
	if o.startPage != nil {
		startPage = *o.startPage
	}
	if o.followPages != nil {
		followPages = *o.followPages
	}
	return
}

func (o *Page) AttachFlags(fs *pflag.FlagSet) {
	o.startPage = fs.UintP(
		PageFlagName,
		"p",
		1,
		"Start page",
	)
	o.followPages = fs.UintP(
		PageFollowFlagName,
		"l",
		5,
		"Pages to follow page from start page",
	)
}
