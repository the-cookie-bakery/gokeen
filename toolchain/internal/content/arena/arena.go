// Package arena builds the first-party practice arena. The layout is authored
// as a compact list of convex box and ramp brushes, then compiled into separate
// visual block/prop meshes, one collision mesh, procedural materials, and a
// level document.
package arena

import "gokeen/assets"
import "gokeen/levels"

const (
	SlotFloor     Slot = "floor"
	SlotHigh      Slot = "high"
	SlotRamp      Slot = "ramp"
	SlotWall      Slot = "wall"
	SlotCover     Slot = "cover"
	SlotTunnel    Slot = "tunnel"
	SlotOverlook  Slot = "overlook"
	SlotSpawn     Slot = "spawn"
	SlotBorder    Slot = "border"
	SlotLampWarm  Slot = "lamp_warm"
	SlotLampCool  Slot = "lamp_cool"
	SlotLampAlien Slot = "lamp_alien"
)

const (
	HighNone HighSide = iota
	HighNegX
	HighPosX
	HighNegZ
	HighPosZ
)

var materialSpecs = []materialSpec{
	{SlotFloor, [4]float32{0.36, 0.41, 0.48, 1}, [3]float32{0.18, 0.18, 0.18}, 24, 2, [3]float32{}, "arena/texture/tile/grid"},
	{SlotHigh, [4]float32{0.58, 0.46, 0.30, 1}, [3]float32{0.18, 0.16, 0.12}, 20, 2, [3]float32{}, "arena/texture/tile/panel"},
	{SlotRamp, [4]float32{0.28, 0.55, 0.60, 1}, [3]float32{0.18, 0.22, 0.22}, 28, 2, [3]float32{}, "arena/texture/tile/grid"},
	{SlotWall, [4]float32{0.52, 0.34, 0.34, 1}, [3]float32{0.16, 0.12, 0.12}, 18, 2, [3]float32{}, "arena/texture/tile/panel"},
	{SlotCover, [4]float32{0.82, 0.58, 0.18, 1}, [3]float32{0.25, 0.20, 0.10}, 28, 2, [3]float32{}, "arena/texture/tile/hazard"},
	{SlotTunnel, [4]float32{0.36, 0.28, 0.56, 1}, [3]float32{0.14, 0.12, 0.20}, 18, 2, [3]float32{0.03, 0.02, 0.06}, "arena/texture/tile/ribs"},
	{SlotOverlook, [4]float32{0.30, 0.56, 0.34, 1}, [3]float32{0.14, 0.18, 0.14}, 22, 2, [3]float32{}, "arena/texture/tile/panel"},
	{SlotSpawn, [4]float32{0.68, 0.28, 0.24, 1}, [3]float32{0.20, 0.12, 0.12}, 20, 2, [3]float32{}, "arena/texture/tile/hazard"},
	{SlotBorder, [4]float32{0.20, 0.22, 0.27, 1}, [3]float32{0.10, 0.10, 0.12}, 16, 2, [3]float32{}, "arena/texture/tile/plain"},
	{SlotLampWarm, [4]float32{0.98, 0.82, 0.52, 1}, [3]float32{0.25, 0.22, 0.16}, 32, 2, [3]float32{2.4, 1.65, 0.65}, "arena/texture/tile/plain"},
	{SlotLampCool, [4]float32{0.36, 0.86, 1.0, 1}, [3]float32{0.22, 0.28, 0.3}, 32, 2, [3]float32{0.55, 1.65, 2.3}, "arena/texture/tile/plain"},
	{SlotLampAlien, [4]float32{0.72, 0.4, 1.0, 1}, [3]float32{0.25, 0.2, 0.3}, 32, 2, [3]float32{1.55, 0.55, 2.4}, "arena/texture/tile/plain"},
}

const (
	TextureGrid   assets.TextureID = "arena/texture/tile/grid"
	CollisionMesh assets.MeshID    = "arena/mesh/level/collision"
	LevelID       levels.LevelID   = "arena"
)

var visualAssets = []VisualAsset{
	{Name: "floor", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/floor", slot: SlotFloor},
	{Name: "high", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/high", slot: SlotHigh},
	{Name: "ramp", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/ramp", slot: SlotRamp},
	{Name: "wall", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/wall", slot: SlotWall},
	{Name: "cover", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/cover", slot: SlotCover},
	{Name: "tunnel", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/tunnel", slot: SlotTunnel},
	{Name: "overlook", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/overlook", slot: SlotOverlook},
	{Name: "spawn", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/spawn", slot: SlotSpawn},
	{Name: "border", Dir: "blocks", Category: "block", MeshID: "arena/mesh/block/border", slot: SlotBorder},
	{Name: "light-cool", Dir: "props", Category: "prop", MeshID: "arena/mesh/prop/light_cool", slot: SlotLampCool},
	{Name: "light-alien", Dir: "props", Category: "prop", MeshID: "arena/mesh/prop/light_alien", slot: SlotLampAlien},
	{Name: "skyline", Dir: "props", Category: "prop", MeshID: "arena/mesh/prop/skyline", slot: SlotBorder},
}
