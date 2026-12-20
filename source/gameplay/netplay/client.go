package netplay

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	maths "gokeen/engine/mathematics"
	"gokeen/gameplay/session"
)

type timedSnapshot struct {
	snap session.Snapshot
	at   time.Time
}

// Client is a remote LAN client. It sends its own input commands over UDP,
// maintains a short snapshot history for remote-actor interpolation, and
// receives gameplay events replicated by the host. Local movement prediction
// lives in the presentation loop using session.Predictor.
type Client struct {
	conn    net.Conn
	udp     *net.UDPConn
	hostUDP *net.UDPAddr

	mu            sync.Mutex
	slot          int
	sessionIdx    int
	token         uint32
	lobby         LobbyState
	levelJSON     []byte
	started       bool
	seq           uint32
	ackSeq        uint32
	latest        session.Snapshot
	hasSnapshot   bool
	timed         []timedSnapshot
	pendingEvents []session.Event
	closed        bool
	reason        string

	stop     chan struct{}
	stopOnce sync.Once
	discCh   chan struct{}
	discOnce sync.Once
}

func Join(addr, name string) (*Client, error) {
	addr = normalizeAddr(addr)
	conn, err := net.DialTimeout("tcp4", addr, 4*time.Second)
	if err != nil {
		return nil, fmt.Errorf("connect %s: %w", addr, err)
	}
	if tcp, ok := conn.(*net.TCPConn); ok {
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
		return nil, fmt.Errorf("handshake: %w", err)
	}
	var msg controlMessage
	if err := json.Unmarshal(line, &msg); err != nil {
		conn.Close()
		return nil, fmt.Errorf("handshake: %w", err)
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
	hostUDP, err := net.ResolveUDPAddr("udp4", addr)
	if err != nil {
		conn.Close()
		return nil, err
	}
	udp, err := net.DialUDP("udp4", nil, hostUDP)
	if err != nil {
		conn.Close()
		return nil, err
	}
	c := &Client{
		conn: conn, udp: udp, hostUDP: hostUDP,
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
}

func normalizeAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return addr
	}
	return net.JoinHostPort(addr, strconv.Itoa(DefaultPort))
}

func (c *Client) Slot() int        { return c.slot }
func (c *Client) HostAddr() string { return c.hostUDP.String() }

func (c *Client) Lobby() LobbyState {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := c.lobby
	out.Players = append([]RosterPlayer(nil), c.lobby.Players...)
	return out
}

func (c *Client) SessionIndex() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sessionIdx
}

func (c *Client) Started() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.started
}

// LevelDocument returns the level JSON transferred by the host at game start.
func (c *Client) LevelDocument() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.levelJSON) == 0 {
		return nil
	}
	return append([]byte(nil), c.levelJSON...)
}

func (c *Client) recomputeSessionIndexLocked() {
	roster := make([]RosterPlayer, 0, len(c.lobby.Players))
	for _, p := range c.lobby.Players {
		if p.Connected {
			roster = append(roster, p)
		}
	}
	for i := 0; i < len(roster); i++ {
		for j := i + 1; j < len(roster); j++ {
			if roster[j].Slot < roster[i].Slot {
				roster[i], roster[j] = roster[j], roster[i]
			}
		}
	}
	c.sessionIdx = -1
	for i, p := range roster {
		if p.Slot == c.slot {
			c.sessionIdx = i
			break
		}
	}
}

func (c *Client) readLoop(reader *bufio.Reader) {
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			c.markDisconnected("host disconnected")
			return
		}
		var msg controlMessage
		if err := json.Unmarshal(line, &msg); err != nil {
			continue
		}
		switch msg.Type {
		case "lobby":
			if msg.Lobby == nil {
				continue
			}
			c.mu.Lock()
			c.lobby = *msg.Lobby
			c.started = msg.Lobby.Started
			c.recomputeSessionIndexLocked()
			c.mu.Unlock()
		case "start_level":
			if msg.Lobby == nil {
				continue
			}
			c.mu.Lock()
			c.lobby = *msg.Lobby
			c.started = true
			if msg.LevelJSON != "" {
				c.levelJSON = []byte(msg.LevelJSON)
			}
			c.recomputeSessionIndexLocked()
			c.mu.Unlock()
		case "error":
			reason := msg.Message
			if reason == "" {
				reason = "host closed the connection"
			}
			c.markDisconnected(reason)
			return
		}
	}
}

// SendInput stamps the command with the next input sequence number and sends
// it immediately. The client presentation loop calls this once per 120 Hz
// simulation tick so prediction and replay know exactly which commands are
// still unacknowledged.
func (c *Client) SendInput(cmd session.Command) uint32 {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	if !c.started || c.closed {
		c.mu.Unlock()
		return 0
	}
	c.seq++
	seq := c.seq
	token := c.token
	udp := c.udp
	c.mu.Unlock()
	_, _ = udp.Write(EncodeInput(token, seq, cmd))
	return seq
}

// AckSeq is the newest input sequence the host reported as processed in the
// most recent snapshot.
func (c *Client) AckSeq() uint32 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ackSeq
}

func (c *Client) udpLoop() {
	buf := make([]byte, 2048)
	for {
		n, err := c.udp.Read(buf)
		if err != nil {
			return
		}
		token, ack, snap, err := DecodeSnapshot(buf[:n])
		if err != nil || token != c.token {
			continue
		}
		events := snap.Events
		snap.Events = nil
		now := time.Now()
		c.mu.Lock()
		c.ackSeq = ack
		c.latest = snap
		c.hasSnapshot = true
		c.timed = append(c.timed, timedSnapshot{snap: snap, at: now})
		if len(c.timed) > 8 {
			c.timed = append([]timedSnapshot(nil), c.timed[len(c.timed)-8:]...)
		}
		if len(events) > 0 {
			c.pendingEvents = append(c.pendingEvents, events...)
			if len(c.pendingEvents) > 256 {
				c.pendingEvents = append([]session.Event(nil), c.pendingEvents[len(c.pendingEvents)-256:]...)
			}
		}
		c.mu.Unlock()
	}
}

