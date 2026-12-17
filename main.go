package main

import (
	"fmt"
	"io"
	"net"
	"os"

	"github.com/cbojar/dns-safety-net/configuration"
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

func lookUpHosts(hosts []string) (map[string][]string, error) {
	var hostMap map[string][]string = map[string][]string{}

	for _, host := range hosts {
		if addresses, err := net.LookupHost(host); err != nil {
			return nil, err
		} else {
			hostMap[host] = addresses
		}
	}

	return hostMap, nil
}

func printIPAddresses(hosts map[string][]string, output io.Writer) error {
	for host, addresses := range hosts {
		for _, address := range addresses {
			if _, err := fmt.Fprintf(output, "%s\t%s\n", address, host); err != nil {
				return err
			}
		}
	}

	return nil
}
