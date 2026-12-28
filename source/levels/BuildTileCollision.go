package levels

import "gokeen/assets"

func BuildTileCollision(level *Level, pack *assets.Pack) (assets.Mesh, error) {

	_, collision, _, err := compileTileMeshes(level, pack, false)
	return collision, err

}
