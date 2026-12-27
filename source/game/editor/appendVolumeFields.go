package editor

import "gokeen/levels"

func appendVolumeFields(fields []editorField, v levels.VolumeProps) []editorField {

	size, radius := v.ResolveVolume(levels.Vec3{2, 3, 2})
	return append(fields,
		editorField{Key: "size_x", Label: "TRIGGER SIZE X", Value: fmtFloat(size[0]), Kind: edFieldFloat},
		editorField{Key: "size_y", Label: "TRIGGER SIZE Y", Value: fmtFloat(size[1]), Kind: edFieldFloat},
		editorField{Key: "size_z", Label: "TRIGGER SIZE Z", Value: fmtFloat(size[2]), Kind: edFieldFloat},
		editorField{Key: "radius", Label: "TRIGGER RADIUS (0 = BOX)", Value: fmtFloat(radius), Kind: edFieldFloat},
	)

}
