package levels

func GridVec3World(v Vec3) bool {
	return GridWorld(v[0]) && GridWorld(v[1]) && GridWorld(v[2])
}
