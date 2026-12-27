package netplay

import "fmt"
import "net"

func StartHost(opts HostOptions) (*Host, error) {

	opts.normalize()
	tcp, err := net.Listen("tcp4", fmt.Sprintf("0.0.0.0:%d", opts.Port))
	if err == nil {

		udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: opts.Port})
		if err != nil {

			tcp.Close()
			return nil, fmt.Errorf("netplay.StartHost: Listen UDP %d: %w", opts.Port, err)

		}
		h := &Host{
			opts:        opts,
			clients:     make(map[int]*hostClient),
			tokenToSlot: make(map[uint32]int),
			nextSlot:    1,
			gameIndex:   make(map[int]int),
			tcp:         tcp,
			udp:         udp,
		}
		h.lobby = LobbyState{
			Protocol:   ProtocolVersion,
			ServerName: opts.ServerName,
			HostName:   opts.HostName,
			Port:       opts.Port,
			MaxPlayers: opts.MaxPlayers,
			Level:      "arena",
			Settings: LobbySettings{
				YorpCount: opts.YorpCount, GargCount: opts.GargCount, ScoreLimit: opts.ScoreLimit,
				TeamMode: opts.TeamMode, AutoBalance: opts.AutoBalance,
			},
			Players: []RosterPlayer{{Slot: 0, Name: opts.HostName, Team: "keen", IsHost: true, Connected: true}},
		}
		h.beacon, err = startBeaconSender(h.beaconInfo)
		if err != nil {

			tcp.Close()
			udp.Close()
			return nil, fmt.Errorf("netplay.StartHost: Start LAN beacon: %w", err)

		}
		go h.acceptLoop()
		go h.udpLoop()
		return h, nil

	} else {
		return nil, fmt.Errorf("netplay.StartHost: Listen TCP %d: %w", opts.Port, err)
	}

}