// TakeEvents returns and clears gameplay events received since the last call.
func (c *Client) TakeEvents() []session.Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.pendingEvents) == 0 {
		return nil
	}
	out := append([]session.Event(nil), c.pendingEvents...)
	c.pendingEvents = c.pendingEvents[:0]
	return out
}

func (c *Client) LatestSnapshot() (session.Snapshot, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.latest, c.hasSnapshot
}

// InterpolatedSnapshot returns remote actors sampled renderDelay behind the
// newest snapshot, while keeping the local player's own actor at the latest
// authoritative state. Local movement smoothing/prediction happens in the
// client runtime before rendering.
func (c *Client) InterpolatedSnapshot(renderDelay time.Duration, localIndex int) (session.Snapshot, bool) {
	c.mu.Lock()
	if len(c.timed) == 0 {
		c.mu.Unlock()
		return session.Snapshot{}, false
	}
	hist := append([]timedSnapshot(nil), c.timed...)
	latest := c.latest
	c.mu.Unlock()
	if len(hist) == 1 {
		return overrideLocalActor(latest, latest, localIndex), true
	}
	renderTime := time.Now().Add(-renderDelay)
	var a, b timedSnapshot
	found := false
	if renderTime.Before(hist[0].at) {
		out := hist[0].snap
		out.Score, out.Winner, out.Tick, out.Time = latest.Score, latest.Winner, latest.Tick, latest.Time
		return overrideLocalActor(out, latest, localIndex), true
	}
	if !renderTime.Before(hist[len(hist)-1].at) {
		return overrideLocalActor(latest, latest, localIndex), true
	}
	for i := 0; i+1 < len(hist); i++ {
		if !renderTime.Before(hist[i].at) && renderTime.Before(hist[i+1].at) {
			a, b = hist[i], hist[i+1]
			found = true
			break
		}
	}
	if !found {
		return overrideLocalActor(latest, latest, localIndex), true
	}
	span := b.at.Sub(a.at).Seconds()
	alpha := float32(0)
	if span > 1e-6 {
		alpha = float32(renderTime.Sub(a.at).Seconds() / span)
	}
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}
	out := b.snap
	out.Tick, out.Time, out.Score, out.Winner = latest.Tick, latest.Time, latest.Score, latest.Winner
	out.Events = nil
	out.Actors = make([]session.Actor, len(b.snap.Actors))
	prevByID := make(map[session.ActorID]session.Actor, len(a.snap.Actors))
	for _, actor := range a.snap.Actors {
		prevByID[actor.ID] = actor
	}
	for i, cur := range b.snap.Actors {
		prev, ok := prevByID[cur.ID]
		if !ok || prev.Kind != cur.Kind || prev.Team != cur.Team || prev.Owner != cur.Owner {
			out.Actors[i] = cur
			continue
		}
		mixed := cur
		if prev.Alive && cur.Alive {
			// Do not interpolate across respawn/teleport jumps.
			if prev.Position.Distance(cur.Position) <= 8 {
				mixed.Position = lerpVec(prev.Position, cur.Position, alpha)
			}
			mixed.Velocity = lerpVec(prev.Velocity, cur.Velocity, alpha)
			mixed.Yaw = lerpAngle(prev.Yaw, cur.Yaw, alpha)
			mixed.Pitch = prev.Pitch + (cur.Pitch-prev.Pitch)*alpha
		}
		out.Actors[i] = mixed
	}
	return overrideLocalActor(out, latest, localIndex), true
}

func overrideLocalActor(out, latest session.Snapshot, localIndex int) session.Snapshot {
	var local *session.Actor
	for i := range latest.Actors {
		if latest.Actors[i].Kind == session.KindKeen && latest.Actors[i].Owner == localIndex {
			a := latest.Actors[i]
			local = &a
			break
		}
	}
	if local == nil {
		return out
	}
	for i := range out.Actors {
		if out.Actors[i].ID == local.ID {
			out.Actors[i] = *local
			return out
		}
	}
	// The local actor was not present in the older snapshot (first snapshot
	// after join): append it from the latest state.
	out.Actors = append(out.Actors, *local)
	return out
}

func lerpVec(a, b maths.Vec3, t float32) maths.Vec3 {
	return a.Add(b.Sub(a).Scale(t))
}

func lerpAngle(a, b, t float32) float32 {
	diff := b - a
	for diff > maths.Pi {
		diff -= 2 * maths.Pi
	}
	for diff < -maths.Pi {
		diff += 2 * maths.Pi
	}
	return a + diff*t
}

func (c *Client) Disconnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

func (c *Client) DisconnectReason() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.reason == "" && c.closed {
		return "disconnected"
	}
	return c.reason
}

// WaitClosed blocks until the TCP connection to the host ends.
func (c *Client) WaitClosed() <-chan struct{} { return c.discCh }

func (c *Client) markDisconnected(reason string) {
	c.mu.Lock()
	if !c.closed {
		c.closed = true
		if c.reason == "" {
			c.reason = reason
		}
	}
	c.mu.Unlock()
	c.discOnce.Do(func() { close(c.discCh) })
	c.stopOnce.Do(func() {
		close(c.stop)
		_ = c.conn.Close()
		_ = c.udp.Close()
	})
}

func (c *Client) Close() {
	if c == nil {
		return
	}
	c.markDisconnected("left the game")
}
