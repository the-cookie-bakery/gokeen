package arena

import (
	"fmt"
	"math"

	"gokeen/assets"
	engcamera "gokeen/engine/camera"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/renderers/vulkan"
	gameharness "gokeen/game/harness"
	"gokeen/game/harness/elderagent"
	"gokeen/game/harness/sessionadapter"
	"gokeen/game/presentation"
	arenaPres "gokeen/game/presentation/arena"
	"gokeen/game/session"
	"gokeen/harness"
	"gokeen/levels"
)

type elderRuntime struct {
	adapter  *sessionadapter.Adapter
	agent    *elderagent.Agent
	conjurer *delayedElderConjurer
}

// shimmerDuration is the presentation-only magic fade-in before an Elder
// harness commit becomes visible and physically present in the world.
const shimmerDuration = float32(3.0)

type pendingElderConjure struct {
	owner    session.ActorID
	item     string
	position maths.Vec3
	readyAt  float32
}

// delayedElderConjurer starts the shimmer when the session requests an
// autonomous pickup, then commits the real harness write when the three-second
// fade completes. Nothing physical exists before that commit.
type delayedElderConjurer struct {
	adapter *sessionadapter.Adapter
	sim     *session.Session
	delay   float32
	shimmer func(previews []elderagent.ShimmerPreview, duration float32)
	pending []pendingElderConjure
}

func (d *delayedElderConjurer) ConjureElderItem(owner session.ActorID, item string, position maths.Vec3) bool {
	if d == nil || d.adapter == nil {
		return false
	}
	if d.delay <= 0 {
		return d.adapter.ConjureElderItem(owner, item, position)
	}
	d.pending = append(d.pending, pendingElderConjure{
		owner: owner, item: item, position: position, readyAt: d.sim.Time() + d.delay,
	})
	d.sim.SetElderAim(owner, maths.V3(position.X, position.Y+0.5, position.Z), d.delay)
	if d.shimmer != nil {
		d.shimmer([]elderagent.ShimmerPreview{{
			Center: maths.V3(position.X, position.Y+0.5, position.Z), Size: maths.V3(1, 1, 1),
		}}, d.delay)
	}
	return true
}

func (d *delayedElderConjurer) Update() {
	if d == nil || len(d.pending) == 0 {
		return
	}
	now := d.sim.Time()
	kept := d.pending[:0]
	for _, request := range d.pending {
		if now < request.readyAt {
			kept = append(kept, request)
			continue
		}
		if d.adapter.ConjureElderItem(request.owner, request.item, request.position) {
			d.sim.StartElderRelease(request.owner, 0.4)
		}
	}
	d.pending = kept
}

// setupElderRuntime wires autonomous collectible conjuring for authored
// neutral Elders in local/playtest sessions. The dedicated test level also
// receives the deterministic test brain that plans a bridge, conjures an item,
// and creates a decorative entity through the same public harness tools.
func setupElderRuntime(store *assets.Store, resolver levels.AssetResolver, registry *levels.Registry, sim *session.Session, level *levels.Level, networked bool) (*elderRuntime, error) {
	if store == nil || sim == nil || level == nil || networked {
		return nil, nil
	}
	hasElder := false
	for _, actor := range sim.Actors() {
		if actor != nil && actor.Kind == session.KindVorticonElder {
			hasElder = true
			break
		}
	}
	if hasElder == false {
		return nil, nil
	}
	adapter, err := sessionadapter.New(sessionadapter.Config{
		Session: sim, Store: store, Base: level,
		Resolver: resolver, Registry: registry,
		Principal: "elder",
		AuthorityProvider: func(harness.PrincipalID) gameharness.Authority {
			for _, actor := range sim.Actors() {
				if actor != nil && actor.Alive && actor.Kind == session.KindVorticonElder {
					return gameharness.Authority{
						Region: &gameharness.Box{
							Min: [3]float32{actor.Position.X - 8, actor.Position.Y - 4, actor.Position.Z - 8},
							Max: [3]float32{actor.Position.X + 8, actor.Position.Y + 8, actor.Position.Z + 8},
						},
						Budget: gameharness.Budget{MaxOwned: 320, MaxTiles: 220, MaxItems: 8, MaxEntities: 8},
					}
				}
			}
			return gameharness.Authority{}
		},
		Policy: harness.Policy{
			Name:            "elder-runtime",
			AllowReadTools:  []string{gameharness.ToolFindEntities, gameharness.ToolInspectEntity, gameharness.ToolFindPath},
			AllowWriteKinds: []string{gameharness.OpPlaceTile, gameharness.OpCreateEntity, gameharness.OpSpawnItem, gameharness.OpRemoveOwned},
			MaxOperations:   16,
		},
		Styles: []string{"arena", "keen1", "shared"},
	})
	if err != nil {
		return nil, fmt.Errorf("arena.setupElderRuntime: %w", err)
	}
	conjurer := &delayedElderConjurer{adapter: adapter, sim: sim}
	sim.SetElderConjurer(conjurer)
	runtime := &elderRuntime{adapter: adapter, conjurer: conjurer}
	if level.ID == "vorticon_elder_test" {
		initial := elderagent.NewScriptedBrain(elderagent.ScriptedConfig{
			From: levels.Vec3{2, 1, 1}, To: levels.Vec3{10, 1, 1},
			Item: "pizza", EntityPosition: levels.Vec3{4, 1, -3},
			ShowcaseKind: "yorp", ShowcaseState: "idle", MaxPlacements: 16,
		})
		expansion := elderagent.NewExpansionBrain(elderagent.ExpansionConfig{Seed: 1, Interval: 5.0})
		brain := elderagent.NewChainBrain(initial, expansion)
		agent, agentErr := elderagent.New(adapter.Service(), harness.Principal{ID: "elder", Active: true}, sim, brain)
		if agentErr != nil {
			return nil, fmt.Errorf("arena.setupElderRuntime: %w", agentErr)
		}
		runtime.agent = agent
	}
	return runtime, nil
}

