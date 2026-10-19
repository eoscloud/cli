package pflag

// ChoiceValue implements the [pflag.Value] interface.
type ChoiceValue struct {
	value    string
	validate func(string) error
}

// Set sets the value of the choice.
func (f *ChoiceValue) Set(s string) error {
	err := f.validate(s)
	if err != nil {
		return err
	}

	f.value = s
	return nil
}

// Type returns the type of the choice, which must be "string" for [pflag.FlagSet.GetString].
func (f *ChoiceValue) Type() string { return "string" }

// String returns the current value of the choice.
func (f *ChoiceValue) String() string { return f.value }
