package flags

import (
	"github.com/spf13/pflag"
)

const FileFlagName = "file"

type File struct {
	file *string
}

func (o *File) GetValues() (file string) {
	return *o.file
}

func (o *File) AttachFlags(fs *pflag.FlagSet) {
	o.file = fs.StringP(
		FileFlagName,
		"f",
		"",
		"Input file",
	)
}
