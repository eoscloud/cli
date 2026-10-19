package format

import (
	"encoding/json"
	"io"
)

func PrettyFormatJSON[T any](writer io.Writer, data T) error {
	enc := json.NewEncoder(writer)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}
