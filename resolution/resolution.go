package resolution

import (
	"iter"
	"slices"
)

type Resolutions []*Resolution

func (resolutions Resolutions) Values() iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, host := range resolutions {
			for address := range host.Addresses() {
				if !yield(host.Host(), address) {
					return
				}
			}
		}
	}
}

type Resolution struct {
	host      string
	addresses []string
}

func NewResolution(host string, addresses []string) *Resolution {
	return &Resolution{host: host, addresses: addresses}
}

func (resolution *Resolution) Host() string {
	return resolution.host
}

func (resolution *Resolution) Addresses() iter.Seq[string] {
	return slices.Values(resolution.addresses)
}
