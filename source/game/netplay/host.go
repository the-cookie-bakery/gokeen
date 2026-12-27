package netplay

import (
	"bufio"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"gokeen/game/session"
	"gokeen/levels"
)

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

// Host is an authoritative listen-server network endpoint. The host process
// runs the simulation locally and exchanges only input/snapshot datagrams with
// remote clients.
type Host struct {
	opts HostOptions

	mu          sync.Mutex
	lobby       LobbyState
	clients     map[int]*hostClient // network slot -> client
	tokenToSlot map[uint32]int
	nextSlot    int
	started     bool
	gameIndex   map[int]int // network slot -> session player index
	gameSlots   []int       // session player index -> network slot
	closed      bool

	tcp    net.Listener
	udp    *net.UDPConn
	beacon *beaconSender
}

func StartHost(opts HostOptions) (*Host, error) {
	opts.normalize()
	tcp, err := net.Listen("tcp4", fmt.Sprintf("0.0.0.0:%d", opts.Port))
	if err != nil {
		return nil, fmt.Errorf("listen TCP %d: %w", opts.Port, err)
	}
	udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: opts.Port})
	if err != nil {
		tcp.Close()
		return nil, fmt.Errorf("listen UDP %d: %w", opts.Port, err)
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
		return nil, fmt.Errorf("start LAN beacon: %w", err)
	}
	go h.acceptLoop()
	go h.udpLoop()
	return h, nil
}

func (h *Host) Port() int { return h.opts.Port }

func (h *Host) beaconInfo() DiscoveryBeacon {
	h.mu.Lock()
	defer h.mu.Unlock()
	return DiscoveryBeacon{
		Protocol: ProtocolVersion, ServerName: h.lobby.ServerName, HostName: h.lobby.HostName,
		Port: h.lobby.Port, MaxPlayers: h.lobby.MaxPlayers, Humans: h.lobby.HumanCount(),
		Started: h.lobby.Started, Settings: h.lobby.Settings,
	}
}

func (h *Host) Lobby() LobbyState {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.lobbyCopyLocked()
}

func (h *Host) lobbyCopyLocked() LobbyState {
	out := h.lobby
	out.Players = append([]RosterPlayer(nil), h.lobby.Players...)
	return out
}

func (h *Host) SetSettings(settings LobbySettings) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.started {
		return errors.New("cannot change settings after the game has started")
	}
	if settings.YorpCount < 0 || settings.GargCount < 0 || settings.ScoreLimit < 0 {
		return errors.New("settings must not be negative")
	}
	if settings.TeamMode != "pvp" {
		settings.TeamMode = "coop"
	}
	h.lobby.Settings = settings
	h.assignTeamsLocked()
	h.broadcastLobbyLocked()
	return nil
}

// SetPlayerTeam manually assigns a lobby player to "keen" or "alien".
func (h *Host) SetPlayerTeam(slot int, team string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.started {
		return errors.New("cannot change teams after the game has started")
	}
	if team != "keen" && team != "alien" {
		return errors.New("team must be keen or alien")
	}
	found := false
	for i := range h.lobby.Players {
		if h.lobby.Players[i].Slot == slot {
			h.lobby.Players[i].Team = team
			found = true
			break
		}
	}
	if found == false {
		return fmt.Errorf("player slot %d not found", slot)
	}
	h.broadcastLobbyLocked()
	return nil
}

// assignTeamsLocked applies lobby team mode and auto-balancing rules.
func (h *Host) assignTeamsLocked() {
	if h.lobby.Settings.TeamMode != "pvp" {
		for i := range h.lobby.Players {
			h.lobby.Players[i].Team = "keen"
		}
		return
	}
	if h.lobby.Settings.AutoBalance == false {
		for i := range h.lobby.Players {
			if h.lobby.Players[i].Team != "alien" {
				h.lobby.Players[i].Team = "keen"
			}
		}
		return
	}
	order := append([]RosterPlayer(nil), h.lobby.Players...)
	sort.Slice(order, func(i, j int) bool { return order[i].Slot < order[j].Slot })
	keen_count, alien_count := 0, 0
	teams := make(map[int]string, len(order))
	for _, p := range order {
		if p.Connected == false {
			teams[p.Slot] = p.Team
			continue
		}
		if keen_count <= alien_count {
			teams[p.Slot] = "keen"
			keen_count++
		} else {
			teams[p.Slot] = "alien"
			alien_count++
		}
	}
	for i := range h.lobby.Players {
		h.lobby.Players[i].Team = teams[h.lobby.Players[i].Slot]
	}
}

// StartGame freezes the roster, marks the lobby as started, and returns the
// session player configuration in session-index order. Index 0 is always the
// host; remote clients are ordered by their network slot. It is kept for
// callers that do not have a level document to transfer (e.g. arena tests).
func (h *Host) StartGame(level string) ([]session.PlayerConfig, error) {
	return h.StartGameLevel(level, nil)
}

