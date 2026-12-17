package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	if hosts, err := readHosts(); err != nil {
		panic(err)
	} else if hostMap, err := lookUpHosts(hosts); err != nil {
		panic(err)
	} else if err := printIPAddresses(hostMap, os.Stdout); err != nil {
		panic(err)
	}
}

func readHosts() ([]string, error) {
	return os.Args[1:], nil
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
