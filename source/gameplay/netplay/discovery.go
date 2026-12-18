package netplay

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strings"
	"syscall"
	"time"
)

func setReuse(control bool) func(network, address string, c syscall.RawConn) error {
	return func(network, address string, c syscall.RawConn) error {
		var sockErr error
		err := c.Control(func(fd uintptr) {
			if e := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); e != nil {
				sockErr = e
				return
			}
			// SO_REUSEPORT lets several local clients (and test processes) listen
			// for discovery beacons on the same machine. Constant 15 is the
			// Linux value; this project is Linux-first.
			_ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, 15, 1)
			if control {
				if e := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1); e != nil {
					sockErr = e
				}
			}
		})
		if err != nil {
			return err
		}
		return sockErr
	}
}

type beaconSender struct {
	conn *net.UDPConn
	stop chan struct{}
	done chan struct{}
}

func startBeaconSender(beacon func() DiscoveryBeacon) (*beaconSender, error) {
	lc := net.ListenConfig{Control: setReuse(true)}
	pc, err := lc.ListenPacket(context.Background(), "udp4", ":0")
	if err != nil {
		return nil, err
	}
	conn, ok := pc.(*net.UDPConn)
	if !ok {
		pc.Close()
		return nil, fmt.Errorf("discovery socket is not UDP")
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

// Discover listens for LAN beacons for the given duration and returns unique
// sessions keyed by host UDP address.
func Discover(ctx context.Context, duration time.Duration) ([]DiscoveryInfo, error) {
	lc := net.ListenConfig{Control: setReuse(false)}
	pc, err := lc.ListenPacket(ctx, "udp4", fmt.Sprintf(":%d", DiscoveryPort))
	if err != nil {
		return nil, err
	}
	conn, ok := pc.(*net.UDPConn)
	if !ok {
		pc.Close()
		return nil, fmt.Errorf("discovery socket is not UDP")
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
		pollDeadline := deadline
		if pollDeadline.After(now.Add(100 * time.Millisecond)) {
			pollDeadline = now.Add(100 * time.Millisecond)
		}
		if !pollDeadline.After(now) {
			break
		}
		_ = conn.SetReadDeadline(pollDeadline)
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
		if prev, ok := found[key]; ok {
			if (prev.Addr == "" || strings.HasPrefix(prev.Addr, "127.")) && !strings.HasPrefix(addr, "127.") {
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
		if out[i].ServerName != out[j].ServerName {
			return out[i].ServerName < out[j].ServerName
		}
		return out[i].Addr < out[j].Addr
	})
	return out, nil
}
