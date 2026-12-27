package assets

import "encoding/json"
import "fmt"
import "sort"

func encodeSections(p *Pack) ([]section, error) {

	var sections []section
	if len(p.Meshes) > 0 {

		e := &encoder{}
		ids := sortedMeshIDs(p.Meshes)
		e.u32(uint32(len(ids)))
		for _, id := range ids {
			encodeMesh(e, p.Meshes[id])
		}
		if e.err == nil {
			sections = append(sections, section{id: sectionMeshes, payload: e.buf})
		} else {
			return nil, e.err
		}

	}
	if len(p.Materials) > 0 {

		e := &encoder{}
		ids := sortedMaterialIDs(p.Materials)
		e.u32(uint32(len(ids)))
		for _, id := range ids {
			encodeMaterial(e, p.Materials[id])
		}
		sections = append(sections, section{id: sectionMaterials, payload: e.buf})

	}
	if len(p.Textures) > 0 {

		e := &encoder{}
		ids := sortedTextureIDs(p.Textures)
		e.u32(uint32(len(ids)))
		for _, id := range ids {
			encodeTexture(e, p.Textures[id])
		}
		sections = append(sections, section{id: sectionTextures, payload: e.buf})

	}
	if len(p.Skeletons) > 0 {

		e := &encoder{}
		ids := sortedSkeletonIDs(p.Skeletons)
		e.u32(uint32(len(ids)))
		for _, id := range ids {
			encodeSkeleton(e, p.Skeletons[id])
		}
		sections = append(sections, section{id: sectionSkeletons, payload: e.buf})

	}
	if len(p.Clips) > 0 {

		e := &encoder{}
		ids := sortedClipIDs(p.Clips)
		e.u32(uint32(len(ids)))
		for _, id := range ids {
			encodeClip(e, p.Clips[id])
		}
		sections = append(sections, section{id: sectionClips, payload: e.buf})

	}
	if len(p.Audio) > 0 {

		e := &encoder{}
		ids := sortedAudioIDs(p.Audio)
		e.u32(uint32(len(ids)))
		for _, id := range ids {
			encodeAudio(e, p.Audio[id])
		}
		sections = append(sections, section{id: sectionAudio, payload: e.buf})

	}
	if len(p.Styles) > 0 {

		ids := make([]string, 0, len(p.Styles))
		for id := range p.Styles {
			ids = append(ids, string(id))
		}
		sort.Strings(ids)
		styles := make([]Style, 0, len(ids))
		for _, id := range ids {
			styles = append(styles, p.Styles[StyleID(id)])
		}
		payload, err := json.Marshal(styles)
		if err == nil {
			sections = append(sections, section{id: sectionStyles, payload: payload})
		} else {
			return nil, fmt.Errorf("assets.EncodeSections: Encode styles: %w", err)
		}

	}
	return sections, nil

}
