package command

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
	"go.eoscloud.io/cli/internal/flags"
	"go.eoscloud.io/cli/internal/format"
	"go.eoscloud.io/cli/internal/object"
	"go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

func markRequiredFlags[T any](
	cmd *cobra.Command,
	outputFlags *flags.OutputFormat,
	objectFlags *flags.StructFlags[T],
) error {
	requiredFlagNames, _ := objectFlags.GetFlagNames()
	cmd.MarkFlagsRequiredTogether(requiredFlagNames...)
	for _, flagName := range requiredFlagNames {
		cmd.MarkFlagsOneRequired(flags.FileFlagName, flagName)
	}

	if err := cmd.MarkFlagFilename(flags.FileFlagName, "yaml", "yml", "json"); err != nil {
		return err
	}
	for _, flagName := range requiredFlagNames {
		cmd.MarkFlagsMutuallyExclusive(flags.FileFlagName, flagName)
	}
	return outputFlags.MarkRequiredFlags(cmd)
}

func buildObject[T any](
	cmd *cobra.Command,
	fileFlags *flags.File,
	objectFlags *flags.StructFlags[T],
	fileFields ...string,
) (*T, error) {

	// An object supplied as a JSON/YAML file is decoded as-is.
	if filePath := fileFlags.GetValues(); filePath != "" {
		return object.BuildObject[T](filePath, nil)
	}

	// Otherwise the object is built from individual flags. We return this object
	// directly rather than round-tripping it through object.BuildObject: a
	// custom json.Marshaler on T (e.g. encoding a field for the wire) would
	// otherwise be applied here and again when the request is sent, corrupting
	// the value.
	po, err := objectFlags.FlagValuesToObject(cmd)
	if err != nil {
		return nil, err
	}

	// File-backed flags carry a path; replace it with the file's contents
	// before the request is encoded so the value is sent verbatim.
	if err := flags.ResolveFileFields(po, fileFields); err != nil {
		return nil, err
	}

	return po, nil
}

// unexpectedStatusView gives api.UnexpectedHttpStatusError (which has no json
// tags, so would render as an empty table) a displayable shape.
type unexpectedStatusView struct {
	StatusCode int    `json:"status_code"`
	Method     string `json:"method"`
	URL        string `json:"url"`
	Body       string `json:"body"`
}

// handleAPIError turns an API error into a readable error. The table renderer
// sanitizes every server-controlled key and value itself; the rendered output
// must not be sanitized again, as that would destroy the renderer's own ANSI
// styling.
func handleAPIError(resultErr error) error {
	if resultErr != nil {
		if apiError, ok := errors.AsType[*model.APIError](resultErr); ok {
			buf := new(bytes.Buffer)
			if displayErr := format.DisplayObject(buf, format.TABLE, "", apiError); displayErr != nil {
				return displayErr
			}
			return errors.New(buf.String())
		}
		if unexpectedStatusErr, ok := errors.AsType[*api.UnexpectedHttpStatusError](resultErr); ok {
			buf := new(bytes.Buffer)
			if displayErr := format.DisplayObject(buf, format.TABLE, "", unexpectedStatusView{
				StatusCode: unexpectedStatusErr.StatusCode,
				Method:     string(unexpectedStatusErr.Method),
				URL:        unexpectedStatusErr.URL,
				Body:       unexpectedStatusErr.Body,
			}); displayErr != nil {
				return displayErr
			}
			return errors.New(buf.String())
		}

		if msg := resultErr.Error(); format.SanitizeTerminalLines(msg) != msg {
			return errors.New(format.SanitizeTerminalLines(msg))
		}
		return resultErr
	}
	return nil
}

func displayResult(stdout io.Writer, result any, resultErr error, output format.FormatterType, template string) error {
	if err := handleAPIError(resultErr); err != nil {
		return err
	}

	if displayErr := format.DisplayObject(stdout, output, template, result); displayErr != nil {
		return displayErr
	}
	return nil
}

// DisplayResult renders result (or resultErr, unwrapped into a readable
// message) to stdout using the given output format/template. It is the
// exported form of displayResult for commands outside this package that
// don't fit the resource-bound Creator/Lister/... builders (e.g. a custom
// action with hand-written flags).
func DisplayResult(stdout io.Writer, result any, resultErr error, output format.FormatterType, template string) error {
	return displayResult(stdout, result, resultErr, output, template)
}

func getMapField(obj any, key string) (any, bool) {
	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	enc.SetIndent("", "  ")

	if err := enc.Encode(obj); err != nil {
		return "", false
	}

	result := map[string]any{}
	dec := json.NewDecoder(bytes.NewReader(buf.Bytes()))
	if err := dec.Decode(&result); err != nil {
		return "", false
	}

	r, ok := result[key]
	return r, ok
}

func BuildObjectIDCompletionFunc[T any](
	listFunc func() api.Lister[T],
	filter url.Values,
) func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {

	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) >= 1 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		if toComplete != "" {
			filter.Set("id__startswith", toComplete)
		}
		page, pageErr := listFunc().List(cmd.Context(), filter)
		if pageErr != nil {
			// autocompletion failed, tell User that an ID can be placed manually
			return []string{"ID"}, cobra.ShellCompDirectiveNoFileComp
		}
		objectIds := buildIDCompletions(page.Results)
		if len(objectIds) > 0 {
			return objectIds, cobra.ShellCompDirectiveNoFileComp
		}
		// no valid IDs found (maybe due to filtering), so present user no completion
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
}

// buildIDCompletions turns objects into "<id>\t<label>" completions, skipping
// objects without a string id.
func buildIDCompletions[T any](objects []T) []string {
	var completions []string
	for _, o := range objects {
		id, ok := getMapField(o, "id")
		if !ok {
			continue
		}
		idStr, isStr := id.(string)
		if !isStr {
			continue
		}
		completions = append(completions, cobra.CompletionWithDesc(idStr, completionLabel(o)))
	}
	return completions
}

// completionLabel returns a short human-readable label for an object, shown
// next to its ID in shell completions. It prefers name, then description, then
// slug, and is empty if none is set.
func completionLabel(obj any) string {
	for _, key := range []string{"name", "description", "slug"} {
		if v, ok := getMapField(obj, key); ok {
			if str, isStr := v.(string); isStr && strings.TrimSpace(str) != "" {
				// Completion descriptions are a single line.
				return strings.Join(strings.Fields(str), " ")
			}
		}
	}
	return ""
}

func AttachCompletionFunc[T any](
	vmListFunc func() api.Lister[T],
	filterName string,
	filters map[string]url.Values, result map[string]cobra.CompletionFunc,
) {
	vmFilter := url.Values{}
	if f, ok := filters[filterName]; ok {
		vmFilter = f
	}
	result[filterName] = BuildObjectIDCompletionFunc[T](vmListFunc, vmFilter)
}

// BuildStaticCompletionFunc returns a flag completion func offering a fixed
// set of values, e.g. for enum flags.
func BuildStaticCompletionFunc(values ...string) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		return values, cobra.ShellCompDirectiveNoFileComp
	}
}