// rebuildElderPresentation replaces the rendered scene after a committed
// overlay change. UploadLevelScene resets renderer-owned instances, so every
// live visual that was attached after the initial upload is recreated from the
// authoritative session and effective level.
func (s *arenaLevelSession) rebuildElderPresentation() error {
	renderer := s.host.Renderer()
	store := s.host.Store()
	effective := s.sim.LevelWorld().Level
	ships, err := presentation.UploadLevelScene(renderer, store, effective)
	if err == nil {
		s.ships = ships
	} else {
		return fmt.Errorf("arena.rebuildElderPresentation: %w", err)
	}
	mechanics, err := arenaPres.SetupMechanics(renderer, store, s.sim.Elevators(), s.sim.Doors(), s.sim.KeyDoors(), s.sim.Pickups())
	if err != nil {
		return fmt.Errorf("arena.rebuildElderPresentation: %w", err)
	}
	firstPerson := s.camera != nil && s.camera.Mode() == engcamera.ModeFirstPerson
	visuals := make([]*arenaPres.Visual, 0, len(s.sim.Actors()))
	var localVisual *arenaPres.Visual
	for _, actor := range s.sim.Actors() {
		localPortal := actor.Kind == session.KindKeen && actor.Owner == 0 && firstPerson
		visual, visualErr := arenaPres.NewVisual(store, renderer, actor, localPortal, s.scales)
		if visualErr != nil {
			return fmt.Errorf("arena.rebuildElderPresentation: %w", visualErr)
		}
		if actor.Kind == session.KindKeen && actor.Owner == 0 {
			localVisual = visual
		}
		visuals = append(visuals, visual)
	}
	showcases := make([]*arenaPres.ShowcaseVisual, 0)
	for _, entity := range effective.Entities {
		if entity.Type != "showcase" {
			continue
		}
		props, propsErr := levels.DecodeEntityProps[levels.ShowcaseProps](entity)
		if propsErr != nil {
			return fmt.Errorf("arena.rebuildElderPresentation: showcase %q: %w", entity.ID, propsErr)
		}
		kind, kindOK := showcaseActorKind(props.Kind)
		if kindOK == false {
			return fmt.Errorf("arena.rebuildElderPresentation: showcase %q has unknown kind %q", entity.ID, props.Kind)
		}
		state := props.State
		if state == "" {
			state = levels.DefaultShowcaseState(props.Kind)
		}
		rotation := entity.Transform.Rotation.Quaternion()
		forward := rotation.Rotate(maths.V3(0, 0, -1))
		yaw := float32(math.Atan2(float64(forward.X), float64(-forward.Z)))
		showcase, showErr := arenaPres.NewShowcaseVisual(store, renderer, s.scales, arenaPres.ShowcaseSpec{
			Kind: kind, State: state, Position: entity.Transform.Position.Vector(),
			Yaw: yaw, Phase: props.Phase,
		})
		if showErr != nil {
			return fmt.Errorf("arena.rebuildElderPresentation: showcase %q: %w", entity.ID, showErr)
		}
		showcases = append(showcases, showcase)
	}
	signs, err := addShowcaseSigns(renderer, store, effective)
	if err != nil {
		return fmt.Errorf("arena.rebuildElderPresentation: %w", err)
	}
	gun, err := arenaPres.NewViewmodelGun(renderer, store)
	if err != nil {
		return fmt.Errorf("arena.rebuildElderPresentation: %w", err)
	}
	gun.SetOverlay(true)
	tracers, err := arenaPres.NewTracers(renderer, store, 24)
	if err != nil {
		return fmt.Errorf("arena.rebuildElderPresentation: %w", err)
	}
	s.mechVisuals = mechanics
	s.visuals = visuals
	s.showcases = showcases
	s.showcaseSigns = signs
	s.localVisual = localVisual
	s.gunInst = gun
	s.tracers = tracers
	s.showcaseIDs = make(map[string]bool, len(effective.Entities))
	for _, entity := range effective.Entities {
		if entity.Type == "showcase" {
			s.showcaseIDs[entity.ID] = true
		}
	}
	s.elderSeen = make(map[string]bool)
	for _, handle := range s.elderRuntime.adapter.World().Owned() {
		s.elderSeen[handle] = true
	}
	return nil
}

