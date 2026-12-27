package netplay

import "net"

type beaconSender struct {
	conn *net.UDPConn
	stop chan struct{}
	done chan struct{}
}

func (b *beaconSender) Close() {

	if b == nil {
		return
	}
	select {

	case <-b.stop:
	default:
		close(b.stop)

	}
	_ = b.conn.Close()
	<-b.done

}