// StartGameLevel starts the match and transfers the complete level JSON
// document to every connected client so custom filesystem levels play
// identically on every peer.
func (h *Host) StartGameLevel(level string, levelData []byte) ([]session.PlayerConfig, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, errors.New("host is closed")
	}
	if h.started {
		return nil, errors.New("game already started")
	}
	if level == "" {
		level = "arena"
	}
	roster := make([]RosterPlayer, 0, len(h.lobby.Players))
	for _, p := range h.lobby.Players {
		if p.Connected {
			roster = append(roster, p)
		}
	}
	sort.Slice(roster, func(i, j int) bool { return roster[i].Slot < roster[j].Slot })
	if len(roster) == 0 || roster[0].Slot != 0 {
		return nil, errors.New("host player is missing")
	}
	h.gameSlots = make([]int, len(roster))
	h.gameIndex = make(map[int]int, len(roster))
	players := make([]session.PlayerConfig, len(roster))
	for i, p := range roster {
		h.gameSlots[i] = p.Slot
		h.gameIndex[p.Slot] = i
		team := session.TeamKeen
		if p.Team == "alien" {
			team = session.TeamAlien
		}
		players[i] = session.PlayerConfig{Name: p.Name, Team: team}
	}
	h.started = true
	h.lobby.Started = true
	h.lobby.Level = level
	if levelData == nil {
		// Backwards-compatible fallback for tests/callers without a document.
		if data, err := levels.EmbeddedLevelData(levels.LevelID(level)); err == nil {
			levelData = data
		}
	}
	lobby := h.lobbyCopyLocked()
	msg := controlMessage{Type: "start_level", Lobby: &lobby, LevelJSON: string(levelData)}
	for _, client := range h.clients {
		client.writeMu.Lock()
		_ = client.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		_ = writeControl(client.conn, msg)
		client.writeMu.Unlock()
	}
	return players, nil
}

func (h *Host) SessionIndexForSocketSlot(slot int) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	if idx, ok := h.gameIndex[slot]; ok {
		return idx
	}
	return -1
}

func (h *Host) acceptLoop() {
	for {
		conn, err := h.tcp.Accept()
		if err != nil {
			return
		}
		go h.handleConn(conn)
	}
}

func (h *Host) handleConn(conn net.Conn) {
	reader := bufio.NewReaderSize(conn, 4096)
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	line, err := reader.ReadBytes('\n')
	if err != nil {
		conn.Close()
		return
	}
	var hello controlMessage
	if err := jsonUnmarshal(line, &hello); err != nil || hello.Type != "hello" {
		_ = writeControl(conn, controlMessage{Type: "error", Message: "invalid hello"})
		conn.Close()
		return
	}
	if hello.Version != ProtocolVersion {
		_ = writeControl(conn, controlMessage{Type: "error", Message: "protocol version mismatch"})
		conn.Close()
		return
	}
	name := cleanName(hello.Name)

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		_ = writeControl(conn, controlMessage{Type: "error", Message: "host closed"})
		conn.Close()
		return
	}
	if h.started {
		h.mu.Unlock()
		_ = writeControl(conn, controlMessage{Type: "error", Message: "game already started"})
		conn.Close()
		return
	}
	if len(h.lobby.Players) >= h.opts.MaxPlayers {
		h.mu.Unlock()
		_ = writeControl(conn, controlMessage{Type: "error", Message: "server is full"})
		conn.Close()
		return
	}
	slot := h.nextSlot
	h.nextSlot++
	token := newToken()
	client := &hostClient{slot: slot, name: name, conn: conn, token: token}
	h.clients[slot] = client
	h.tokenToSlot[token] = slot
	h.lobby.Players = append(h.lobby.Players, RosterPlayer{Slot: slot, Name: name, Connected: true})
	h.assignTeamsLocked()
	lobby := h.lobbyCopyLocked()
	h.mu.Unlock()

	_ = conn.SetReadDeadline(time.Time{})
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if err := writeControl(conn, controlMessage{Type: "welcome", Slot: slot, Token: token, Lobby: &lobby}); err != nil {
		h.removeClient(slot, token)
		conn.Close()
		return
	}
	h.mu.Lock()
	h.broadcastLobbyLocked()
	h.mu.Unlock()
	go h.readClientLoop(client, reader)
}

func (h *Host) readClientLoop(client *hostClient, reader *bufio.Reader) {
	defer func() {
		h.removeClient(client.slot, client.token)
		client.conn.Close()
	}()
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return
		}
		var msg controlMessage
		if err := jsonUnmarshal(line, &msg); err != nil {
			continue
		}
		if msg.Type == "leave" {
			return
		}
	}
}

