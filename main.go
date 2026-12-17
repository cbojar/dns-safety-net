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
	} else if err := printIPAddresses(hostMap, output); err != nil {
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

func printIPAddresses(hosts r.Resolutions, output io.Writer) error {
	for host, address := range hosts.Values() {
		if _, err := fmt.Fprintf(output, "%s\t%s\n", address, host); err != nil {
			return err
		}
	}

	return nil
}
