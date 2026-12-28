package session

import "gokeen/game/components"
import "gokeen/levels"
import "math"
import "testing"

func TestKeenPogoAirSwitch(t *testing.T) {

	const dt = 1.0 / 120
	level := testLevel([]levels.EntitySpec{
		entity("spawn", "keen_spawn", [3]float32{}, 0, levels.SpawnProps{Slot: 1}),
		entity("stick", "pickup", [3]float32{2, 0, 0}, 0, levels.PickupProps{Item: "pogostick"}),
		entity("cells", "pickup", [3]float32{3, 0, 0}, 0, levels.PickupProps{Item: "battery"}),
	})
	level.Rules.PogoAllowed = true
	s, err := NewFromLevel(level, flatWorld(), Config{Players: []PlayerConfig{{Name: "Keen"}}})
	if err != nil {
		t.Fatal(err)
	}
	a := s.ActorByOwner(0)
	step := func(cmd Command) {

		s.SetCommand(0, cmd)
		s.Step(dt)

	}
	step(Command{Special: true})
	if a.SpecialActive || a.PogoEnabled {
		t.Fatal("special available before pickup")
	}
	a.Position.X = 2
	step(Command{})
	if a.PogoEnabled == false || a.SpecialActive || a.Ammo != 0 {
		t.Fatalf("unexpected pickup state: %+v", a)
	}
	a.Position.X = 3
	step(Command{Jump: true})
	normal := a.Position.Y
	for i := 0; i < 150 && a.Grounded == false; i++ {

		step(Command{})
		normal = max(normal, a.Position.Y)

	}
	if a.Ammo != 10 || normal < 1.7 || normal > 1.8 {
		t.Fatalf("ammo=%d normal height=%v", a.Ammo, normal)
	}
	a.SpawnProtection = 0
	mag := a.Magazine
	for i := 0; i < 12; i++ {
		step(Command{Special: true, Fire: true, Jump: i == 0})
	}
	if a.SpecialActive == false || a.Boosted == false || a.Magazine != mag {
		t.Fatal("held Ctrl repeated, boost failed, or gun fired while equipped")
	}
	step(Command{})
	vy := a.Velocity.Y
	step(Command{Special: true, Fire: true})
	if a.SpecialActive || a.Magazine != mag-1 || a.Velocity.Y != vy-a.Profile().Gravity*dt {
		t.Fatal("mid-air draw did not preserve velocity and fire immediately")
	}
	peak := a.Position.Y
	for i := 0; i < 120 && a.Velocity.Y >= -12; i++ {

		step(Command{})
		peak = max(peak, a.Position.Y)

	}
	if math.Abs(float64(peak-3*normal)) > .015 {
		t.Fatalf("boosted height %f, wanted %f", peak, 3*normal)
	}
	vy = a.Velocity.Y
	step(Command{Special: true, Fire: true})
	if a.Velocity.Y != vy-a.Profile().Gravity*dt || a.Magazine != mag-1 {
		t.Fatal("equipping during descent changed velocity or allowed a shot")
	}
	for i := 0; i < 80 && a.Velocity.Y <= 0; i++ {
		step(Command{})
	}
	if a.Health != a.MaxHealth || a.Velocity.Y <= 0 || a.Boosted {
		t.Fatal("expected a safe landing and automatic normal bounce")
	}
	step(Command{Special: true})
	a.Position.Y, a.Velocity.Y = 6, 0
	for i := 0; i < 120 && a.Grounded == false; i++ {
		step(Command{})
	}
	if a.Health >= a.MaxHealth {
		t.Fatal("unprotected drop did not damage Keen")
	}
	a.Alive, a.RespawnTimer = false, dt
	step(Command{})
	if a.Alive == false || a.PogoEnabled == false || a.SpecialActive {
		t.Fatal("respawn should retain ownership without auto-equipping")
	}
	s.Rules.PogoAllowed = false
	if s.applyPickup(a, &components.Pickup{Item: "pogo"}) == true {
		t.Fatal("disabled level accepted pogo")
	}

}
