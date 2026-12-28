package levels

import "gokeen/assets"

// BuildTileMeshes compiles the level's grid tiles into world-space visual and
// collision meshes without needing a pre-baked pack asset. Transparent light
// tiles generate no geometry; visible light tiles generate visual-only emissive
// cubes and never contribute collision.
func BuildTileMeshes(level *Level, pack *assets.Pack) (visual assets.Mesh, collision assets.Mesh, hasTiles bool, err error) {
	return compileTileMeshes(level, pack, true)
}
