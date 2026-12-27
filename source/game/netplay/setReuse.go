package netplay

import "syscall"

func setReuse(is_control bool) func(network, address string, c syscall.RawConn) error {
	return func(network, address string, c syscall.RawConn) error {

		var sock_err error
		err := c.Control(func(fd uintptr) {

			if e := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); e != nil {

				sock_err = e
				return

			}
			// SO_REUSEPORT lets several local clients (and test processes) listen
			// for discovery beacons on the same machine. Constant 15 is the
			// Linux value; this project is Linux-first.
			_ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, 15, 1)
			if is_control == true {
				if e := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1); e != nil {
					sock_err = e
				}
			}

		})
		if err == nil {
			return sock_err
		} else {
			return err
		}

	}
}