func (h *Host) removeClient(slot int, token uint32) {
	h.mu.Lock()
	defer h.mu.Unlock()
	client, ok := h.clients[slot]
	if !ok || client.token != token {
		return
	}
	delete(h.clients, slot)
	delete(h.tokenToSlot, token)
	if !h.started {
		for i := range h.lobby.Players {
			if h.lobby.Players[i].Slot == slot {
				h.lobby.Players = append(h.lobby.Players[:i], h.lobby.Players[i+1:]...)
				break
			}
		}
	} else {
		for i := range h.lobby.Players {
			if h.lobby.Players[i].Slot == slot {
				h.lobby.Players[i].Connected = false
				break
			}
		}
	}
	if !h.closed {
		h.broadcastLobbyLocked()
	}
}

func (h *Host) broadcastLobbyLocked() {
	lobby := h.lobbyCopyLocked()
	msg := controlMessage{Type: "lobby", Lobby: &lobby}
	for _, client := range h.clients {
		client.writeMu.Lock()
		_ = client.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		_ = writeControl(client.conn, msg)
		client.writeMu.Unlock()
	}
}

func (h *Host) udpLoop() {
	buf := make([]byte, 2048)
	for {
		n, addr, err := h.udp.ReadFromUDP(buf)
		if err != nil {
			return
		}
		token, seq, cmd, err := DecodeInput(buf[:n])
		if err != nil {
			continue
		}
		h.mu.Lock()
		slot, ok := h.tokenToSlot[token]
		if ok {
			if client := h.clients[slot]; client != nil {
				client.cmd = cmd
				client.seq = seq
				client.hasInput = true
				if client.endpoint == nil || client.endpoint.String() != addr.String() {
					copyAddr := *addr
					client.endpoint = &copyAddr
				}
			}
		}
		h.mu.Unlock()
	}
}

// ApplyRemoteInputs copies the latest received command of every connected
// remote client into its session slot. It should be called once per tick
// before session.Step.
func (h *Host) ApplyRemoteInputs(sim *session.Session) {
	if h == nil || sim == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for slot, idx := range h.gameIndex {
		if idx == 0 {
			continue
		}
		client := h.clients[slot]
		if client == nil || !client.hasInput {
			// A disconnected or silent client must not leave its last held
			// movement/fire command active forever.
			sim.SetCommand(idx, session.Command{})
			continue
		}
		sim.SetCommand(idx, client.cmd)
	}
}

// BroadcastSnapshot sends the current authoritative snapshot, the client's
// latest acknowledged input sequence, and recent gameplay events to all remote
// clients whose UDP endpoints have been learned from input packets.
func (h *Host) BroadcastSnapshot(sim *session.Session, events []session.Event) {
	if h == nil || sim == nil {
		return
	}
	snap := sim.Snapshot()
	snap.Events = events
	type target struct {
		addr  *net.UDPAddr
		token uint32
		seq   uint32
	}
	h.mu.Lock()
	targets := make([]target, 0, len(h.clients))
	for slot, client := range h.clients {
		if _, playing := h.gameIndex[slot]; !playing || client.endpoint == nil {
			continue
		}
		addr := *client.endpoint
		targets = append(targets, target{addr: &addr, token: client.token, seq: client.seq})
	}
	h.mu.Unlock()
	for _, t := range targets {
		data, err := EncodeSnapshot(t.token, t.seq, snap)
		if err != nil {
			continue
		}
		_, _ = h.udp.WriteToUDP(data, t.addr)
	}
}

// SessionIndexBySlot returns the session player index for a network slot.
func (h *Host) SessionIndexBySlot(slot int) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.gameIndex[slot]
}

func (h *Host) Close() {
	if h == nil {
		return
	}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	clients := make([]*hostClient, 0, len(h.clients))
	for _, c := range h.clients {
		clients = append(clients, c)
	}
	h.clients = make(map[int]*hostClient)
	h.tokenToSlot = make(map[uint32]int)
	h.mu.Unlock()
	for _, c := range clients {
		_ = writeControl(c.conn, controlMessage{Type: "error", Message: "host closed the session"})
		c.conn.Close()
	}
	_ = h.tcp.Close()
	_ = h.udp.Close()
	if h.beacon != nil {
		h.beacon.Close()
	}
}

func newToken() uint32 {
	var b [4]byte
	if _, err := rand.Read(b[:]); err == nil {
		if v := binary.LittleEndian.Uint32(b[:]); v != 0 {
			return v
		}
	}
	return 0xA5A50001
}

func cleanName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "Player"
	}
	runes := []rune(name)
	if len(runes) > 20 {
		runes = runes[:20]
	}
	return string(runes)
}
