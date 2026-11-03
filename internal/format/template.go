package format

import (
	"fmt"
	"io"
	"text/template"
)

func PrettyFormatTemplate[T any](writer io.Writer, text string, data T) error {
	res, mapErr := toMap(data)
	if mapErr != nil {
		return mapErr
	}
	return executeTemplate(writer, text, plainIntegers(res))
}

func PrettyFormatListTemplate(writer io.Writer, text string, data any) error {
	res, listErr := toList(data)
	if listErr != nil {
		return listErr
	}
	return executeTemplate(writer, text, plainIntegers(res))
}

// executeTemplate renders with text/template: the output is a terminal, not
// HTML, so values must not be HTML-escaped. A bad template is an error.
func executeTemplate(writer io.Writer, text string, data any) error {
	tmpl, parseErr := template.New("t").Parse(text)
	if parseErr != nil {
		return fmt.Errorf("parse template: %w", parseErr)
	}
	if execErr := tmpl.Execute(writer, data); execErr != nil {
		return execErr
	}
	_, wErr := writer.Write([]byte{'\n'})
	return wErr
}
