package main

import (
	"fmt"
	"math"
	"sort"

	"gokeen/engine/fx"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/renderers/vulkan"
	"gokeen/gameplay/session"
)

type mechanicsVisuals struct {
	elevators        []*vulkan.MeshInstance
	elevatorSizes    []maths.Vec3
	portalsAvailable int
}

func setupMechanicsVisuals(g *gameRuntime, elevators []session.ElevatorView, doors []session.DoorView) (*mechanicsVisuals, error) {
	mv := &mechanicsVisuals{}
	for _, e := range elevators {
		inst, err := g.renderer.AddSolidBoxInstance(
			[4]float32{0.28, 0.50, 0.68, 1}, [3]float32{0.025, 0.07, 0.12},
		)
		if err != nil {
			return nil, fmt.Errorf("elevator visual %q: %w", e.ID, err)
		}
		mv.elevators = append(mv.elevators, inst)
		mv.elevatorSizes = append(mv.elevatorSizes, e.Size)
	}
	frameColor := [4]float32{0.20, 0.30, 0.46, 1}
	frameGlow := [3]float32{0.025, 0.10, 0.18}
	for _, d := range doors {
		if d.Link == "" && d.DestPos == nil {
			continue // level exits/sublevel doors have their own markers
		}
		w, h := d.Volume.X, d.Volume.Y
		if w <= 0 {
			w = 2
		}
		if h <= 0 {
			h = 3
		}
		const post, depth = float32(0.26), float32(0.32)
		right := portalRight(d.Yaw)
		up := maths.V3(0, 1, 0)
		forward := portalForward(d.Yaw)
		parts := []struct {
			local maths.Vec3
			size  maths.Vec3
		}{
			{maths.V3(-(w*0.5 + post*0.5), post*0.5, 0), maths.V3(post, h+post, depth)},
			{maths.V3(w*0.5+post*0.5, post*0.5, 0), maths.V3(post, h+post, depth)},
			{maths.V3(0, h*0.5+post*0.5, 0), maths.V3(w, post, depth)},
		}
		for _, part := range parts {
			inst, err := g.renderer.AddSolidBoxInstance(frameColor, frameGlow)
			if err != nil {
				return nil, fmt.Errorf("door frame %q: %w", d.ID, err)
			}
			center := d.Position.Add(right.Scale(part.local.X)).Add(up.Scale(part.local.Y)).Add(forward.Scale(part.local.Z))
			inst.SetTransform(basisModel(center, d.Yaw, part.size))
		}
	}
	return mv, nil
}

const (
	// The renderer can recurse until the shared view budget is exhausted. This
	// allows a single nested portal chain to use all 12 available view targets.
	portalMaxDepth = 12
	portalMaxViews = 12
	portalFar      = float32(250)
)

type portalLinkDef struct {
	center     maths.Vec3
	srcYaw     float32
	exitCenter maths.Vec3
	dstYaw     float32
	w, h       float32
	tint       [4]float32
}

type portalCameraPose struct {
	eye, aim, up, right maths.Vec3
	vp                  maths.Mat4
	near                float32
	clipPlane           [4]float32
}

type portalViewNode struct {
	cam      portalCameraPose
	depth    int
	target   int
	surfaces []portalSurfaceNode
}

type portalSurfaceNode struct {
	link  portalLinkDef
	child *portalViewNode
}

