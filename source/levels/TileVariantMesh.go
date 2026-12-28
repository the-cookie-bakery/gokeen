package levels

import "fmt"

// TileVariantMesh resolves authored appearances compatible with the gameplay shape.
func TileVariantMesh(style string, tile TileSpec) (string, error) {

	valid := false
	if style == "keen1" {
		switch tile.Variant {

		case "mars_rock", "mars_rock_top", "mars_rock_edge", "pyramid_cyan", "pyramid_red",
			"crystal_purple", "metal_blue", "metal_purple", "ice_solid", "ice_brick":
			valid = tile.Kind == TileFloor || tile.Kind == TileWall || tile.Kind == TileHigh || tile.Kind == TileTunnel

		case "bridge_red", "platform_purple":
			valid = tile.Kind == TilePlatform

		case "column_shaft", "beam_diamond", "ice_icicle":
			valid = tile.Kind == TileCover

		}
	}
	if valid && tile.Rotation[0] == 0 && tile.Rotation[2] == 0 && GridRotationY(tile.Rotation[1]) {
		return style + "/mesh/block/" + tile.Variant, nil
	} else {
		return "", fmt.Errorf("levels.TileVariantMesh: Invalid variant %q for %s/%s tile %q with rotation %v", tile.Variant, style, tile.Kind, tile.ID, tile.Rotation)
	}

}