// reconcileElderOverlay applies only the visual delta for newly committed
// overlay objects. Pickup and showcase additions never call UploadLevelScene or
// wait for the GPU device; only tile structure changes and removals fall back
// to the full presentation rebuild until chunked overlay rendering lands.
func (s *arenaLevelSession) reconcileElderOverlay() error {
	adapter := s.elderRuntime.adapter
	owned := adapter.World().Owned()
	current := make(map[string]bool, len(owned))
	for _, handle := range owned {
		current[handle] = true
	}
	added := make([]string, 0)
	for _, handle := range owned {
		if s.elderSeen[handle] == false {
			added = append(added, handle)
		}
	}
	removed := 0
	for handle := range s.elderSeen {
		if current[handle] == false {
			removed++
		}
	}
	effective := s.sim.LevelWorld().Level
	tileIDs := make(map[string]bool, len(effective.Tiles))
	for _, tile := range effective.Tiles {
		tileIDs[tile.ID] = true
	}
	entities := make(map[string]levels.EntitySpec, len(effective.Entities))
	for _, entity := range effective.Entities {
		entities[entity.ID] = entity
	}
	fullRebuild := removed > 0
	needPickups := false
	var newShowcases []levels.EntitySpec
	for _, handle := range added {
		id := "hx_" + handle
		if tileIDs[id] {
			fullRebuild = true
			continue
		}
		entity, exists := entities[id]
		if exists == false {
			fullRebuild = true
			continue
		}
		switch entity.Type {
		case "pickup":
			needPickups = true
		case "showcase":
			newShowcases = append(newShowcases, entity)
		default:
			fullRebuild = true
		}
	}
	if fullRebuild {
		if err := s.rebuildElderPresentation(); err != nil {
			return err
		}
	} else {
		if needPickups {
			if err := s.mechVisuals.AddPickups(s.host.Renderer(), s.host.Store(), s.sim.Pickups()); err != nil {
				return fmt.Errorf("arena.reconcileElderOverlay: %w", err)
			}
		}
		for _, entity := range newShowcases {
			if s.showcaseIDs[entity.ID] {
				continue
			}
			props, err := levels.DecodeEntityProps[levels.ShowcaseProps](entity)
			if err != nil {
				return fmt.Errorf("arena.reconcileElderOverlay: showcase %q: %w", entity.ID, err)
			}
			kind, ok := showcaseActorKind(props.Kind)
			if ok == false {
				return fmt.Errorf("arena.reconcileElderOverlay: showcase %q has unknown kind %q", entity.ID, props.Kind)
			}
			state := props.State
			if state == "" {
				state = levels.DefaultShowcaseState(props.Kind)
			}
			rotation := entity.Transform.Rotation.Quaternion()
			forward := rotation.Rotate(maths.V3(0, 0, -1))
			yaw := float32(math.Atan2(float64(forward.X), float64(-forward.Z)))
			visual, err := arenaPres.NewShowcaseVisual(s.host.Store(), s.host.Renderer(), s.scales, arenaPres.ShowcaseSpec{
				Kind: kind, State: state, Position: entity.Transform.Position.Vector(), Yaw: yaw, Phase: props.Phase,
			})
			if err != nil {
				return fmt.Errorf("arena.reconcileElderOverlay: showcase %q: %w", entity.ID, err)
			}
			s.showcases = append(s.showcases, visual)
			s.showcaseIDs[entity.ID] = true
		}
	}
	s.elderSeen = current
	s.elderRevision = uint64(adapter.World().Revision())
	return nil
}