func updateMechanicsVisuals(g *gameRuntime, elevators []session.ElevatorView, doors []session.DoorView, eye, aim, camUp maths.Vec3, width, height int, mv *mechanicsVisuals, fxSys *fx.System) {
	if mv == nil || width <= 0 || height <= 0 {
		g.renderer.SetPortalFrame(vulkan.PortalFrame{}, nil)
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
	aspect := float32(width) / float32(height)
	right := aim.Cross(camUp)
	if right.LengthSquared() < 1e-6 {
		right = aim.Cross(maths.V3(0, 1, 0))
		if right.LengthSquared() < 1e-6 {
			right = maths.V3(1, 0, 0)
		}
	}
	right = right.Normalize()
	up := camUp
	if up.LengthSquared() < 1e-6 {
		up = maths.V3(0, 1, 0)
	}
	up = up.Normalize()
	view := maths.LookAtRH(eye, eye.Add(aim), up)
	proj := maths.PerspectiveRH(75*maths.DegToRad, aspect, 0.05, portalFar)
	rootCam := portalCameraPose{eye: eye, aim: aim, up: up, right: right, vp: proj.Mul(view), near: 0.05, clipPlane: [4]float32{0, 0, 0, 1}}

	links := make([]portalLinkDef, 0, len(doors))
	for _, d := range doors {
		if d.DestPos == nil {
			continue
		}
		w, h := d.Volume.X, d.Volume.Y
		if w <= 0 {
			w = 2
		}
		if h <= 0 {
			h = 3
		}
		links = append(links, portalLinkDef{
			center: d.Position, srcYaw: d.Yaw,
			exitCenter: portalExitOrigin(*d.DestPos, h), dstYaw: d.DestYaw,
			w: w, h: h, tint: [4]float32{0.72, 0.92, 1.0, 1},
		})
	}

	nextViews := 0
	// Expand breadth-first so every visible portal at a shallower level gets a
	// real destination view before deeper recursive branches consume the shared
	// 12-view budget. A single cyclic chain can therefore never starve sibling
	// portals (which would incorrectly turn them into shimmer planes).
	root := &portalViewNode{cam: rootCam, depth: 0}
	queue := make([]*portalViewNode, 0, portalMaxViews)
	expand := func(node *portalViewNode) {
		for _, link := range visiblePortalLinks(node.cam, links) {
			surf := portalSurfaceNode{link: link}
			childDepth := node.depth + 1
			if childDepth <= portalMaxDepth && nextViews < portalMaxViews {
				nextViews++
				child := &portalViewNode{cam: derivePortalCamera(node.cam, link, aspect), depth: childDepth}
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

	surfaceSpec := func(s portalSurfaceNode) vulkan.PortalSurfaceSpec {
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
		frame.Main = append(frame.Main, surfaceSpec(s))
	}
	viewFX := make([]vulkan.PortalViewFX, len(ordered))
	for i, node := range ordered {
		surfs := make([]vulkan.PortalSurfaceSpec, 0, len(node.surfaces))
		for _, s := range node.surfaces {
			surfs = append(surfs, surfaceSpec(s))
		}
		frame.Views[i] = vulkan.PortalViewSpec{
			ViewProjection: node.cam.vp,
			CameraPosition: node.cam.eye,
			Near:           node.cam.near, Far: portalFar,
			ClipPlane: node.cam.clipPlane,
			Surfaces:  surfs,
		}
		if fxSys != nil {
			clone := *fxSys
			clone.Additive = nil
			clone.Alpha = nil
			clone.Blood = nil
			clone.Build(node.cam.eye, node.cam.right, node.cam.up)
			clone.BuildBlood(node.cam.eye, node.cam.right, node.cam.up)
			viewFX[i] = vulkan.PortalViewFX{Additive: clone.Additive, Alpha: clone.Alpha, Blood: clone.Blood}
		}
	}
	g.renderer.SetPortalFrame(frame, viewFX)
}

func derivePortalCamera(parent portalCameraPose, link portalLinkDef, aspect float32) portalCameraPose {
	// Keep a normal near plane and clip geometry with an explicit clip plane at
	// the destination gateway. Moving the near plane by viewer distance sliced
	// side walls and door frames at oblique/nested angles.
	const near = float32(0.05)
	exitForward := portalForward(link.dstYaw)
	clipPlane := [4]float32{
		exitForward.X, exitForward.Y, exitForward.Z,
		-exitForward.Dot(link.exitCenter),
	}
	eye := link.exitCenter.Add(transformPortalVector(parent.eye.Sub(link.center), link.srcYaw, link.dstYaw))
	aim := transformPortalVector(parent.aim, link.srcYaw, link.dstYaw)
	up := transformPortalVector(parent.up, link.srcYaw, link.dstYaw)
	if aim.LengthSquared() < 1e-6 {
		aim = maths.V3(0, 0, -1)
	}
	aim = aim.Normalize()
	if up.LengthSquared() < 1e-6 {
		up = maths.V3(0, 1, 0)
	}
	up = up.Normalize()
	view := maths.LookAtRH(eye, eye.Add(aim), up)
	proj := maths.PerspectiveRH(75*maths.DegToRad, aspect, near, portalFar)
	right := aim.Cross(up).Normalize()
	if right.LengthSquared() < 1e-6 {
		right = maths.V3(1, 0, 0)
	}
	return portalCameraPose{eye: eye, aim: aim, up: up, right: right, vp: proj.Mul(view), near: near, clipPlane: clipPlane}
}

func visiblePortalLinks(cam portalCameraPose, links []portalLinkDef) []portalLinkDef {
	type candidate struct {
		link portalLinkDef
		dist float32
	}
	var out []candidate
	for _, l := range links {
		if !portalInFrustum(cam.vp, l) {
			continue
		}
		out = append(out, candidate{link: l, dist: cam.eye.Distance(l.center)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].dist < out[j].dist })
	linksOut := make([]portalLinkDef, len(out))
	for i := range out {
		linksOut[i] = out[i].link
	}
	return linksOut
}

func portalInFrustum(vp maths.Mat4, l portalLinkDef) bool {
	center := l.center
	right := portalRight(l.srcYaw).Scale(l.w * 0.5)
	up := maths.V3(0, l.h*0.5, 0)
	points := [5]maths.Vec3{
		center,
		center.Add(right).Add(up), center.Sub(right).Add(up),
		center.Add(right).Sub(up), center.Sub(right).Sub(up),
	}
	any := false
	for _, p := range points {
		x := vp[0]*p.X + vp[4]*p.Y + vp[8]*p.Z + vp[12]
		y := vp[1]*p.X + vp[5]*p.Y + vp[9]*p.Z + vp[13]
		z := vp[2]*p.X + vp[6]*p.Y + vp[10]*p.Z + vp[14]
		w := vp[3]*p.X + vp[7]*p.Y + vp[11]*p.Z + vp[15]
		if w <= 0.001 {
			continue
		}
		nx, ny, nz := x/w, y/w, z/w
		if nx >= -1.35 && nx <= 1.35 && ny >= -1.35 && ny <= 1.35 && nz >= -0.15 && nz <= 1.1 {
			any = true
			break
		}
	}
	return any
}

func portalExitOrigin(exitFeet maths.Vec3, doorHeight float32) maths.Vec3 {
	return exitFeet.Add(maths.V3(0, doorHeight*0.5, 0))
}

func portalRight(yaw float32) maths.Vec3 {
	return maths.V3(float32(math.Cos(float64(yaw))), 0, float32(math.Sin(float64(yaw))))
}

func portalForward(yaw float32) maths.Vec3 {
	return maths.V3(float32(math.Sin(float64(yaw))), 0, -float32(math.Cos(float64(yaw))))
}

func transformPortalVector(v maths.Vec3, srcYaw, dstYaw float32) maths.Vec3 {
	return session.TransformPortalDirection(v, srcYaw, dstYaw)
}

func apertureModel(center maths.Vec3, yaw, width, height float32) maths.Mat4 {
	r := portalRight(yaw)
	n := portalForward(yaw)
	return maths.Mat4{
		r.X * width, r.Y * width, r.Z * width, 0,
		0, height, 0, 0,
		n.X, n.Y, n.Z, 0,
		center.X, center.Y, center.Z, 1,
	}
}

func basisModel(center maths.Vec3, yaw float32, size maths.Vec3) maths.Mat4 {
	r := portalRight(yaw)
	n := portalForward(yaw)
	return maths.Mat4{
		r.X * size.X, r.Y * size.X, r.Z * size.X, 0,
		0, size.Y, 0, 0,
		n.X * size.Z, n.Y * size.Z, n.Z * size.Z, 0,
		center.X, center.Y, center.Z, 1,
	}
}
