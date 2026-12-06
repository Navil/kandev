package backendapp

import (
	"net"
	"net/netip"
	"strconv"
)

// officeAPIBaseURL uses a configured loopback literal when possible. This
// keeps local CLI traffic on a listener that actually exists without relying
// on localhost's address-family resolution or using a public bind address.
func officeAPIBaseURL(binds []string, port int) string {
	host := "localhost"
	for _, bind := range binds {
		ip, err := netip.ParseAddr(bind)
		if err == nil && ip.IsLoopback() {
			host = ip.String()
			break
		}
	}
	return "http://" + net.JoinHostPort(host, strconv.Itoa(port)) + "/api/v1"
}
