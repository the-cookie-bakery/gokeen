package presentation

import "gokeen/assets"
import "gokeen/engine/animations"
import "gokeen/engine/render"

// AssetResources adapts the game asset store to the engine-neutral render
// resource interface.
type AssetResources struct {
	Store  *assets.Store
	Meshes map[render.MeshID]render.Mesh
}

// Mesh converts and returns one mesh resource.
func (r AssetResources) Mesh(id render.MeshID) (render.Mesh, error) {

	if mesh, ok := r.Meshes[id]; ok == true {
		return mesh, nil
	} else {

		mesh, err := r.Store.Mesh(assets.MeshID(id))
		if err == nil {
			return r.convertMesh(mesh), nil
		} else {
			return render.Mesh{}, err
		}

	}

}

func (r AssetResources) convertMesh(mesh assets.Mesh) render.Mesh {

	out := render.Mesh{
		ID:       render.MeshID(mesh.ID),
		Name:     mesh.Name,
		Bounds:   mesh.Bounds,
		Skeleton: mesh.Skeleton,
	}
	out.Vertices = make([]render.Vertex, len(mesh.Vertices))
	for i, vertex := range mesh.Vertices {

		out.Vertices[i] = render.Vertex{
			Position:    vertex.Position,
			Normal:      vertex.Normal,
			UV0:         vertex.UV0,
			UV1:         vertex.UV1,
			Color:       vertex.Color,
			BoneIndices: vertex.BoneIndices,
			BoneWeights: vertex.BoneWeights,
		}
	}

	out.Indices = append([]uint32(nil), mesh.Indices...)
	out.Submeshes = make([]render.Submesh, len(mesh.Submeshes))
	for i, submesh := range mesh.Submeshes {

		out.Submeshes[i] = render.Submesh{
			Material:   render.MaterialID(submesh.Material),
			IndexStart: submesh.IndexStart,
			IndexCount: submesh.IndexCount,
		}
	}

	return out

}

// Material converts and returns one material resource.
func (r AssetResources) Material(id render.MaterialID) (render.Material, error) {

	material, err := r.Store.Material(assets.MaterialID(id))
	if err == nil {

		out := render.Material{
			ID:        render.MaterialID(material.ID),
			Name:      material.Name,
			BaseColor: material.BaseColor,
			Specular:  material.Specular,
			Shininess: material.Shininess,
			Emissive:  material.Emissive,
		}
		out.Layers = make([]render.MaterialLayer, len(material.Layers))
		for i, layer := range material.Layers {

			out.Layers[i] = render.MaterialLayer{
				Texture: render.TextureID(layer.Texture),
				UVSet:   layer.UVSet,
				Blend:   render.BlendMode(layer.Blend),
				Flags:   layer.Flags,
			}
		}

		return out, nil

	} else {
		return render.Material{}, err
	}

}

// Texture converts and returns one texture resource.
func (r AssetResources) Texture(id render.TextureID) (render.Texture, error) {

	texture, err := r.Store.Texture(assets.TextureID(id))
	if err == nil {
		return render.Texture{
			ID:     render.TextureID(texture.ID),
			Name:   texture.Name,
			Width:  texture.Width,
			Height: texture.Height,
			Format: render.TextureFormat(texture.Format),
			Data:   texture.Data,
		}, nil
	} else {
		return render.Texture{}, err
	}

}

// Skeleton returns one animation skeleton.
func (r AssetResources) Skeleton(id animations.SkeletonID) (animations.Skeleton, error) {
	return r.Store.Skeleton(id)
}

// Clip returns one animation clip.
func (r AssetResources) Clip(id animations.ClipID) (animations.Clip, error) {
	return r.Store.Clip(id)
}
