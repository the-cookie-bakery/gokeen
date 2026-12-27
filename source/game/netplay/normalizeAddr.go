package netplay

import "net"
import "strconv"
import "strings"

func normalizeAddr(addr string) string {

	addr = strings.TrimSpace(addr)
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return addr
	} else {
		return net.JoinHostPort(addr, strconv.Itoa(DefaultPort))
	}

}
