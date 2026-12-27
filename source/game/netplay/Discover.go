package netplay

import "context"
import "encoding/json"
import "fmt"
import "net"
import "sort"
import "strings"
import "time"

// Discover listens for LAN beacons for the given duration and returns unique
// sessions keyed by host UDP address.
func Discover(ctx context.Context, duration time.Duration) ([]DiscoveryInfo, error) {

	lc := net.ListenConfig{Control: setReuse(false)}
	pc, err := lc.ListenPacket(ctx, "udp4", fmt.Sprintf(":%d", DiscoveryPort))
	if err == nil {

		conn, ok := pc.(*net.UDPConn)
		if ok == false {

			pc.Close()
			return nil, fmt.Errorf("netplay.Discover: Discovery socket is not UDP")

		}
		defer conn.Close()
		deadline := time.Now().Add(duration)
		found := make(map[string]DiscoveryInfo)
		buf := make([]byte, 2048)
		for {

			now := time.Now()
			if ctx.Err() != nil {
				break
			}
			poll_deadline := deadline
			if poll_deadline.After(now.Add(100*time.Millisecond)) == true {
				poll_deadline = now.Add(100 * time.Millisecond)
			}
			if poll_deadline.After(now) == false {
				break
			}
			_ = conn.SetReadDeadline(poll_deadline)
			n, src, err := conn.ReadFromUDP(buf)
			if err != nil {

				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					continue
				}
				break

			}
			var beacon DiscoveryBeacon
			if err := json.Unmarshal(buf[:n], &beacon); err != nil {
				continue
			}
			if beacon.Protocol != ProtocolVersion || beacon.Port <= 0 {
				continue
			}
			addr := net.JoinHostPort(src.IP.String(), fmt.Sprintf("%d", beacon.Port))
			// The host sends the same beacon to the LAN broadcast address and to
			// loopback so local clients can find it. Collapse those into one row,
			// preferring the non-loopback address.
			key := fmt.Sprintf("%s|%s|%d", beacon.ServerName, beacon.HostName, beacon.Port)
			if prev, ok := found[key]; ok == true {

				if (prev.Addr == "" || strings.HasPrefix(prev.Addr, "127.")) && strings.HasPrefix(addr, "127.") == false {
					found[key] = DiscoveryInfo{Addr: addr, DiscoveryBeacon: beacon}
				}
				continue

			}
			found[key] = DiscoveryInfo{Addr: addr, DiscoveryBeacon: beacon}

		}
		out := make([]DiscoveryInfo, 0, len(found))
		for _, info := range found {
			out = append(out, info)
		}
		sort.Slice(out, func(i, j int) bool {

			if out[i].ServerName == out[j].ServerName {
				return out[i].Addr < out[j].Addr
			} else {
				return out[i].ServerName < out[j].ServerName
			}

		})
		return out, nil

	} else {
		return nil, err
	}

}
