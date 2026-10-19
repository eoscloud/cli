package flags

import (
	"github.com/spf13/cobra"
	pflag2 "github.com/spf13/pflag"
	"go.eoscloud.io/cli/internal/format"
	"go.eoscloud.io/cli/internal/pflag"
)

const OutputFlagName = "output"
const OutputTemplateFlagName = "template"

type OutputFormat struct {
	Format   *pflag.ChoiceValue
	Template *string
}

func (o *OutputFormat) GetValues() (format, template string) {
	if o.Template != nil {
		template = *o.Template
	}
	if o.Format != nil {
		format = o.Format.String()
	}
	return
}

func (o *OutputFormat) MarkRequiredFlags(cmd *cobra.Command) error {
	output, getErr := cmd.Flags().GetString(OutputFlagName)
	if getErr != nil {
		return getErr
	}
	if format.FormatterType(output) == format.TEMPLATE {
		return cmd.MarkFlagRequired(OutputTemplateFlagName)
	}
	return nil
}

// RegisterOutputCompletions registers shell completion for the --output flag
// on every command below (and including) root that carries one. The flag
// sets are built in many places, so this is done once on the finished tree.
func RegisterOutputCompletions(root *cobra.Command) {
	if f := root.LocalFlags().Lookup(OutputFlagName); f != nil {
		if _, ok := f.Value.(*pflag.ChoiceValue); ok {
			_ = root.RegisterFlagCompletionFunc(OutputFlagName, completeOutputFormat)
		}
	}
	for _, sub := range root.Commands() {
		RegisterOutputCompletions(sub)
	}
}

func completeOutputFormat(*cobra.Command, []string, string) ([]cobra.Completion, cobra.ShellCompDirective) {
	return outputFormats, cobra.ShellCompDirectiveNoFileComp
}

var outputFormats = []cobra.Completion{
	string(format.JSON),
	string(format.YAML),
	string(format.TEMPLATE),
	string(format.TABLE),
}

func (o *OutputFormat) AttachFlags(fs *pflag2.FlagSet) {
	o.Format = pflag.StringChoice(outputFormats)
	_ = o.Format.Set(string(format.TABLE))
	fs.VarP(
		o.Format,
		OutputFlagName,
		"o",
		"The type of the data line.",
	)
	o.Template = fs.StringP(
		OutputTemplateFlagName,
		"t",
		"",
		"Template to render the data line.",
	)
}
