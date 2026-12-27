package netplay

import "context"
import "encoding/json"
import "fmt"
import "net"
import "time"

func startBeaconSender(beacon func() DiscoveryBeacon) (*beaconSender, error) {

	lc := net.ListenConfig{Control: setReuse(true)}
	pc, err := lc.ListenPacket(context.Background(), "udp4", ":0")
	if err == nil {

		conn, ok := pc.(*net.UDPConn)
		if ok == false {

			pc.Close()
			return nil, fmt.Errorf("netplay.StartBeaconSender: Discovery socket is not UDP")

		}
		b := &beaconSender{conn: conn, stop: make(chan struct{}), done: make(chan struct{})}
		broadcast := &net.UDPAddr{IP: net.IPv4bcast, Port: DiscoveryPort}
		loopback := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: DiscoveryPort}
		go func() {

			defer close(b.done)
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			send := func() {

				info := beacon()
				data, err := json.Marshal(info)
				if err != nil {
					return
				}
				_, _ = conn.WriteToUDP(data, broadcast)
				_, _ = conn.WriteToUDP(data, loopback)

			}
			send()
			for {
				select {

				case <-ticker.C:
					send()
				case <-b.stop:
					return

				}
			}

		}()
		return b, nil

	} else {
		return nil, err
	}

}