type elderShimmer struct {
	center maths.Vec3
	size   maths.Vec3
	yaw    float32
	start  float32
	end    float32
	phase  float32
}

// configureElderShimmer installs the presentation fade-in on the live runtime.
// Brain writes and autonomous conjures remain staged for three seconds while
// the shimmer appears; only then does the harness commit the physical objects.
func (s *arenaLevelSession) configureElderShimmer() {
	if s == nil || s.elderRuntime == nil {
		return
	}
	callback := func(previews []elderagent.ShimmerPreview, duration float32) {
		s.beginElderShimmer(previews, duration)
	}
	if s.elderRuntime.agent != nil {
		s.elderRuntime.agent.SetCommitDelay(shimmerDuration)
		s.elderRuntime.agent.SetShimmerCallback(callback)
	}
	if s.elderRuntime.conjurer != nil {
		s.elderRuntime.conjurer.delay = shimmerDuration
		s.elderRuntime.conjurer.shimmer = callback
	}
}

func (s *arenaLevelSession) beginElderShimmer(previews []elderagent.ShimmerPreview, duration float32) {
	if duration <= 0 {
		return
	}
	now := s.sim.Time()
	for index, preview := range previews {
		size := preview.Size
		if size.LengthSquared() < 1e-8 {
			size = maths.V3(1, 1, 1)
		}
		s.elderShimmers = append(s.elderShimmers, elderShimmer{
			center: preview.Center, size: size, yaw: preview.Yaw,
			start: now, end: now + duration, phase: float32(index) * 0.77,
		})
	}
}

// updateElderShimmer drives portal-style shimmer volumes plus branching
// lightning around their box edges. The six shimmer faces preview the exact
// future object dimensions; no light-dot particles are spawned.
func (s *arenaLevelSession) updateElderShimmer(dt float32) {
	if s == nil || s.fxSys == nil {
		return
	}
	now := s.sim.Time()
	kept := s.elderShimmers[:0]
	for _, shimmer := range s.elderShimmers {
		if now < shimmer.end {
			kept = append(kept, shimmer)
		}
	}
	s.elderShimmers = kept
	if len(s.elderShimmers) == 0 {
		if s.host != nil && s.host.Renderer() != nil {
			s.host.Renderer().SetShimmerPreviewBoxes(nil)
		}
		return
	}
	boxes := make([]vulkan.ShimmerPreviewBox, 0, len(s.elderShimmers))
	for _, shimmer := range s.elderShimmers {
		progress := (now - shimmer.start) / (shimmer.end - shimmer.start)
		if progress < 0 {
			progress = 0
		}
		if progress > 1 {
			progress = 1
		}
		// True alpha fade-in over the complete preview: fully transparent at
		// progress 0 and fully visible at progress 1. Bounds stay exact so the
		// box always previews the future entity dimensions.
		fade := shimmerFadeAlpha(progress)
		boxes = append(boxes, vulkan.ShimmerPreviewBox{
			Center: shimmer.center, Size: shimmer.size, Yaw: shimmer.yaw,
			Tint: [4]float32{0.52, 0.82, 1.0, fade},
		})
	}
	if s.host != nil && s.host.Renderer() != nil {
		s.host.Renderer().SetShimmerPreviewBoxes(boxes)
	}
	s.elderShimmerAcc -= dt
	if s.elderShimmerAcc > 0 {
		return
	}
	s.elderShimmerAcc = 0.16
	for index, shimmer := range s.elderShimmers {
		progress := (now - shimmer.start) / (shimmer.end - shimmer.start)
		envelope := float32(math.Sin(math.Pi * float64(progress)))
		if envelope < 0.12 {
			envelope = 0.12
		}
		corners := shimmerBoxCorners(shimmer.center, shimmer.size)
		seed := uint64(now*1000) ^ uint64(index+1)*0x9e3779b97f4a7c15
		for edge := 0; edge < 4; edge++ {
			a := corners[(edge+int(now*9)+index)%len(corners)]
			b := corners[(edge*3+edge/2+1+index)%len(corners)]
			s.fxSys.LightningArc(a, b, seed+uint64(edge*131), 0.018+0.012*envelope, 0.15+0.12*envelope)
		}
		s.fxSys.AddLight(shimmer.center, [3]float32{0.32, 0.64, 1.0}, 4.0+2.5*envelope, 2.1, 0.16)
	}
}

