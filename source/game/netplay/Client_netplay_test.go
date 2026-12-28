package netplay

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"
import "context"
import "fmt"
import "net"
import "strings"
import "testing"
import "time"

func freePort(t *testing.T) int {

	t.Helper()
	for i := 0; i < 30; i++ {

		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := l.Addr().(*net.TCPAddr).Port
		u, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
		l.Close()
		if err != nil {
			continue
		}
		u.Close()
		return port

	}
	t.Fatal("could not find a free TCP+UDP port")
	return 0

}

func waitFor(t *testing.T, what string, timeout time.Duration, cond func() bool) {

	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) == true {

		if cond() == true {
			return
		}
		time.Sleep(5 * time.Millisecond)

	}
	t.Fatalf("timed out waiting for %s", what)

}

func TestVorticonSnapshot(t *testing.T) {

	point := maths.V3(2, 1, 3)
	dir := maths.V3(0, 0, 1)
	snap := session.Snapshot{
		Actors: []session.Actor{
			{ID: 2, Kind: session.KindVorticonGuard},
			{ID: 3, Kind: session.KindVorticonGrunt},
			{ID: 4, Kind: session.KindVorticonNinja},
			{ID: 5, Kind: session.KindVorticonWoman},
		},
		Events: []session.Event{
			{Type: session.EventVorticonSlash, Actor: 4, Target: 1, Point: point, Direction: dir},
			{Type: session.EventVorticonSpit, Actor: 5, Target: 1, Point: point, Direction: dir, Origin: maths.V3(2, 1, 0)},
			{Type: session.EventBurn, Actor: 5, Target: 1, Point: point},
		},
	}
	data, err := EncodeSnapshot(1, 1, snap)
	if err != nil {
		t.Fatal(err)
	}
	_, _, got, err := DecodeSnapshot(data)
	if err != nil || len(got.Events) != len(snap.Events) || len(got.Actors) != len(snap.Actors) {
		t.Fatalf("snapshot: %v, %v", got, err)
	}
	for i, a := range snap.Actors {
		if got.Actors[i].Kind != a.Kind {
			t.Fatalf("lost actor kind %v", a.Kind)
		}
	}
	for i, ev := range snap.Events {

		e := got.Events[i]
		if e.Type != ev.Type || e.Actor != ev.Actor || e.Target != ev.Target || e.Point != ev.Point || e.Origin != ev.Origin || e.Direction != ev.Direction {
			t.Fatalf("got %+v, want %+v", e, ev)
		}

	}

}

