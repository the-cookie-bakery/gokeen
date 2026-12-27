package physics

import maths "gokeen/engine/mathematics"

func closestPointOnTriangle(p, a, b, c maths.Vec3) maths.Vec3 {

	ab := b.Sub(a)
	ac := c.Sub(a)
	ap := p.Sub(a)
	d1 := ab.Dot(ap)
	d2 := ac.Dot(ap)
	if (d1 <= 0 && d2 <= 0) == false {

		bp := p.Sub(b)
		d3 := ab.Dot(bp)
		d4 := ac.Dot(bp)
		if (d3 >= 0 && d4 <= d3) == false {

			vc := d1*d4 - d3*d2
			if vc <= 0 && d1 >= 0 && d3 <= 0 {

				v := d1 / (d1 - d3)
				return a.Add(ab.Scale(v))

			}
			cp := p.Sub(c)
			d5 := ab.Dot(cp)
			d6 := ac.Dot(cp)
			if (d6 >= 0 && d5 <= d6) == false {

				vb := d5*d2 - d1*d6
				if vb <= 0 && d2 >= 0 && d6 <= 0 {

					w := d2 / (d2 - d6)
					return a.Add(ac.Scale(w))

				}
				va := d3*d6 - d5*d4
				if va <= 0 && (d4-d3) >= 0 && (d5-d6) >= 0 {

					w := (d4 - d3) / ((d4 - d3) + (d5 - d6))
					return b.Add(c.Sub(b).Scale(w))

				}
				denom := 1 / (va + vb + vc)
				v := vb * denom
				w := vc * denom
				return a.Add(ab.Scale(v)).Add(ac.Scale(w))

			} else {
				return c
			}

		} else {
			return b
		}

	} else {
		return a
	}

}
