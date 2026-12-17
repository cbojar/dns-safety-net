package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	var args []string = os.Args[1:]
	for _, host := range args {
		if addresses, err := net.LookupHost(host); err != nil {
			panic(err)
		} else {
			for _, address := range addresses {
				fmt.Printf("%s\t%s\n", address, host)
			}
		}
	}
}
