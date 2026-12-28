package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/session"
import "math"

func UpdateMechanics(renderer *vulkan.Renderer, elevators []session.ElevatorView, doors []session.DoorView, key_doors []session.KeyDoorView, pickups []session.PickupView, eye, aim, cam_up maths.Vec3, width, height int, mv *Mechanics, fx_sys *fx.System, dt float32) {

	if mv == nil || width <= 0 || height <= 0 {

		renderer.SetPortalFrame(vulkan.PortalFrame{}, nil)
		return

	}
	for i, e := range elevators {

		if i >= len(mv.elevators) {
			break
		}
		size := e.Size
		if i < len(mv.elevatorSizes) && size.LengthSquared() == 0 {
			size = mv.elevatorSizes[i]
		}
		mv.elevators[i].SetTransform(maths.M4Translate(e.Point).Mul(maths.M4Scale(size)))

	}
	mv.time += dt
	for i := range mv.keyDoors {

		kdv := &mv.keyDoors[i]
		found := false
		var kd session.KeyDoorView
		for _, candidate := range key_doors {
			if candidate.ID == kdv.id {

				kd = candidate
				found = true
				break

			}
		}
		if found == false {
			continue
		}
		target := float32(0)
		if kd.Open == true {
			target = 1
		}
		if kdv.openT < target {

			kdv.openT += dt * 2.5
			if kdv.openT > target {
				kdv.openT = target
			}

		} else if kdv.openT > target {

			kdv.openT -= dt * 4.0
			if kdv.openT < target {
				kdv.openT = target
			}

		}
		size := kd.Size
		if size.X <= 0 {
			size.X = 2
		}
		if size.Y <= 0 {
			size.Y = 4
		}
		if size.Z <= 0 {
			size.Z = 2
		}
		t := kdv.openT
		eased := t * t * (3 - 2*t)
		bottom := kd.Position.Add(maths.V3(0, -size.Y*0.5, 0))
		scale := maths.V3(size.X/2.0, size.Y/4.0, size.Z/2.0)
		kdv.frame.SetTransform(basisModel(bottom, kd.Yaw, scale))
		// Swing the separate door leaf around its right-edge hinge like a real
		// door instead of sliding the whole door upwards.
		const max_swing = float32(1.46)
		swing := eased * max_swing
		right := portalRight(kd.Yaw)
		hinge := bottom.Add(right.Scale(0.85 * scale.X))
		kdv.leaf.SetTransform(basisModel(hinge, kd.Yaw-swing, scale))

	}
	for i := range mv.pickups {

		pv := &mv.pickups[i]
		for _, candidate := range pickups {
			if candidate.ID == pv.id {

				pv.collected = candidate.Collected
				break

			}
		}
		if pv.collected == true {

			pv.inst.SetTransform(maths.M4Scale(maths.Vec3{}))
			continue

		}
		bob := float32(0.06) * float32(math.Sin(float64(mv.time*2.2+pv.phase)))
		center := pv.position.Add(maths.V3(0, 0.95+bob, 0))
		yaw := mv.time*1.8 + pv.phase
		const card_scale = float32(1.55)
		pv.inst.SetTransform(basisModel(center, yaw, maths.V3(card_scale, card_scale, card_scale)))

	}
	aspect := float32(width) / float32(height)
	right := aim.Cross(cam_up)
	if right.LengthSquared() < 1e-6 {

		right = aim.Cross(maths.V3(0, 1, 0))
		if right.LengthSquared() < 1e-6 {
			right = maths.V3(1, 0, 0)
		}

	}
	right = right.Normalize()
	up := cam_up
	if up.LengthSquared() < 1e-6 {
		up = maths.V3(0, 1, 0)
	}
	up = up.Normalize()
	view := maths.LookAtRH(eye, eye.Add(aim), up)
	proj := maths.PerspectiveRH(75*maths.DegToRad, aspect, 0.05, portalFar)
	root_cam := portalCameraPose{eye: eye, aim: aim, up: up, right: right, vp: proj.Mul(view), near: 0.05, clipPlane: [4]float32{0, 0, 0, 1}}

	links := make([]portalLinkDef, 0, len(doors))
	for _, d := range doors {

		if d.DestPos == nil && d.Transport == false {
			continue
		}
		w, h := d.Volume.X, d.Volume.Y
		if w <= 0 {
			w = 2
		}
		if h <= 0 {
			h = 3
		}
		link := portalLinkDef{
			center: d.Position, srcYaw: d.Yaw,
			w: w, h: h, tint: [4]float32{0.72, 0.92, 1.0, 1},
		}
		if d.DestPos != nil {

			link.exitCenter = portalExitOrigin(*d.DestPos, h)
			link.dstYaw = d.DestYaw

		} else {
			link.exitOnly = true
		}
		links = append(links, link)

	}

	next_views := 0
	// Expand breadth-first so every visible portal at a shallower level gets a
	// real destination view before deeper recursive branches consume the shared
	// 12-view budget. A single cyclic chain can therefore never starve sibling
	// portals (which would incorrectly turn them into shimmer planes).
	root := &portalViewNode{cam: root_cam, depth: 0}
	queue := make([]*portalViewNode, 0, portalMaxViews)
	expand := func(node *portalViewNode) {
		for _, link := range visiblePortalLinks(node.cam, links) {

			surf := portalSurfaceNode{link: link}
			child_depth := node.depth + 1
			if portalLinkHasView(node.cam.eye, link) && child_depth <= portalMaxDepth && next_views < portalMaxViews {

				next_views++
				child := &portalViewNode{cam: derivePortalCamera(node.cam, link, aspect), depth: child_depth}
				surf.child = child
				queue = append(queue, child)

			}
			node.surfaces = append(node.surfaces, surf)

		}
	}
	expand(root)
	for head := 0; head < len(queue); head++ {
		expand(queue[head])
	}

	var ordered []*portalViewNode
	var flatten func(n *portalViewNode)
	flatten = func(n *portalViewNode) {

		for i := range n.surfaces {
			if n.surfaces[i].child != nil {
				flatten(n.surfaces[i].child)
			}
		}
		if n.depth > 0 {

			n.target = len(ordered)
			ordered = append(ordered, n)

		}

	}
	flatten(root)

	surface_spec := func(s portalSurfaceNode) vulkan.PortalSurfaceSpec {

		idx := -1
		if s.child != nil {
			idx = s.child.target
		}
		return vulkan.PortalSurfaceSpec{
			Model:     apertureModel(s.link.center, s.link.srcYaw, s.link.w, s.link.h),
			Tint:      s.link.tint,
			ViewIndex: idx,
		}

	}
	frame := vulkan.PortalFrame{
		Main:  make([]vulkan.PortalSurfaceSpec, 0, len(root.surfaces)),
		Views: make([]vulkan.PortalViewSpec, len(ordered)),
	}
	for _, s := range root.surfaces {
		frame.Main = append(frame.Main, surface_spec(s))
	}
	view_fx := make([]vulkan.PortalViewFX, len(ordered))
	for i, node := range ordered {

		surfs := make([]vulkan.PortalSurfaceSpec, 0, len(node.surfaces))
		for _, s := range node.surfaces {
			surfs = append(surfs, surface_spec(s))
		}
		frame.Views[i] = vulkan.PortalViewSpec{
			ViewProjection: node.cam.vp,
			CameraPosition: node.cam.eye,
			Near:           node.cam.near, Far: portalFar,
			ClipPlane: node.cam.clipPlane,
			Surfaces:  surfs,
		}
		if fx_sys != nil {

			clone := *fx_sys
			clone.Additive = nil
			clone.Alpha = nil
			clone.Blood = nil
			clone.Build(node.cam.eye, node.cam.right, node.cam.up)
			clone.BuildBlood(node.cam.eye, node.cam.right, node.cam.up)
			view_fx[i] = vulkan.PortalViewFX{Additive: clone.Additive, Alpha: clone.Alpha, Blood: clone.Blood}

		}

	}
	renderer.SetPortalFrame(frame, view_fx)

}
