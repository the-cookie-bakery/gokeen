package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/presentation/weapon"
import "gokeen/game/session"
import "testing"

func TestSkinnedWeaponMuzzles(t *testing.T) {

	store := loadRigStore(t)
	scales := NewScales(store)
	check := func(kind session.ActorKind, mesh, skeleton, clip, bone string, bind maths.Vec3, scale, offset float32) {

		t.Helper()
		sk, err := store.Skeleton(animations.SkeletonID(skeleton))
		if err != nil {
			t.Fatal(err)
		}
		c, err := store.Clip(animations.ClipID(clip))
		if err != nil {
			t.Fatal(err)
		}
		pose := animations.BuildPose(&sk, animations.Sample(&sk, &c, 0))
		index := animations.BoneIndex(&sk, bone)
		if index < 0 {
			t.Fatalf("missing %s bone", bone)
		}
		local := pose.Skin[index].TransformPoint(bind)
		actor := session.Actor{Kind: kind, Alive: true, Grounded: true, Position: maths.V3(2, 0, -3), Yaw: .7}
		model := maths.M4Translate(actor.Position.Add(maths.V3(0, offset, 0))).
			Mul(maths.M4Rotation(actorVisualRotation(&actor))).
			Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
		muzzle := model.TransformPoint(local)
		eye := actor.Eye()
		if muzzle.Sub(eye).Length() < .35 {
			t.Fatalf("%s muzzle still at head: muzzle=%v eye=%v", kind, muzzle, eye)
		}
		// The barrel must sit forward of the actor and, for the shoulder gun,
		// away from the trigger hand's side rather than at the optic.
		forward := session.AimDirection(actor.Yaw, 0)
		if muzzle.Sub(actor.Position).Dot(forward) < .5 {
			t.Fatalf("%s muzzle not forward of body: %v", kind, muzzle)
		}

	}
	check(session.KindVorticonGrunt, "shared/mesh/enemy/vorticon_grunt",
		"shared/skeleton/enemy/vorticon_grunt", "shared/clip/enemy/vorticon_grunt_aim",
		"weapon_r", vorticonMuzzleBind, scales.VorticonScale, scales.VorticonOffset)
	check(session.KindRobot, "shared/mesh/enemy/robot",
		"shared/skeleton/enemy/robot", "shared/clip/enemy/robot_aim",
		"cannon", robotMuzzleBind, scales.RobotScale, scales.RobotOffset)

	gun, err := store.Mesh("shared/mesh/item/gun")
	if err != nil {
		t.Fatal(err)
	}
	m := weapon.GunMuzzleLocal
	if m.X < gun.Bounds.Min.X || m.X > gun.Bounds.Max.X ||
		m.Y < gun.Bounds.Min.Y || m.Y > gun.Bounds.Max.Y ||
		m.Z < gun.Bounds.Min.Z || m.Z > gun.Bounds.Max.Z {
		t.Fatalf("pistol muzzle %v outside gun mesh bounds %+v", m, gun.Bounds)
	}
	if m.Sub(keenGunGripLocal).Dot(maths.V3(0, 0, -1)) < 1 {
		t.Fatalf("pistol muzzle %v not at barrel tip", m)
	}

}

func TestMuzzleResolverUsesWorldGun(t *testing.T) {

	actor := &session.Actor{ID: 5, Kind: session.KindKeen, Alive: true, Yaw: 0}
	v := &Visual{actor: actor}
	v.gunModel = maths.M4Translate(maths.V3(1, 2, 3))
	v.gunModelValid = true
	r := MuzzleResolver{
		VisualOf: func(id session.ActorID) *Visual {

			if id == actor.ID {
				return v
			}
			return nil

		},
	}
	got, ok := r.Resolve(session.Event{Type: session.EventShot, Actor: 5})
	if ok == false || got != weapon.GunMuzzle(v.gunModel) {
		t.Fatalf("world gun muzzle not used: %v %v", got, ok)
	}
	if model, ok := v.KeenGunModel(); ok == false || model != v.gunModel {
		t.Fatal("first-person overlay does not receive the world gun transform")
	}
	v.actor.Alive = false
	if _, ok := v.KeenGunModel(); ok == true {
		t.Fatal("dead Keen still exposes a first-person gun")
	}
	if _, ok := r.Resolve(session.Event{Type: session.EventShot, Actor: 6}); ok == true {
		t.Fatal("missing visual should fall back")
	}

}
