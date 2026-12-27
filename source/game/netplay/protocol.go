// Package netplay implements LAN hosting, discovery, lobby/control messages,
// and UDP input/snapshot transport for the authoritative session simulation.
package netplay

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"

	maths "gokeen/engine/mathematics"
	"gokeen/game/session"
)

const (
	ProtocolVersion = 7
	DiscoveryPort   = 27114
	DefaultPort     = 27115
	MaxPlayersLimit = 8
)

var (
	inputMagic    = [4]byte{'G', 'K', 'I', '1'}
	snapshotMagic = [4]byte{'G', 'K', 'S', '1'}
)

type LobbySettings struct {
	YorpCount   int    `json:"yorp_count"`
	GargCount   int    `json:"garg_count"`
	ScoreLimit  int    `json:"score_limit"`
	TeamMode    string `json:"team_mode,omitempty"`
	AutoBalance bool   `json:"auto_balance,omitempty"`
}

type RosterPlayer struct {
	Slot      int    `json:"slot"`
	Name      string `json:"name"`
	Team      string `json:"team,omitempty"`
	IsHost    bool   `json:"is_host,omitempty"`
	Connected bool   `json:"connected"`
}

type LobbyState struct {
	Protocol   int            `json:"protocol"`
	ServerName string         `json:"server_name"`
	HostName   string         `json:"host_name"`
	Port       int            `json:"port"`
	MaxPlayers int            `json:"max_players"`
	Level      string         `json:"level"`
	Players    []RosterPlayer `json:"players"`
	Settings   LobbySettings  `json:"settings"`
	Started    bool           `json:"started"`
}

func (l LobbyState) HumanCount() int {
	n := 0
	for _, p := range l.Players {
		if p.Connected {
			n++
		}
	}
	return n
}

type HostOptions struct {
	ServerName  string
	HostName    string
	Port        int
	MaxPlayers  int
	YorpCount   int
	GargCount   int
	ScoreLimit  int
	TeamMode    string
	AutoBalance bool
}

func (o *HostOptions) normalize() {
	if o.ServerName == "" {
		o.ServerName = o.HostName + "'s Arena"
	}
	if o.HostName == "" {
		o.HostName = "Host"
	}
	if o.Port <= 0 || o.Port > 65535 {
		o.Port = DefaultPort
	}
	if o.MaxPlayers < 1 {
		o.MaxPlayers = 4
	}
	if o.MaxPlayers > MaxPlayersLimit {
		o.MaxPlayers = MaxPlayersLimit
	}
	if o.YorpCount < 0 {
		o.YorpCount = 0
	}
	if o.GargCount < 0 {
		o.GargCount = 0
	}
	if o.ScoreLimit < 0 {
		o.ScoreLimit = 0
	}
	if o.TeamMode != "pvp" {
		o.TeamMode = "coop"
	}
}

type DiscoveryBeacon struct {
	Protocol   int           `json:"protocol"`
	ServerName string        `json:"server_name"`
	HostName   string        `json:"host_name"`
	Port       int           `json:"port"`
	MaxPlayers int           `json:"max_players"`
	Humans     int           `json:"humans"`
	Started    bool          `json:"started"`
	Settings   LobbySettings `json:"settings"`
}

type DiscoveryInfo struct {
	Addr string
	DiscoveryBeacon
}

// TCP control messages are newline-delimited JSON.
type controlMessage struct {
	Type      string      `json:"type"`
	Version   int         `json:"version,omitempty"`
	Name      string      `json:"name,omitempty"`
	Message   string      `json:"message,omitempty"`
	Slot      int         `json:"slot,omitempty"`
	Token     uint32      `json:"token,omitempty"`
	Lobby     *LobbyState `json:"lobby,omitempty"`
	LevelJSON string      `json:"level_json,omitempty"`
}

func jsonUnmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func writeControl(w io.Writer, msg controlMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = w.Write(data)
	return err
}

