package arena

import "sort"

func visiblePortalLinks(cam portalCameraPose, links []portalLinkDef) []portalLinkDef {

	type candidate struct {
		link portalLinkDef
		dist float32
	}
	var out []candidate
	for _, l := range links {

		if portalInFrustum(cam.vp, l) == false {
			continue
		}
		out = append(out, candidate{link: l, dist: cam.eye.Distance(l.center)})

	}
	sort.Slice(out, func(i, j int) bool { return out[i].dist < out[j].dist })
	links_out := make([]portalLinkDef, len(out))
	for i := range out {
		links_out[i] = out[i].link
	}
	return links_out

}
