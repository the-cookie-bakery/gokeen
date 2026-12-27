package editor

import maths "gokeen/engine/mathematics"
import "gokeen/engine/ui"

// drawFilledBox draws translucent projected cube faces followed by a crisp
// wireframe outline. Used for the hovered grid tile highlight and entity
// placement ghost.
func drawFilledBox(b *ui.Batch, vp maths.Mat4, cam_pos, forward maths.Vec3, w, h float32, center, size maths.Vec3, face_color, edge_color ui.Color) {

	if size.X <= 0 || size.Y <= 0 || size.Z <= 0 {
		return
	}
	corners := boxCorners(center, size)
	var pts [8][2]float32
	var ok [8]bool
	for i, c := range corners {
		pts[i][0], pts[i][1], ok[i] = projectWorld(vp, cam_pos, forward, c, w, h)
	}
	// Draw the far/back faces first, then near/top faces so the translucent
	// overlap reads as a solid block from most angles.
	faces := [6][4]int{
		{4, 5, 6, 7}, // top
		{0, 1, 5, 4}, // -Z
		{3, 2, 6, 7}, // +Z
		{0, 3, 7, 4}, // -X
		{1, 2, 6, 5}, // +X
		{0, 1, 2, 3}, // bottom
	}
	for _, f := range faces {
		if ok[f[0]] && ok[f[1]] && ok[f[2]] && ok[f[3]] {
			b.Quad(pts[f[0]], pts[f[1]], pts[f[2]], pts[f[3]], face_color)
		}
	}
	edges := [12][2]int{
		{0, 1}, {1, 2}, {2, 3}, {3, 0},
		{4, 5}, {5, 6}, {6, 7}, {7, 4},
		{0, 4}, {1, 5}, {2, 6}, {3, 7},
	}
	for _, e := range edges {
		if ok[e[0]] && ok[e[1]] {
			b.Line(pts[e[0]][0], pts[e[0]][1], pts[e[1]][0], pts[e[1]][1], 2, edge_color)
		}
	}

}