// EncodeInput packs one command into a fixed 32-byte UDP datagram.
func EncodeInput(token, seq uint32, cmd session.Command) []byte {
	buf := make([]byte, 32)
	copy(buf[0:4], inputMagic[:])
	binary.LittleEndian.PutUint32(buf[4:8], token)
	binary.LittleEndian.PutUint32(buf[8:12], seq)
	binary.LittleEndian.PutUint32(buf[12:16], math.Float32bits(cmd.Forward))
	binary.LittleEndian.PutUint32(buf[16:20], math.Float32bits(cmd.Strafe))
	binary.LittleEndian.PutUint32(buf[20:24], math.Float32bits(cmd.Yaw))
	binary.LittleEndian.PutUint32(buf[24:28], math.Float32bits(cmd.Pitch))
	var flags uint32
	if cmd.Jump {
		flags |= 1
	}
	if cmd.Fire {
		flags |= 2
	}
	if cmd.Reload {
		flags |= 4
	}
	if cmd.Climb > 0 {
		flags |= 8
	} else if cmd.Climb < 0 {
		flags |= 16
	}
	binary.LittleEndian.PutUint32(buf[28:32], flags)
	return buf
}

func DecodeInput(data []byte) (token, seq uint32, cmd session.Command, err error) {
	if len(data) != 32 || !bytes.Equal(data[0:4], inputMagic[:]) {
		return 0, 0, cmd, errors.New("invalid input packet")
	}
	token = binary.LittleEndian.Uint32(data[4:8])
	seq = binary.LittleEndian.Uint32(data[8:12])
	cmd.Forward = math.Float32frombits(binary.LittleEndian.Uint32(data[12:16]))
	cmd.Strafe = math.Float32frombits(binary.LittleEndian.Uint32(data[16:20]))
	cmd.Yaw = math.Float32frombits(binary.LittleEndian.Uint32(data[20:24]))
	cmd.Pitch = math.Float32frombits(binary.LittleEndian.Uint32(data[24:28]))
	flags := binary.LittleEndian.Uint32(data[28:32])
	cmd.Jump = flags&1 != 0
	cmd.Fire = flags&2 != 0
	cmd.Reload = flags&4 != 0
	if flags&8 != 0 {
		cmd.Climb = 1
	} else if flags&16 != 0 {
		cmd.Climb = -1
	}
	if math.IsNaN(float64(cmd.Forward)) || math.IsNaN(float64(cmd.Strafe)) ||
		math.IsNaN(float64(cmd.Yaw)) || math.IsNaN(float64(cmd.Pitch)) {
		return 0, 0, cmd, errors.New("non-finite input")
	}
	return token, seq, cmd, nil
}

var eventTypeCodes = map[session.EventType]uint8{
	session.EventShot:              1,
	session.EventHit:               2,
	session.EventKill:              3,
	session.EventSpawn:             4,
	session.EventRespawn:           5,
	session.EventReloadStart:       6,
	session.EventReloadDone:        7,
	session.EventEmpty:             8,
	session.EventChargeStart:       9,
	session.EventChargeEnd:         10,
	session.EventMatchWon:          11,
	session.EventChargeDash:        12,
	session.EventChargeImpact:      13,
	session.EventYorpVoice:         14,
	session.EventGargVoice:         15,
	session.EventYorpAttack:        16,
	session.EventGargBite:          17,
	session.EventCheckpoint:        18,
	session.EventTeleport:          19,
	session.EventLevelExit:         20,
	session.EventPickup:            21,
	session.EventDoorOpen:          22,
	session.EventSwitch:            23,
	session.EventHazard:            24,
	session.EventShotBeam:          25,
	session.EventObjectiveComplete: 26,
	session.EventScript:            27,
}

var codeEventTypes = func() map[uint8]session.EventType {
	out := make(map[uint8]session.EventType, len(eventTypeCodes))
	for t, c := range eventTypeCodes {
		out[c] = t
	}
	return out
}()

func eventVectorCount(t session.EventType) int {
	switch t {
	case session.EventShot, session.EventShotBeam:
		return 12
	case session.EventYorpAttack:
		return 9
	case session.EventChargeStart, session.EventChargeDash, session.EventChargeImpact, session.EventGargBite, session.EventTeleport:
		return 6
	case session.EventPickup, session.EventDoorOpen, session.EventSwitch, session.EventHazard:
		return 3
	default:
		return 0
	}
}

