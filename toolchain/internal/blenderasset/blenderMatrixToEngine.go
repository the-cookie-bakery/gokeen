package blenderasset

import maths "gokeen/engine/mathematics"

func blenderMatrixToEngine(raw []float64) maths.Mat4 {

	if len(raw) == 16 {

		var m [16]float64
		copy(m[:], raw)
		me := mulRow4(mulRow4(blenderToEngine, m), engineToBlender)
		var out maths.Mat4
		for col := 0; col < 4; col++ {
			for row := 0; row < 4; row++ {
				out[col*4+row] = float32(me[row*4+col])
			}
		}
		return out

	} else {
		return maths.M4Identity()
	}

}
