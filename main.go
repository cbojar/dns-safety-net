package main

import (
	"fmt"
	"io"
	"net"
	"os"

	"github.com/cbojar/dns-safety-net/configuration"
	r "github.com/cbojar/dns-safety-net/resolution"
)

func main() {
	if options, err := configuration.Read(os.Args[1:]); err != nil {
		panic(err)
	} else if output, err := openOutput(options.Output(), options.Append()); err != nil {
		panic(err)
	} else if hostMap, err := lookUpHosts(options.Hosts()); err != nil {
		panic(err)
	} else if header, err := readHeader(options.Header()); err != nil {
		panic(err)
	} else if err := printIPAddresses(hostMap, header, output); err != nil {
		panic(err)
	} else {
		output.Close()
	}
}

func openOutput(path string, append bool) (io.WriteCloser, error) {
	if path == "-" {
		return os.Stdout, nil
	} else if append {
		return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	} else {
		return os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0644)
	}
}

func lookUpHosts(hosts []string) (r.Resolutions, error) {
	var resolutions r.Resolutions = r.Resolutions{}

	for _, host := range hosts {
		if addresses, err := net.LookupHost(host); err != nil {
			return nil, err
		} else {
			resolutions = append(resolutions, r.NewResolution(host, addresses))
		}
	}

	return resolutions, nil
}

func readHeader(filename string) (string, error) {
	if filename == "" {
		return "", nil
	} else if data, err := os.ReadFile(filename); err != nil {
		return "", err
	} else {
		return string(data), nil
	}
}

func printIPAddresses(hosts r.Resolutions, header string, output io.Writer) error {
	if header != "" {
		if _, err := fmt.Fprintln(output, header); err != nil {
			return err
		}
	}

	for host, address := range hosts.Values() {
		if _, err := fmt.Fprintf(output, "%s\t%s\n", address, host); err != nil {
			return err
		}
	}

	return nil
}
