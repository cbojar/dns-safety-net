package configuration

import "flag"

type Options struct {
	output string
	hosts  []string
}

func Read(args []string) (*Options, error) {
	var flags *flag.FlagSet = flag.NewFlagSet("", flag.ContinueOnError)
	var output *string = flags.String("output", "-", "Specify the output file, or - for stdout (default: -)")

	if err := flags.Parse(args); err != nil {
		return nil, err
	}

	return &Options{
		output: *output,
		hosts:  flags.Args(),
	}, nil
}

func (options *Options) Output() string {
	return options.output
}

func (options *Options) Hosts() []string {
	return options.hosts
}
