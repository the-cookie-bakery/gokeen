package levels

import (
	"math"

	maths "gokeen/engine/mathematics"
)

// GridSize is the single global level grid dimension in metres. Every level
// authored or imported into the game uses this grid for geometry, tiles,
// spawns, entities, lights, and triggers without exceptions.
const GridSize float32 = 1.0

const gridEpsilon = 1e-3

func GridSnap(v float32) float32 {
	return float32(math.Round(float64(v/GridSize))) * GridSize
}

func GridWorld(v float32) bool {
	return math.Abs(float64(v-GridSnap(v))) <= gridEpsilon
}

func GridSnapVec(v maths.Vec3) maths.Vec3 {
	return maths.V3(GridSnap(v.X), GridSnap(v.Y), GridSnap(v.Z))
}

// GridFloor returns the minimum corner of the grid cell containing v.
func GridFloor(v float32) float32 {
	return float32(math.Floor(float64(v/GridSize))) * GridSize
}

func GridCellMin(v maths.Vec3) maths.Vec3 {
	return maths.V3(GridFloor(v.X), GridFloor(v.Y), GridFloor(v.Z))
}

func GridVecWorld(v maths.Vec3) bool {
	return GridWorld(v.X) && GridWorld(v.Y) && GridWorld(v.Z)
}

func GridVec3World(v Vec3) bool {
	return GridWorld(v[0]) && GridWorld(v[1]) && GridWorld(v[2])
}

// GridRotationY reports whether a Y rotation is a multiple of 90 degrees.
func GridRotationY(degrees float32) bool {
	q := float64(degrees) / 90
	return math.Abs(q-math.Round(q)) <= float64(gridEpsilon)
}