// EncodeSnapshot packs the full authoritative actor state, the last processed
// input sequence for this client, and recent gameplay events into one compact
// UDP datagram. 11 arena actors plus a few events stay below a typical
// Ethernet MTU.
func EncodeSnapshot(token, ackSeq uint32, snap session.Snapshot) ([]byte, error) {
	buf := &bytes.Buffer{}
	buf.Write(snapshotMagic[:])
	write := func(v any) error { return binary.Write(buf, binary.LittleEndian, v) }
	if err := write(token); err != nil {
		return nil, err
	}
	if err := write(ackSeq); err != nil {
		return nil, err
	}
	if err := write(snap.Tick); err != nil {
		return nil, err
	}
	if err := write(snap.Time); err != nil {
		return nil, err
	}
	for i := 0; i < 3; i++ {
		if err := write(int32(snap.Score[i])); err != nil {
			return nil, err
		}
	}
	if err := write(uint8(snap.Winner)); err != nil {
		return nil, err
	}
	if len(snap.Actors) > 255 {
		return nil, fmt.Errorf("too many actors: %d", len(snap.Actors))
	}
	if err := write(uint16(len(snap.Actors))); err != nil {
		return nil, err
	}
	for _, a := range snap.Actors {
		if err := write(uint32(a.ID)); err != nil {
			return nil, err
		}
		buf.WriteByte(uint8(a.Kind))
		buf.WriteByte(uint8(a.Team))
		if err := write(int16(a.Owner)); err != nil {
			return nil, err
		}
		var flags uint8
		if a.Alive {
			flags |= 1
		}
		if a.Grounded {
			flags |= 2
		}
		if a.Reloading {
			flags |= 4
		}
		if a.ChargeHit {
			flags |= 8
		}
		if a.PogoEnabled {
			flags |= 16
		}
		if a.HasGun {
			flags |= 32
		}
		buf.WriteByte(flags)
		if err := write(int16(a.Health)); err != nil {
			return nil, err
		}
		if err := write(int16(a.MaxHealth)); err != nil {
			return nil, err
		}
		for _, v := range []float32{
			a.Position.X, a.Position.Y, a.Position.Z,
			a.Velocity.X, a.Velocity.Y, a.Velocity.Z,
			a.Yaw, a.Pitch, a.ChargeTimer,
			a.ReloadTimer, a.RespawnTimer, a.SpawnProtection, a.HitFlash,
		} {
			if err := write(v); err != nil {
				return nil, err
			}
		}
		buf.WriteByte(uint8(a.Charge))
		buf.WriteByte(uint8(a.Magazine))
		if err := write(uint32(a.Focus)); err != nil {
			return nil, err
		}
	}
	if len(snap.Elevators) > 255 {
		return nil, fmt.Errorf("too many elevators: %d", len(snap.Elevators))
	}
	if err := write(uint16(len(snap.Elevators))); err != nil {
		return nil, err
	}
	for _, e := range snap.Elevators {
		for _, v := range []float32{
			e.Point.X, e.Point.Y, e.Point.Z,
			e.Velocity.X, e.Velocity.Y, e.Velocity.Z,
			e.Size.X, e.Size.Y, e.Size.Z,
		} {
			if err := write(v); err != nil {
				return nil, err
			}
		}
		buf.WriteByte(e.State)
	}
	if err := encodeScriptState(buf, snap); err != nil {
		return nil, err
	}
	events := snap.Events
	if len(events) > 12 {
		events = events[len(events)-12:]
	}
	if err := write(uint16(len(events))); err != nil {
		return nil, err
	}
	for _, ev := range events {
		code, ok := eventTypeCodes[ev.Type]
		if !ok {
			code = 0
		}
		buf.WriteByte(code)
		if err := write(uint32(ev.Actor)); err != nil {
			return nil, err
		}
		if err := write(uint32(ev.Target)); err != nil {
			return nil, err
		}
		if err := write(int16(ev.Slot)); err != nil {
			return nil, err
		}
		buf.WriteByte(uint8(ev.Team))
		if err := write(int32(ev.Amount)); err != nil {
			return nil, err
		}
		var flags uint8
		if ev.Headshot {
			flags |= 1
		}
		buf.WriteByte(flags)
		if err := write(int32(ev.Score)); err != nil {
			return nil, err
		}
		if ev.Type == session.EventScript {
			if err := encodeSnapshotString(buf, ev.Name); err != nil {
				return nil, err
			}
		}
		vecCount := eventVectorCount(ev.Type)
		if vecCount > 0 {
			all := [12]float32{
				ev.Origin.X, ev.Origin.Y, ev.Origin.Z,
				ev.Direction.X, ev.Direction.Y, ev.Direction.Z,
				ev.Point.X, ev.Point.Y, ev.Point.Z,
				ev.Normal.X, ev.Normal.Y, ev.Normal.Z,
			}
			// Origins only exist for the first three slots; pack compactly per event type.
			var vals []float32
			switch ev.Type {
			case session.EventShot, session.EventShotBeam:
				vals = all[:12]
			case session.EventYorpAttack:
				vals = append(vals, all[0:6]...)
				vals = append(vals, all[6:9]...)
			default:
				vals = append(vals, all[6:9]...)
				vals = append(vals, all[3:6]...)
			}
			for _, v := range vals[:vecCount] {
				if err := write(v); err != nil {
					return nil, err
				}
			}
		}
	}
	return buf.Bytes(), nil
}

