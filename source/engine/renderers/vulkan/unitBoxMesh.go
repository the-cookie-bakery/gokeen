package vulkan

func unitBoxMesh(id renderMeshID) renderMesh {

	faces := []struct {
		normal  mathsVec3
		corners [4]mathsVec3
	}{
		{mathsV3(0, 0, 1), [4]mathsVec3{mathsV3(-.5, -.5, .5), mathsV3(.5, -.5, .5), mathsV3(.5, .5, .5), mathsV3(-.5, .5, .5)}},
		{mathsV3(0, 0, -1), [4]mathsVec3{mathsV3(.5, -.5, -.5), mathsV3(-.5, -.5, -.5), mathsV3(-.5, .5, -.5), mathsV3(.5, .5, -.5)}},
		{mathsV3(1, 0, 0), [4]mathsVec3{mathsV3(.5, -.5, .5), mathsV3(.5, -.5, -.5), mathsV3(.5, .5, -.5), mathsV3(.5, .5, .5)}},
		{mathsV3(-1, 0, 0), [4]mathsVec3{mathsV3(-.5, -.5, -.5), mathsV3(-.5, -.5, .5), mathsV3(-.5, .5, .5), mathsV3(-.5, .5, -.5)}},
		{mathsV3(0, 1, 0), [4]mathsVec3{mathsV3(-.5, .5, .5), mathsV3(.5, .5, .5), mathsV3(.5, .5, -.5), mathsV3(-.5, .5, -.5)}},
		{mathsV3(0, -1, 0), [4]mathsVec3{mathsV3(-.5, -.5, -.5), mathsV3(.5, -.5, -.5), mathsV3(.5, -.5, .5), mathsV3(-.5, -.5, .5)}},
	}
	mesh := renderMesh{ID: id, Name: "Runtime Solid Box"}
	uvs := [4]mathsVec2{mathsV2(0, 1), mathsV2(1, 1), mathsV2(1, 0), mathsV2(0, 0)}
	for _, f := range faces {

		base := uint32(len(mesh.Vertices))
		for i, c := range f.corners {
			mesh.Vertices = append(mesh.Vertices, renderVertex{
				Position: c, Normal: f.normal, UV0: uvs[i], UV1: uvs[i],
				Color: [4]uint8{255, 255, 255, 255},
			})
		}
		mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)

	}
	mesh.Submeshes = []renderSubmesh{{IndexStart: 0, IndexCount: uint32(len(mesh.Indices))}}
	return mesh

}
