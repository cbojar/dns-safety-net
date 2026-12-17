package configuration

import (
	"flag"
	"io"
	"os"
	"slices"
	"strings"
)

type Options struct {
	output string
	append bool
	header string
	hosts  []string
}

func Read(args []string) (*Options, error) {
	var err error

	var flags *flag.FlagSet = flag.NewFlagSet("", flag.ContinueOnError)
	var output *string = flags.String("output", "-", "Specify the output file, or - for stdout (default: -)")
	var append *bool = flags.Bool("append", false, "Specify whether the output file should be appended rather than overwritten (default: overwrite)")
	var hostsFrom *string = flags.String("hosts-from", "", "Specify the input file, or - for stdin (default: read hosts from args)")
	var header *string = flags.String("header", "", "Specify a file to prepend to the output. This could be the system's hosts file, making this an easy drop-in that preserves existing records (default: none)")

	if err = flags.Parse(args); err != nil {
		return nil, err
	}

	var hosts []string
	if hosts, err = readHosts(flags.Args(), *hostsFrom); err != nil {
		return nil, err
	} else {
		hosts = cleanHosts(hosts)
	}

	return &Options{
		output: *output,
		append: *append,
		header: *header,
		hosts:  hosts,
	}, nil
}

func readHosts(args []string, source string) ([]string, error) {
	switch source {
	case "":
		return args, nil
	case "-":
		return readHostsFromStdin()
	default:
		return readHostsFromFile(source)
	}
}

func readHostsFromStdin() ([]string, error) {
	if data, err := io.ReadAll(os.Stdin); err != nil {
		return nil, err
	} else {
		return slices.Collect(strings.Lines(string(data))), nil
	}
}

func readHostsFromFile(filename string) ([]string, error) {
	if data, err := os.ReadFile(filename); err != nil {
		return nil, err
	} else {
		return slices.Collect(strings.Lines(string(data))), nil
	}
}

func cleanHosts(hosts []string) []string {
	var clean []string = []string{}

	for _, host := range hosts {
		if trimmed := strings.TrimSpace(host); trimmed == "" {
			continue
		} else if strings.HasPrefix(trimmed, "#") {
			continue
		} else {
			clean = append(clean, trimmed)
		}
	}

	return clean
}

func (options *Options) Output() string {
	return options.output
}

func (options *Options) Append() bool {
	return options.append
}

func (options *Options) Header() string {
	return options.header
}

func (options *Options) Hosts() []string {
	return options.hosts
}