func DecodeSnapshot(data []byte) (token, ackSeq uint32, snap session.Snapshot, err error) {
	if len(data) < 45 || !bytes.Equal(data[0:4], snapshotMagic[:]) {
		return 0, 0, snap, errors.New("invalid snapshot packet")
	}
	rd := bytes.NewReader(data[4:])
	read := func(v any) error { return binary.Read(rd, binary.LittleEndian, v) }
	if err := read(&token); err != nil {
		return 0, 0, snap, err
	}
	if err := read(&ackSeq); err != nil {
		return 0, 0, snap, err
	}
	if err := read(&snap.Tick); err != nil {
		return 0, 0, snap, err
	}
	if err := read(&snap.Time); err != nil {
		return 0, 0, snap, err
	}
	for i := 0; i < 3; i++ {
		var v int32
		if err := read(&v); err != nil {
			return 0, 0, snap, err
		}
		snap.Score[i] = int(v)
	}
	var winner uint8
	if err := read(&winner); err != nil {
		return 0, 0, snap, err
	}
	snap.Winner = session.Team(winner)
	var count uint16
	if err := read(&count); err != nil {
		return 0, 0, snap, err
	}
	if count > 255 {
		return 0, 0, snap, errors.New("invalid actor count")
	}
	snap.Actors = make([]session.Actor, 0, count)
	for i := 0; i < int(count); i++ {
		var a session.Actor
		var id uint32
		var owner int16
		var health, maxHealth int16
		var kind, team, flags, charge, magazine uint8
		if err := read(&id); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&kind); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&team); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&owner); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&flags); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&health); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&maxHealth); err != nil {
			return 0, 0, snap, err
		}
		var vals [13]float32
		for j := range vals {
			if err := read(&vals[j]); err != nil {
				return 0, 0, snap, err
			}
		}
		if err := read(&charge); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&magazine); err != nil {
			return 0, 0, snap, err
		}
		var focus uint32
		if err := read(&focus); err != nil {
			return 0, 0, snap, err
		}
		a.Focus = session.ActorID(focus)
		a.ID = session.ActorID(id)
		a.Kind = session.ActorKind(kind)
		a.Team = session.Team(team)
		a.Owner = int(owner)
		a.Alive = flags&1 != 0
		a.Grounded = flags&2 != 0
		a.Reloading = flags&4 != 0
		a.ChargeHit = flags&8 != 0
		a.PogoEnabled = flags&16 != 0
		a.HasGun = flags&32 != 0
		a.Health = int(health)
		a.MaxHealth = int(maxHealth)
		a.Position = maths.V3(vals[0], vals[1], vals[2])
		a.Velocity = maths.V3(vals[3], vals[4], vals[5])
		a.Yaw = vals[6]
		a.Pitch = vals[7]
		a.ChargeTimer = vals[8]
		a.ReloadTimer = vals[9]
		a.RespawnTimer = vals[10]
		a.SpawnProtection = vals[11]
		a.HitFlash = vals[12]
		a.Charge = session.ChargeState(charge)
		a.Magazine = int(magazine)
		if a.Kind == session.KindKeen {
			a.Weapon.ReloadTime = 1.25
			a.Weapon.Magazine = 24
		}
		snap.Actors = append(snap.Actors, a)
	}
	var elevCount uint16
	if err := read(&elevCount); err != nil {
		return 0, 0, snap, err
	}
	if elevCount > 255 {
		return 0, 0, snap, errors.New("invalid elevator count")
	}
	snap.Elevators = make([]session.ElevatorView, 0, elevCount)
	for i := 0; i < int(elevCount); i++ {
		var vals [9]float32
		for j := range vals {
			if err := read(&vals[j]); err != nil {
				return 0, 0, snap, err
			}
		}
		var state uint8
		if err := read(&state); err != nil {
			return 0, 0, snap, err
		}
		snap.Elevators = append(snap.Elevators, session.ElevatorView{
			Point:    maths.V3(vals[0], vals[1], vals[2]),
			Velocity: maths.V3(vals[3], vals[4], vals[5]),
			Size:     maths.V3(vals[6], vals[7], vals[8]),
			State:    state,
		})
	}
	if err := decodeScriptState(rd, &snap); err != nil {
		return 0, 0, snap, err
	}
	var evCount uint16
	if err := read(&evCount); err != nil {
		return 0, 0, snap, err
	}
	if evCount > 64 {
		return 0, 0, snap, errors.New("invalid event count")
	}
	snap.Events = make([]session.Event, 0, evCount)
	for i := 0; i < int(evCount); i++ {
		var code uint8
		var actor, target uint32
		var slot int16
		var team, flags uint8
		var amount, score int32
		if err := read(&code); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&actor); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&target); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&slot); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&team); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&amount); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&flags); err != nil {
			return 0, 0, snap, err
		}
		if err := read(&score); err != nil {
			return 0, 0, snap, err
		}
		ev := session.Event{
			Type: codeEventTypes[code], Actor: session.ActorID(actor), Target: session.ActorID(target),
			Slot: int(slot), Team: session.Team(team), Amount: int(amount), Headshot: flags&1 != 0, Score: int(score),
		}
		if ev.Type == "" {
			continue
		}
		if ev.Type == session.EventScript {
			name, err := decodeSnapshotString(rd)
			if err != nil {
				return 0, 0, snap, err
			}
			ev.Name = name
		}
		vecCount := eventVectorCount(ev.Type)
		if vecCount > 0 {
			var vals [12]float32
			for j := 0; j < vecCount; j++ {
				if err := read(&vals[j]); err != nil {
					return 0, 0, snap, err
				}
			}
			switch ev.Type {
			case session.EventShot, session.EventShotBeam:
				ev.Origin = maths.V3(vals[0], vals[1], vals[2])
				ev.Direction = maths.V3(vals[3], vals[4], vals[5])
				ev.Point = maths.V3(vals[6], vals[7], vals[8])
				ev.Normal = maths.V3(vals[9], vals[10], vals[11])
			case session.EventYorpAttack:
				ev.Origin = maths.V3(vals[0], vals[1], vals[2])
				ev.Direction = maths.V3(vals[3], vals[4], vals[5])
				ev.Point = maths.V3(vals[6], vals[7], vals[8])
			default:
				ev.Point = maths.V3(vals[0], vals[1], vals[2])
				ev.Direction = maths.V3(vals[3], vals[4], vals[5])
			}
		}
		snap.Events = append(snap.Events, ev)
	}
	return token, ackSeq, snap, nil
}
