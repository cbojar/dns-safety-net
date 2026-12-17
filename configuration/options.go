package configuration

import "flag"

type Options struct {
	output string
	append bool
	hosts  []string
}

func Read(args []string) (*Options, error) {
	var flags *flag.FlagSet = flag.NewFlagSet("", flag.ContinueOnError)
	var output *string = flags.String("output", "-", "Specify the output file, or - for stdout (default: -)")
	var append *bool = flags.Bool("append", false, "Specify whether the output file should be appended rather than overwritten (default: overwrite)")

	if err := flags.Parse(args); err != nil {
		return nil, err
	}

	return &Options{
		output: *output,
		append: *append,
		hosts:  flags.Args(),
	}, nil
}

func (options *Options) Output() string {
	return options.output
}

func (options *Options) Append() bool {
	return options.append
}

func (options *Options) Hosts() []string {
	return options.hosts
}
