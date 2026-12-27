package menu

import "net"
import "strconv"

func shareAddress(port int) string {

	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {

			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {

				var ip net.IP
				switch v := addr.(type) {

				case *net.IPNet:
					ip = v.IP

				case *net.IPAddr:
					ip = v.IP

				}
				if ip == nil || ip.IsLoopback() || ip.To4() == nil {
					continue
				}
				return net.JoinHostPort(ip.String(), strconv.Itoa(port))

			}

		}
	}
	return net.JoinHostPort("localhost", strconv.Itoa(port))

}
