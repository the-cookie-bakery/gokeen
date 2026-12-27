package physics

import maths "gokeen/engine/mathematics"
import "math"
import "testing"

func TestWorld_BodyQueriesAndTriggers(t *testing.T) {

	world := NewWorld(nil)
	box_id := world.AddBody(Body{
		Motion: MotionStatic, Shape: ShapeBox,
		Position: maths.V3(0, 1, 0), HalfExtents: maths.V3(1, 1, 1), Layer: 1,
	})
	trigger_id := world.AddBody(Body{
		Motion: MotionTrigger, Shape: ShapeBox,
		Position: maths.V3(0, 1, 3), HalfExtents: maths.V3(1, 1, 1), Layer: 2,
	})
	hit, ok := world.Raycast(maths.NewRay(maths.V3(-4, 1, 0), maths.V3(1, 0, 0)), 10)
	if ok == false || hit.Distance > 3.01 {
		t.Fatalf("expected box hit, got %+v ok=%v", hit, ok)
	}
	if len(world.OverlapBodies(maths.V3(0, 1, 0), 0.5, 1)) == 0 {
		t.Fatal("expected body overlap")
	}
	capsule := NewCapsule(maths.V3(0, 0, 3), maths.V3(0, 1, 3), 0.5)
	triggers := world.OverlapTriggers(capsule, 2)
	if len(triggers) != 1 || triggers[0] != trigger_id {
		t.Fatalf("triggers = %v, want %d", triggers, trigger_id)
	}
	_ = box_id
	moved, collided := world.MoveCapsule(NewCapsule(maths.V3(-2, 0, 0), maths.V3(-2, 1, 0), 0.5), maths.V3(1, 0, 0))
	if collided == false || moved.A.X <= -2 {
		t.Fatalf("expected capsule to move and collide: %+v %v", moved, collided)
	}

}

func TestWorld_FilteredSpaceExcludesLayers(t *testing.T) {

	world := NewWorld(nil)
	actor_body := world.AddBody(Body{
		Motion: MotionDynamic, Shape: ShapeSphere,
		Position: maths.V3(1, 1, 0), Radius: 0.6, Layer: LayerActor,
	})
	world.AddBody(Body{
		Motion: MotionKinematic, Shape: ShapeBox,
		Position: maths.V3(3, 1, 0), HalfExtents: maths.V3(0.5, 0.5, 0.5), Layer: LayerKinematic,
	})
	space := world.FilteredSpace(LayerWorld | LayerKinematic)
	if hit, ok := space.Raycast(maths.NewRay(maths.V3(-2, 1, 0), maths.V3(1, 0, 0)), 10); ok == false || hit.Distance < 4.4 {
		t.Fatalf("filtered raycast should skip actor body %d; hit=%+v ok=%v", actor_body, hit, ok)
	}
	unfiltered := world.FilteredSpace(0)
	if hit, ok := unfiltered.Raycast(maths.NewRay(maths.V3(-2, 1, 0), maths.V3(1, 0, 0)), 10); ok == false || hit.Distance > 2.5 {
		t.Fatalf("unfiltered raycast should hit actor body first; hit=%+v ok=%v", hit, ok)
	}

}

func TestWorld_SeparateDynamicBodies(t *testing.T) {

	world := NewWorld(nil)
	id_a := world.AddBody(Body{
		Owner: 1, Motion: MotionDynamic, Shape: ShapeCapsule,
		Position: maths.V3(0, 0, 0), Radius: 0.5, Height: 2, Mass: 1, Layer: LayerActor,
	})
	id_b := world.AddBody(Body{
		Owner: 2, Motion: MotionDynamic, Shape: ShapeCapsule,
		Position: maths.V3(0.2, 0, 0), Radius: 0.5, Height: 2, Mass: 1, Layer: LayerActor,
	})
	if world.SeparateDynamicBodies(LayerActor, 3) == false {
		t.Fatal("expected dynamic bodies to separate")
	}
	a := world.Body(id_a)
	b := world.Body(id_b)
	distance := math.Hypot(float64(a.Position.X-b.Position.X), float64(a.Position.Z-b.Position.Z))
	if distance < 0.99 {
		t.Fatalf("bodies still overlap: distance=%v", distance)
	}

}

func TestWorld_OverlapTriggersPoint(t *testing.T) {

	world := NewWorld(nil)
	box_id := world.AddBody(Body{
		Motion: MotionTrigger, Shape: ShapeBox,
		Position: maths.V3(5, 5, 5), HalfExtents: maths.V3(1, 1, 1), Layer: LayerTrigger,
	})
	sphere_id := world.AddBody(Body{
		Motion: MotionTrigger, Shape: ShapeSphere,
		Position: maths.V3(-5, 0, 0), Radius: 2, Layer: LayerTrigger,
	})
	hits := world.OverlapTriggersPoint(maths.V3(5.5, 5, 5), LayerTrigger)
	if len(hits) != 1 || hits[0] != box_id {
		t.Fatalf("box point hits = %v", hits)
	}
	hits = world.OverlapTriggersPoint(maths.V3(-5, 0, 1), LayerTrigger)
	if len(hits) != 1 || hits[0] != sphere_id {
		t.Fatalf("sphere point hits = %v", hits)
	}

}
