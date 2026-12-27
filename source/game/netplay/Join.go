package netplay

import "bufio"
import "encoding/json"
import "errors"
import "fmt"
import "net"
import "time"

func Join(addr, name string) (*Client, error) {

	addr = normalizeAddr(addr)
	conn, err := net.DialTimeout("tcp4", addr, 4*time.Second)
	if err == nil {

		if tcp, ok := conn.(*net.TCPConn); ok == true {
			_ = tcp.SetNoDelay(true)
		}
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		if err := writeControl(conn, controlMessage{Type: "hello", Version: ProtocolVersion, Name: cleanName(name)}); err != nil {

			conn.Close()
			return nil, err

		}
		reader := bufio.NewReaderSize(conn, 8192)
		line, err := reader.ReadBytes('\n')
		if err != nil {

			conn.Close()
			return nil, fmt.Errorf("netplay.Join: Handshake: %w", err)

		}
		var msg controlMessage
		if err := json.Unmarshal(line, &msg); err != nil {

			conn.Close()
			return nil, fmt.Errorf("netplay.Join: Handshake: %w", err)

		}
		if msg.Type == "error" {

			conn.Close()
			if msg.Message == "" {
				msg.Message = "connection rejected"
			}
			return nil, errors.New(msg.Message)

		}
		if msg.Type != "welcome" || msg.Lobby == nil {

			conn.Close()
			return nil, errors.New("unexpected handshake response")

		}
		_ = conn.SetDeadline(time.Time{})
		host_udp, err := net.ResolveUDPAddr("udp4", addr)
		if err != nil {

			conn.Close()
			return nil, err

		}
		udp, err := net.DialUDP("udp4", nil, host_udp)
		if err != nil {

			conn.Close()
			return nil, err

		}
		c := &Client{
			conn: conn, udp: udp, hostUDP: host_udp,
			slot: msg.Slot, token: msg.Token, lobby: *msg.Lobby,
			stop: make(chan struct{}), discCh: make(chan struct{}),
		}
		if c.token == 0 {

			_ = conn.Close()
			_ = udp.Close()
			return nil, errors.New("handshake did not include a session token")

		}
		c.recomputeSessionIndexLocked()
		go c.readLoop(reader)
		go c.udpLoop()
		return c, nil

	} else {
		return nil, fmt.Errorf("netplay.Join: Connect %s: %w", addr, err)
	}

}
