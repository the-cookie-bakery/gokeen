package levels

import "fmt"
import "gokeen/assets"

// TileVariantMesh resolves authored appearances compatible with the gameplay shape.
func TileVariantMesh(style assets.Style, tile TileSpec) (assets.MeshID, error) {

	variant, found := style.Variants[tile.Variant]
	valid := found && variant.Kind == tile.Kind
	switch variant.Kind {

	case TileWall, TileFloor:
		valid = tile.Kind == TileFloor || tile.Kind == TileWall || tile.Kind == TileHigh || tile.Kind == TileTunnel

	case TileCover, TileRamp, TilePlatform, TileHazard:
		// Shape-specific appearances must match exactly.

	default:
		valid = false

	}
	if valid && tile.Rotation[0] == 0 && tile.Rotation[2] == 0 && GridRotationY(tile.Rotation[1]) {
		return variant.Mesh, nil
	} else {
		return "", fmt.Errorf("levels.TileVariantMesh: Invalid variant %q for %s/%s tile %q with rotation %v", tile.Variant, style.ID, tile.Kind, tile.ID, tile.Rotation)
	}

}
