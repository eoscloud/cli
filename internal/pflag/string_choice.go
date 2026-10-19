package pflag

import "fmt"

// StringChoice returns a [ChoiceValue] that validates the value against a set
// of choices. Only the last value will be used if multiple values are set.
func StringChoice(choices []string) *ChoiceValue {
	return &ChoiceValue{
		validate: func(s string) error {
			for _, choice := range choices {
				if s == choice {
					return nil
				}
			}
			return fmt.Errorf("must be one of %v", choices)
		},
	}
}