func shimmerBoxCorners(center, size maths.Vec3) []maths.Vec3 {
	hx, hy, hz := size.X*0.5, size.Y*0.5, size.Z*0.5
	return []maths.Vec3{
		center.Add(maths.V3(-hx, -hy, -hz)), center.Add(maths.V3(hx, -hy, -hz)),
		center.Add(maths.V3(hx, -hy, hz)), center.Add(maths.V3(-hx, -hy, hz)),
		center.Add(maths.V3(-hx, hy, -hz)), center.Add(maths.V3(hx, hy, -hz)),
		center.Add(maths.V3(hx, hy, hz)), center.Add(maths.V3(-hx, hy, hz)),
	}
}

// shimmerFadeAlpha is a smoothstep from fully transparent (0) at the start of
// the preview to fully visible (1) at its end.
func shimmerFadeAlpha(progress float32) float32 {
	if progress <= 0 {
		return 0
	}
	if progress >= 1 {
		return 1
	}
	return progress * progress * (3 - 2*progress)
}

// updateElderHandGlow adds the luminous kinetic-power feedback at the Elder's
// two flat palms while he holds the aim state during a creation shimmer.
func (s *arenaLevelSession) updateElderHandGlow(dt float32) {
	if s == nil || s.fxSys == nil || s.sim == nil {
		return
	}
	anyAiming := false
	for _, actor := range s.sim.Actors() {
		if actor == nil || actor.Alive == false || actor.Kind != session.KindVorticonElder || actor.ElderAimTimer <= 0 {
			continue
		}
		anyAiming = true
		break
	}
	if anyAiming == false {
		s.elderHandGlowAcc = 0
		return
	}
	s.elderHandGlowAcc -= dt
	if s.elderHandGlowAcc > 0 {
		return
	}
	s.elderHandGlowAcc = 0.11
	for _, actor := range s.sim.Actors() {
		if actor == nil || actor.Alive == false || actor.Kind != session.KindVorticonElder || actor.ElderAimTimer <= 0 {
			continue
		}
		forward := session.AimDirection(actor.Yaw, 0)
		right := forward.Cross(maths.V3(0, 1, 0))
		if right.LengthSquared() < 1e-6 {
			right = maths.V3(1, 0, 0)
		}
		right = right.Normalize()
		chest := actor.Position.Add(maths.V3(0, 1.16, 0))
		left := chest.Add(forward.Scale(0.61)).Add(right.Scale(-0.19))
		rightHand := chest.Add(forward.Scale(0.61)).Add(right.Scale(0.19))
		pulse := 0.78 + 0.22*float32(math.Sin(float64(s.sim.Time()*11.0)))
		color := [4]float32{0.62, 0.88, 1.0, 0.92}
		s.fxSys.SpawnGlow(left, color, 0.25*pulse, 0.2)
		s.fxSys.SpawnGlow(rightHand, color, 0.25*pulse, 0.2)
		s.fxSys.AddLight(chest.Add(forward.Scale(0.55)), [3]float32{0.34, 0.68, 1.0}, 5.0+2.0*pulse, 2.1, 0.14)
		if int(s.sim.Time()*17.0)%2 == 0 {
			seed := uint64(s.sim.Tick())*0x9e3779b97f4a7c15 ^ uint64(actor.ID)*0xbf58476d1ce4e5b9
			s.fxSys.LightningArc(left, rightHand, seed, 0.014, 0.13)
			s.fxSys.LightningArc(left, left.Add(forward.Scale(0.28)), seed+17, 0.011, 0.12)
			s.fxSys.LightningArc(rightHand, rightHand.Add(forward.Scale(0.28)), seed+29, 0.011, 0.12)
		}
	}
}
