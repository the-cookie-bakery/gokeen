package arena

import "gokeen/assets"
import "gokeen/engine/animations"
import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"
import "math"
import "testing"

func TestGargMouthOpensForFocusedChargeAndClosesInRecovery(t *testing.T) {

	a := &session.Actor{ID: 1, Kind: session.KindGarg, Position: maths.V3(0, 0, 0), Velocity: maths.V3(0, 0, -5), Focus: 2, Charge: session.ChargeNone}
	target := &session.Actor{ID: 2, Kind: session.KindKeen, Alive: true, Position: maths.V3(0, 0, -5)}
	lookup := func(id session.ActorID) *session.Actor {

		if id == target.ID {
			return target
		}
		return nil

	}
	v := &Visual{actor: a}
	approach := v.gargMouthTarget(a, lookup)
	if approach <= 0.05 || approach >= 0.5 {
		t.Fatalf("focused approach mouth open = %v, want partial snarl", approach)
	}
	target.Position = maths.V3(0, 0, -20)
	if got := v.gargMouthTarget(a, lookup); got != 0 {
		t.Fatalf("distant target mouth open = %v, want 0", got)
	}
	target.Position = maths.V3(0, 0, -6)
	a.Charge = session.ChargeWindup
	if got := v.gargMouthTarget(a, lookup); got < 0.62 {
		t.Fatalf("windup mouth open = %v, want wide warning gape", got)
	}
	a.Charge = session.ChargeDashing
	if got := v.gargMouthTarget(a, lookup); got != 1 {
		t.Fatalf("dash mouth open = %v, want 1", got)
	}
	a.Charge = session.ChargeRecover
	if got := v.gargMouthTarget(a, lookup); got != 0 {
		t.Fatalf("recover mouth open = %v, want 0", got)
	}

}

func TestEveryEnemyHitStartsZap(t *testing.T) {

	for _, kind := range []session.ActorKind{session.KindYorp, session.KindGarg, session.KindVorticon} {

		v := &Visual{actor: &session.Actor{ID: 7, Kind: kind}}
		v.handleEvent(session.Event{Type: session.EventHit, Tick: 42, Actor: 3, Target: 7, Point: maths.V3(0, 1, 0)}, 1)
		if v.zapTTL <= 0 || v.zapSeedSet == false {
			t.Fatalf("%s hit did not start zap state", kind)
		}

	}
	keen := &Visual{actor: &session.Actor{ID: 1, Kind: session.KindKeen}}
	keen.handleEvent(session.Event{Type: session.EventHit, Tick: 1, Actor: 2, Target: 1}, 1)
	if keen.zapTTL > 0 {
		t.Fatal("Keen should not get the enemy electrocution reaction")
	}

}

func TestEnemyDeathSeedAndGravityFall(t *testing.T) {

	store := loadRigStore(t)
	sk, err := store.Skeleton("shared/skeleton/enemy/garg")
	if err != nil {
		t.Fatal(err)
	}
	mk := func(seed uint64, dir maths.Vec3) *Visual {

		a := &session.Actor{ID: 9, Kind: session.KindGarg, Position: maths.V3(0, 0, 0)}
		v := &Visual{actor: a, rigSkeleton: &sk, hitDir: dir, zapSeed: seed, zapSeedSet: true, zapTTL: 0.2, zapPhase: 0.05}
		// Touch the state used by the death/convulsion helpers.
		local := make([]maths.Transform, len(sk.Bones))
		for i, b := range sk.Bones {
			local[i] = b.Local
		}
		v.applyZapConvulsion(local)
		for _, tr := range local {
			if math.IsNaN(float64(tr.Rotation.W)) || math.IsInf(float64(tr.Rotation.W), 0) {
				t.Fatal("zap convulsion produced non-finite pose")
			}
		}
		v.beginEnemyDeath()
		return v

	}
	a := mk(11, maths.V3(0, 0, 1))
	b := mk(99991, maths.V3(0, 0, 1))
	if a.deathAxis.Length() < 0.99 || a.deathAxis.Length() > 1.01 {
		t.Fatalf("death axis not normalized: %v", a.deathAxis)
	}
	if a.deathFallDur < 0.5 || a.deathFallDur > 0.75 || a.deathStagger < 0.2 {
		t.Fatalf("unexpected death timing stagger=%v fall=%v", a.deathStagger, a.deathFallDur)
	}
	if a.deathAxis.Dot(b.deathAxis) > 0.9999 && a.deathFallDur == b.deathFallDur {
		t.Fatal("seeded death variation produced identical falls")
	}

}

func TestZapArcsSpawnLightningGeometry(t *testing.T) {

	sys := fx.NewSystem(1)
	ev := session.Event{Type: session.EventHit, Tick: 12, Actor: 2, Target: 3, Point: maths.V3(0, 1.2, 0)}
	spawnZapArcs(sys, ev, session.KindGarg)
	sys.Update(1.0 / 60.0)
	sys.Build(maths.V3(0, 1.5, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Additive) == 0 {
		t.Fatal("zap arcs produced no additive geometry")
	}
	if len(sys.ActiveLights()) == 0 {
		t.Fatal("zap arcs produced no blue light pulse")
	}

}

func TestBlendAssetsLoadNewEnemyContent(t *testing.T) {

	store := loadRigStore(t)
	// Compile-time/runtime sanity that the reworked clips and skeletons exist.
	for _, state := range levels.AssetAnimationStates("keen") {
		clip := animations.ClipID("shared/clip/character/keen_" + state)
		if _, err := store.Clip(clip); err != nil {
			t.Fatalf("missing animation %s: %v", clip, err)
		}
	}
	for _, kind := range []string{"yorp", "garg", "robot", "vorticon_guard", "vorticon_grunt", "vorticon_ninja", "vorticon_woman"} {
		id := assets.MeshID("shared/mesh/enemy/" + kind)
		if _, err := store.Mesh(id); err != nil {
			t.Fatalf("missing mesh %s: %v", id, err)
		}
		for _, state := range levels.AssetAnimationStates(kind) {
			clip := animations.ClipID("shared/clip/enemy/" + kind + "_" + state)
			if _, err := store.Clip(clip); err != nil {
				t.Fatalf("missing animation %s: %v", clip, err)
			}
		}
	}

}
