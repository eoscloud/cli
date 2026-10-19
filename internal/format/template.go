package format

import (
	"html/template"
	"io"
)

func PrettyFormatTemplate[T any](writer io.Writer, text string, data T) error {
	res, mapErr := toMap(data)
	if mapErr != nil {
		return mapErr
	}
	if execErr := template.Must(template.New("t").Parse(text)).Execute(writer, plainIntegers(res)); execErr != nil {
		return execErr
	}
	_, wErr := writer.Write([]byte{'\n'})
	return wErr
}

func PrettyFormatListTemplate(writer io.Writer, text string, data any) error {
	res, listErr := toList(data)
	if listErr != nil {
		return listErr
	}

	if execErr := template.Must(template.New("t").Parse(text)).Execute(writer, plainIntegers(res)); execErr != nil {
		return execErr
	}
	_, wErr := writer.Write([]byte{'\n'})
	return wErr
}
