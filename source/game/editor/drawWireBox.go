package editor

import maths "gokeen/engine/mathematics"
import "gokeen/engine/ui"

func drawWireBox(b *ui.Batch, vp maths.Mat4, cam_pos, forward maths.Vec3, w, h float32, center, size maths.Vec3, color ui.Color) {

	if size.X <= 0 && size.Y <= 0 && size.Z <= 0 {
		return
	}
	corners := boxCorners(center, size)
	edges := [12][2]int{
		{0, 1}, {1, 2}, {2, 3}, {3, 0},
		{4, 5}, {5, 6}, {6, 7}, {7, 4},
		{0, 4}, {1, 5}, {2, 6}, {3, 7},
	}
	var pts [8][2]float32
	var ok [8]bool
	for i, c := range corners {
		pts[i][0], pts[i][1], ok[i] = projectWorld(vp, cam_pos, forward, c, w, h)
	}
	for _, e := range edges {
		if ok[e[0]] && ok[e[1]] {
			b.Line(pts[e[0]][0], pts[e[0]][1], pts[e[1]][0], pts[e[1]][1], 1.5, color)
		}
	}

}
