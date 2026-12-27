package netplay

import "gokeen/game/session"
import "net"
import "sync"

type hostClient struct {
	slot     int
	name     string
	conn     net.Conn
	token    uint32
	writeMu  sync.Mutex
	endpoint *net.UDPAddr
	cmd      session.Command
	seq      uint32
	hasInput bool
}
