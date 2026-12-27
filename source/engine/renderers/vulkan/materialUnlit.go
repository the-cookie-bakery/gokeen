package vulkan

func materialUnlit(mat renderMaterial) bool {

	for _, layer := range mat.Layers {

		if layer.Flags&renderMaterialLayerFlagUnlit != 0 {

			return true

		}

	}
	return false

}