func TestInputAndSnapshotRoundTrip(t *testing.T) {

	cmd := session.Command{Forward: 1, Strafe: -0.5, Yaw: 1.25, Pitch: -0.2, Jump: true, Special: true, Dodge: true, Fire: true, Reload: true, Climb: 1}
	data := EncodeInput(42, 7, cmd)
	token, seq, got, err := DecodeInput(data)
	if err != nil {
		t.Fatal(err)
	}
	if token != 42 || seq != 7 || got != cmd {
		t.Fatalf("input round trip: token=%d seq=%d cmd=%+v", token, seq, got)
	}
	snap := session.Snapshot{
		Tick: 123, Time: 4.5, Score: [3]int{0, 3, 2}, Winner: session.TeamKeen,
		Events: []session.Event{
			{Type: session.EventShot, Actor: 1, Slot: 0, Team: session.TeamKeen, Origin: maths.V3(1, 2, 3), Direction: maths.V3(0, 0, -1), Point: maths.V3(1, 2, -5), Normal: maths.V3(0, 0, 1)},
			{Type: session.EventHit, Actor: 1, Target: 2, Slot: 0, Team: session.TeamKeen, Amount: 68, Headshot: true, Point: maths.V3(1, 2, -5)},
			{Type: session.EventKill, Actor: 1, Target: 2, Slot: 0, Team: session.TeamKeen, Score: 3},
			{Type: session.EventChargeDash, Actor: 9, Target: 1, Team: session.TeamAlien, Direction: maths.V3(1, 0, 0), Point: maths.V3(4, 0, 1)},
			{Type: session.EventYorpVoice, Actor: 5, Team: session.TeamAlien, Amount: 2, Point: maths.V3(4, 0, 1)},
		},
		Actors: []session.Actor{
			{ID: 1, Kind: session.KindKeen, Team: session.TeamKeen, Owner: 0, Alive: true, Health: 80, MaxHealth: 100,
				Effect:        session.ActorEffect{Kind: session.EffectFrozen, Age: 2.75, Cracks: 3},
				SpecialActive: true, SpecialHeld: true, PogoEnabled: true, Boosted: true, BounceTime: .04, BoostBuffer: .07, AlertTimer: .37, Ammo: 10,
				Dodge:    session.DodgeState{Remaining: .15, Cooldown: .95, Held: true, Travel: maths.V3(-1, 0, 0), Direction: session.DodgeLeft},
				Position: maths.V3(1, 2, 3), Velocity: maths.V3(0.5, 0, -1), Yaw: 0.7, Pitch: -0.1, Grounded: true, Magazine: 17, Reloading: true, ReloadTimer: 0.4, Focus: 2},
			{ID: 2, Kind: session.KindGarg, Team: session.TeamAlien, Owner: -1, Alive: false, Health: 0, MaxHealth: 150,
				Position: maths.V3(-4, 0, 5), Charge: session.ChargeRecover, ChargeTimer: 0.5, RespawnTimer: 2.2},
		},
		Elevators: []session.ElevatorView{{
			ID: "lift", Point: maths.V3(3, 2, 1), Size: maths.V3(2, 1, 2),
			Velocity: maths.V3(0, 1.5, 0), State: 1,
		}},
		Objectives: []string{"first_objective", "boss_down"},
		Variables:  []session.ScriptVariableView{{Entity: "director", Name: "phase", Value: 2}},
		Tags:       []session.ScriptTagView{{Entity: "director", Tag: "enraged"}},
		Timers:     []session.ScriptTimerView{{Entity: "director", ID: "boss_phase", Event: "boss_warning", Remaining: 0.75, Repeat: 0.5, ArgsJSON: []byte(`{"phase":2}`)}},
		Spawned:    []session.SpawnedEntityView{{SourceID: "script_spawn", Prefab: "pickup", Transform: maths.Transform{Position: maths.V3(8, 1, 2), Rotation: maths.QIdentity(), Scale: maths.V3(1, 1, 1)}, Properties: []byte(`{"item":"soda"}`)}},
	}
	snap.Events = append(snap.Events, session.Event{
		Type: session.EventTeleport, Actor: 1, Slot: 0, Team: session.TeamKeen,
		Point: maths.V3(8, 0, 2), Direction: maths.V3(1, 0, 0),
	})
	snap.Events = append(snap.Events, session.Event{
		Type: session.EventObjectiveComplete, Score: 1,
	})
	snap.Events = append(snap.Events, session.Event{Type: session.EventScript, Name: "boss_phase_changed"})
	encoded, err := EncodeSnapshot(99, 77, snap)
	if err != nil {
		t.Fatal(err)
	}
	token, ack, decoded, err := DecodeSnapshot(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if token != 99 || ack != 77 || decoded.Tick != snap.Tick || decoded.Score != snap.Score || decoded.Winner != snap.Winner || len(decoded.Actors) != 2 {
		t.Fatalf("snapshot header mismatch: token=%d ack=%d %+v", token, ack, decoded)
	}
	player := decoded.Actors[0]
	if player.Dodge != snap.Actors[0].Dodge {
		t.Fatalf("dodge state lost: %+v", player.Dodge)
	}
	if player.SpecialActive == false || player.SpecialHeld == false || player.PogoEnabled == false || player.Boosted == false || player.BounceTime != .04 || player.BoostBuffer != .07 || player.AlertTimer != .37 || player.Ammo != 10 {
		t.Fatalf("special state lost: %+v", player)
	}
	if len(decoded.Events) != 8 {
		t.Fatalf("events: %+v", decoded.Events)
	}
	if len(decoded.Elevators) != 1 || decoded.Elevators[0].Point != maths.V3(3, 2, 1) || decoded.Elevators[0].Velocity != maths.V3(0, 1.5, 0) || decoded.Elevators[0].State != 1 {
		t.Fatalf("elevator snapshot mismatch: %+v", decoded.Elevators)
	}
	if len(decoded.Objectives) != 2 || decoded.Objectives[1] != "boss_down" || len(decoded.Variables) != 1 || decoded.Variables[0].Value != 2 || len(decoded.Tags) != 1 || decoded.Tags[0].Tag != "enraged" {
		t.Fatalf("script state mismatch: objectives=%v vars=%v tags=%v", decoded.Objectives, decoded.Variables, decoded.Tags)
	}
	if len(decoded.Timers) != 1 || decoded.Timers[0].Event != "boss_warning" || string(decoded.Timers[0].ArgsJSON) != `{"phase":2}` {
		t.Fatalf("timer state mismatch: %+v", decoded.Timers)
	}
	if len(decoded.Spawned) != 1 || decoded.Spawned[0].Prefab != "pickup" || string(decoded.Spawned[0].Properties) != `{"item":"soda"}` {
		t.Fatalf("spawned entity mismatch: %+v", decoded.Spawned)
	}
	if tp := decoded.Events[5]; tp.Type != session.EventTeleport || tp.Point != maths.V3(8, 0, 2) || tp.Direction != maths.V3(1, 0, 0) {
		t.Fatalf("teleport event mismatch: %+v", tp)
	}
	if obj := decoded.Events[6]; obj.Type != session.EventObjectiveComplete || obj.Score != 1 {
		t.Fatalf("objective event mismatch: %+v", obj)
	}
	if script_ev := decoded.Events[7]; script_ev.Type != session.EventScript || script_ev.Name != "boss_phase_changed" {
		t.Fatalf("script event mismatch: %+v", script_ev)
	}
	ev0 := decoded.Events[0]
	if ev0.Type != session.EventShot || ev0.Origin != maths.V3(1, 2, 3) || ev0.Direction != maths.V3(0, 0, -1) || ev0.Point != maths.V3(1, 2, -5) || ev0.Normal != maths.V3(0, 0, 1) {
		t.Fatalf("shot event mismatch: %+v", ev0)
	}
	if decoded.Events[3].Type != session.EventChargeDash || decoded.Events[4].Type != session.EventYorpVoice {
		t.Fatalf("new event types lost: %+v", decoded.Events[3:])
	}
	if decoded.Events[3].Point != maths.V3(4, 0, 1) || decoded.Events[3].Direction != maths.V3(1, 0, 0) {
		t.Fatalf("charge dash vectors lost: %+v", decoded.Events[3])
	}
	ev1 := decoded.Events[1]
	if ev1.Type != session.EventHit || ev1.Target != 2 || ev1.Amount != 68 || ev1.Headshot == false {
		t.Fatalf("hit event mismatch: %+v", ev1)
	}
	if decoded.Events[2].Type != session.EventKill || decoded.Events[2].Score != 3 {
		t.Fatalf("kill event mismatch: %+v", decoded.Events[2])
	}
	a, b := snap.Actors[0], decoded.Actors[0]
	if a.Effect != b.Effect {
		t.Fatalf("lost ice state: %+v", b.Effect)
	}
	if a.ID != b.ID || a.Kind != b.Kind || a.Team != b.Team || a.Owner != b.Owner || a.Health != b.Health || a.Position != b.Position || a.Velocity != b.Velocity || a.Yaw != b.Yaw || a.Grounded != b.Grounded || a.Magazine != b.Magazine || a.Reloading == false || a.ReloadTimer != b.ReloadTimer || a.Focus != b.Focus {
		t.Fatalf("actor mismatch:\n got %+v\nwant %+v", b, a)
	}
	g := decoded.Actors[1]
	if g.Owner != -1 || g.Alive || g.Kind != session.KindGarg || g.Charge != session.ChargeRecover || g.RespawnTimer != 2.2 {
		t.Fatalf("garg mismatch: %+v", g)
	}

}

func TestHostTwoClientsLobbyAndSnapshots(t *testing.T) {

	port := freePort(t)
	host, err := StartHost(HostOptions{
		ServerName: "Test Arena", HostName: "Host", Port: port, MaxPlayers: 3,
		YorpCount: 0, GargCount: 0, ScoreLimit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	c1, err := Join(addr, "Alice")
	if err != nil {
		t.Fatal(err)
	}
	defer c1.Close()
	c2, err := Join(addr, "Bob")
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	waitFor(t, "lobby roster", 2*time.Second, func() bool {
		return len(c1.Lobby().Players) == 3 && len(c2.Lobby().Players) == 3 && len(host.Lobby().Players) == 3
	})
	if c1.Lobby().Players[0].IsHost == false || c1.Lobby().Players[0].Name != "Host" {
		t.Fatalf("host not first in roster: %+v", c1.Lobby().Players)
	}
	if c1.Slot() == c2.Slot() {
		t.Fatalf("clients share slot %d", c1.Slot())
	}
	// A third client must be rejected because MaxPlayers is 3 (host + 2).
	if c3, err := Join(addr, "Cara"); err == nil {

		c3.Close()
		t.Fatal("expected full-server rejection")

	}

	players, err := host.StartGame("arena")
	if err != nil {
		t.Fatal(err)
	}
	if len(players) != 3 || players[0].Name != "Host" || players[1].Name != "Alice" || players[2].Name != "Bob" {
		t.Fatalf("players: %+v", players)
	}
	waitFor(t, "clients started", 2*time.Second, func() bool { return c1.Started() && c2.Started() })
	if doc := string(c1.LevelDocument()); len(doc) == 0 || strings.Contains(doc, `"id": "arena"`) == false {
		t.Fatalf("client did not receive host level document: %q", doc)
	}
	if c1.SessionIndex() != 1 || c2.SessionIndex() != 2 {
		t.Fatalf("session indices: alice=%d bob=%d", c1.SessionIndex(), c2.SessionIndex())
	}
	if host.SessionIndexBySlot(c1.Slot()) != 1 || host.SessionIndexBySlot(c2.Slot()) != 2 {
		t.Fatalf("host index map wrong: %+v", host.gameIndex)
	}

	sim, err := session.New(session.Config{Players: players}, nil, levels.Rules{}, maths.V3(0, 0.05, 0), nil)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	lastSend := time.Time{}
	for time.Now().Before(deadline) == true {

		if time.Since(lastSend) >= 8*time.Millisecond {

			c1.SendInput(session.Command{Yaw: 0.5, Forward: 1})
			c2.SendInput(session.Command{Yaw: -0.5, Strafe: 1})
			lastSend = time.Now()

		}
		host.ApplyRemoteInputs(sim)
		sim.Step(1.0 / 120.0)
		host.BroadcastSnapshot(sim, []session.Event{{Type: session.EventReloadStart, Actor: 1, Slot: 0}})
		s1, ok1 := c1.LatestSnapshot()
		s2, ok2 := c2.LatestSnapshot()
		if ok1 && ok2 && s1.Tick > 5 && s2.Tick > 5 && c1.AckSeq() > 0 && c2.AckSeq() > 0 {

			a1 := findOwner(s1, 1)
			a2 := findOwner(s2, 2)
			if a1 == nil || a2 == nil {
				t.Fatalf("missing owned actors: %+v / %+v", s1.Actors, s2.Actors)
			}
			if a1.Yaw == 0.5 && a2.Yaw == -0.5 {

				if evs := c1.TakeEvents(); len(evs) == 0 || evs[0].Type != session.EventReloadStart {
					t.Fatalf("client never received gameplay events: %+v", evs)
				}
				return

			}

		}
		time.Sleep(2 * time.Millisecond)

	}
	t.Fatal("clients never received snapshots reflecting their inputs")

}

func TestClientInterpolatesRemoteActorsAndKeepsLocalLatest(t *testing.T) {

	now := time.Now()
	makeSnap := func(tick uint64, remoteX, localX float32) session.Snapshot {
		return session.Snapshot{
			Tick: tick, Time: float32(tick) / 120,
			Actors: []session.Actor{
				{ID: 1, Kind: session.KindKeen, Team: session.TeamKeen, Owner: 0, Alive: true, Position: maths.V3(0, 0.05, 0)},
				{ID: 2, Kind: session.KindKeen, Team: session.TeamKeen, Owner: 1, Alive: true, Position: maths.V3(localX, 0.05, 0)},
				{ID: 3, Kind: session.KindYorp, Team: session.TeamAlien, Owner: -1, Alive: true, Position: maths.V3(remoteX, 0.05, 0), Yaw: 0},
			},
		}
	}
	c := &Client{}
	a := makeSnap(1, 0, 0)
	b := makeSnap(2, 4, 4)
	b.Actors[2].Yaw = 1
	c.timed = []timedSnapshot{{snap: a, at: now.Add(-100 * time.Millisecond)}, {snap: b, at: now}}
	c.latest = b
	c.hasSnapshot = true
	// renderTime ~= now-50ms => alpha ~= 0.5 between the two snapshots.
	out, ok := c.InterpolatedSnapshot(50*time.Millisecond, 1)
	if ok == false || len(out.Actors) != 3 {
		t.Fatalf("interpolation failed: ok=%v actors=%d", ok, len(out.Actors))
	}
	remote := out.Actors[2]
	if remote.Position.X < 1.0 || remote.Position.X > 3.0 {
		t.Fatalf("remote actor was not interpolated: x=%v", remote.Position.X)
	}
	if remote.Yaw < 0.35 || remote.Yaw > 0.65 {
		t.Fatalf("remote yaw was not interpolated: yaw=%v", remote.Yaw)
	}
	local := findOwner(out, 1)
	if local == nil || local.Position.X != 4 {
		t.Fatalf("local actor should use latest snapshot, got %+v", local)
	}
	if out.Tick != b.Tick {
		t.Fatalf("snapshot header tick = %d, want %d", out.Tick, b.Tick)
	}

}

func TestDiscoveryFindsLocalHost(t *testing.T) {

	port := freePort(t)
	host, err := StartHost(HostOptions{
		ServerName: "Discovery Test Arena", HostName: "Probe", Port: port, MaxPlayers: 4,
		YorpCount: 1, GargCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	found, err := Discover(ctx, 1200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	matched := 0
	for _, info := range found {
		if info.ServerName == "Discovery Test Arena" && info.HostName == "Probe" && info.Port == port {
			matched++
		}
	}
	if matched != 1 {
		t.Fatalf("expected exactly one deduplicated beacon for the test host, got %d in %+v", matched, found)
	}

}

func findOwner(s session.Snapshot, owner int) *session.Actor {

	for i := range s.Actors {
		if s.Actors[i].Kind == session.KindKeen && s.Actors[i].Owner == owner {
			return &s.Actors[i]
		}
	}
	return nil

}

func TestHostPvPTeamAssignmentAndAutoBalance(t *testing.T) {

	port := freePort(t)
	host, err := StartHost(HostOptions{
		HostName: "Host", Port: port, MaxPlayers: 4, TeamMode: "pvp", AutoBalance: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	c1, err := Join(addr, "Alice")
	if err != nil {
		t.Fatal(err)
	}
	defer c1.Close()
	c2, err := Join(addr, "Bob")
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	waitFor(t, "teams assigned", 2*time.Second, func() bool {

		lobby := host.Lobby()
		return len(lobby.Players) == 3 && lobby.Players[2].Team != ""

	})
	lobby := host.Lobby()
	teams := map[string]string{}
	for _, player := range lobby.Players {
		teams[player.Name] = player.Team
	}
	if teams["Host"] != "keen" || teams["Alice"] != "alien" || teams["Bob"] != "keen" {
		t.Fatalf("auto-balanced teams = %+v", teams)
	}
	players, err := host.StartGame("arena")
	if err != nil {
		t.Fatal(err)
	}
	if players[0].Team != session.TeamKeen || players[1].Team != session.TeamAlien || players[2].Team != session.TeamKeen {
		t.Fatalf("session teams = %+v", players)
	}

}

func TestHostManualTeamAssignment(t *testing.T) {

	port := freePort(t)
	host, err := StartHost(HostOptions{HostName: "Host", Port: port, MaxPlayers: 2, TeamMode: "pvp"})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	if err := host.SetPlayerTeam(0, "alien"); err != nil {
		t.Fatal(err)
	}
	players, err := host.StartGame("arena")
	if err != nil {
		t.Fatal(err)
	}
	if players[0].Team != session.TeamAlien {
		t.Fatalf("manual team not applied: %+v", players)
	}

}

func TestHostClientDisconnectSmoke(t *testing.T) {

	port := freePort(t)
	host, err := StartHost(HostOptions{HostName: "Host", Port: port, MaxPlayers: 2})
	if err != nil {

		t.Fatal(err)
	}
	defer host.Close()
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	client, err := Join(addr, "Guest")
	if err != nil {

		t.Fatal(err)
	}
	waitFor(t, "guest joins roster", 2*time.Second, func() bool {
		return host.Lobby().HumanCount() == 2
	})
	client.Close()
	waitFor(t, "guest removed from roster", 2*time.Second, func() bool {
		return host.Lobby().HumanCount() == 1
	})

}
