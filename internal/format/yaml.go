package format

import (
	"io"

	"github.com/goccy/go-yaml"
)

func PrettyFormatYAML[T any](writer io.Writer, data T) error {
	enc := yaml.NewEncoder(writer, yaml.Indent(2), yaml.UseJSONMarshaler())
	defer func() {
		_ = enc.Close()
	}()
	return enc.Encode(data)
}
