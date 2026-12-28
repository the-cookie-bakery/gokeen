package blenderasset

import "bytes"
import "crypto/sha256"
import "fmt"
import "gokeen/assets"
import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "image/png"
import "math"
import "sort"

// Compile converts a validated capture into runtime pack records. workDir is
// the temporary directory containing packed texture bytes from Extract.
func Compile(c *Capture, work_dir string) (*assets.Pack, error) {

	report := Lint(c)
	if report.HasErrors() == false {

		m, diags := ParseManifest(c)
		if len(diags) <= 0 {

			pack := assets.NewPack()
			asset := m.Asset
			style := m.Style
			category := m.Category
			group := m.Group
			meshID := assets.MeshID(m.MeshID)
			if meshID == "" {
				meshID = assets.MeshID(fmt.Sprintf("%s/mesh/%s/%s", style, category, group))
			}
			mesh_name := m.MeshName
			if mesh_name == "" {
				mesh_name = asset
			}

			// Skeleton.
			bones := []CaptureBone(nil)
			bone_index := make(map[string]int32)
			var skeletonID animations.SkeletonID
			if c.Armature != nil {

				skeletonID = animations.SkeletonID(m.SkeletonID)
				if skeletonID == "" {
					skeletonID = animations.SkeletonID(fmt.Sprintf("%s/skeleton/%s/%s", style, category, asset))
				}
				bones = c.Armature.Bones
				for i, b := range bones {
					bone_index[b.Name] = int32(i)
				}
				rest_eng := make([]maths.Mat4, len(bones))
				for i, b := range bones {
					rest_eng[i] = blenderMatrixToEngine(b.Matrix)
				}
				skel := animations.Skeleton{ID: skeletonID, Name: asset}
				for i, b := range bones {

					parent := int32(-1)
					if b.Parent != "" {

						p, ok := bone_index[b.Parent]
						if (ok == false || int(p) >= i) == false {
							parent = p
						} else {
							return nil, fmt.Errorf("blenderasset.Compile: Bone %q parent %q is invalid", b.Name, b.Parent)
						}

					}
					world := rest_eng[i]
					local := world
					if parent >= 0 {

						inv_parent, ok := rest_eng[parent].Inverse()
						if ok == true {
							local = inv_parent.Mul(world)
						} else {
							return nil, fmt.Errorf("blenderasset.Compile: Bone %q rest parent is singular", b.Name)
						}

					}
					inv_bind, ok := world.Inverse()
					if ok == true {
						skel.Bones = append(skel.Bones, animations.Bone{
							Name: b.Name, Parent: parent, Local: decomposeTRS(local), InverseBind: inv_bind,
						})
					} else {
						return nil, fmt.Errorf("blenderasset.Compile: Bone %q rest matrix is singular", b.Name)
					}

				}
				pack.Skeletons[skeletonID] = skel

			}

			// Materials and textures.
			mat_names := make([]string, 0, len(m.Materials))
			for name := range m.Materials {
				mat_names = append(mat_names, name)
			}
			sort.Strings(mat_names)
			material_i_ds := make(map[string]assets.MaterialID, len(mat_names))
			texture_id_for := func(img_name string) assets.TextureID {
				return assets.TextureID(fmt.Sprintf("%s/texture/%s/%s", style, category, img_name))
			}
			load_texture := func(img_name string) (assets.TextureID, error) {

				img, ok := c.Images[img_name]
				if ok == true {

					data, err := ReadPackedPNG(work_dir, img)
					if err == nil {

						cfg, err := png.DecodeConfig(bytes.NewReader(data))
						if err == nil {
							if cfg.Width != img.Width || cfg.Height != img.Height {
								return "", fmt.Errorf("blenderasset.Compile: Image %s dimensions changed during extraction", img_name)
							} else {

								tid := texture_id_for(img_name)
								if m.Metadata["texture_pool"] == "content" {

									// Repeated kit finishes remain packed in each editable
									// source, but merge under one stable ID at runtime.
									img_name = fmt.Sprintf("png_%x", sha256.Sum256(data))
									tid = texture_id_for(img_name)

								}
								pack.Textures[tid] = assets.Texture{
									ID: tid, Name: img_name, Width: uint32(cfg.Width), Height: uint32(cfg.Height),
									Format: assets.TextureFormatPNG, Data: data,
								}
								return tid, nil

							}
						} else {
							return "", fmt.Errorf("blenderasset.Compile: Image %s is not a valid PNG: %w", img_name, err)
						}

					} else {
						return "", fmt.Errorf("blenderasset.Compile: Read packed image %s: %w", img_name, err)
					}

				} else {
					return "", fmt.Errorf("blenderasset.Compile: Missing image %s", img_name)
				}

			}
			for _, name := range mat_names {

				mm := m.Materials[name]
				mid := assets.MaterialID(mm.ID)
				if mid == "" {
					mid = assets.MaterialID(fmt.Sprintf("%s/material/%s/%s", style, category, name))
				}
				material_i_ds[name] = mid
				var layers []assets.MaterialLayer
				if mm.Albedo != "" {

					tid, err := load_texture(mm.Albedo)
					if err == nil {
						layers = append(layers, assets.MaterialLayer{
							Texture: tid, UVSet: mm.AlbedoUVSet, Blend: parseBlend(mm.AlbedoBlend), Flags: mm.AlbedoFlags,
						})
					} else {
						return nil, err
					}

				}
				if mm.Surface != "" {

					tid, err := load_texture(mm.Surface)
					if err == nil {
						layers = append(layers, assets.MaterialLayer{
							Texture: tid, UVSet: 0, Blend: assets.BlendReplace, Flags: assets.MaterialLayerFlagSurface,
						})
					} else {
						return nil, err
					}

				}
				for _, extra := range mm.ExtraLayers {

					tid, err := load_texture(extra.Image)
					if err == nil {
						layers = append(layers, assets.MaterialLayer{
							Texture: tid, UVSet: extra.UVSet, Blend: parseBlend(extra.Blend), Flags: extra.Flags,
						})
					} else {
						return nil, err
					}

				}
				base_color := mm.BaseColor
				if base_color == [4]float32{} {
					base_color = [4]float32{1, 1, 1, 1}
				}
				if mm.AlphaMode == "" {
					mm.AlphaMode = "opaque"
				}
				alpha_mode := assets.AlphaOpaque
				switch mm.AlphaMode {

				case "mask":
					alpha_mode = assets.AlphaMask

				case "blend":
					alpha_mode = assets.AlphaBlend

				}
				cutoff := mm.AlphaCutoff
				if cutoff == 0 {
					cutoff = 0.5
				}
				mat_name := mm.Name
				if mat_name == "" {
					mat_name = name
				}
				pack.Materials[mid] = assets.Material{
					ID: mid, Name: mat_name, BaseColor: base_color, Specular: mm.Specular,
					Shininess: mm.Shininess, Emissive: mm.Emissive, AlphaMode: alpha_mode,
					AlphaCutoff: cutoff, DoubleSided: mm.DoubleSided, Layers: layers,
				}

			}

			// Mesh: merge export mesh objects and group indices into one submesh per
			// material, preserving deterministic object/material order.
			mesh := assets.Mesh{ID: meshID, Name: mesh_name, Skeleton: skeletonID}
			group_order := []string{}
			group_indices := map[string][]uint32{}
			for _, cm := range c.Meshes {

				if _, ok := group_indices[cm.Material]; ok == false {
					group_order = append(group_order, cm.Material)
				}
				base := uint32(len(mesh.Vertices))
				for _, v := range cm.Vertices {

					var bone_idx [4]uint8
					var weights [4]float32
					var sum float32
					if len(bones) > 0 {

						for i, g := range v.Groups {

							if i >= 4 {
								break
							}
							idx, ok := bone_index[g.Name]
							if ok == true {

								bone_idx[i] = uint8(idx)
								weights[i] = g.Weight
								sum += g.Weight

							} else {
								return nil, fmt.Errorf("blenderasset.Compile: Vertex references unknown bone %q", g.Name)
							}

						}
						if sum > 0 {
							if math.Abs(float64(sum)-1) > 1e-4 {
								for i := range weights {
									weights[i] /= sum
								}
							}
						} else {
							return nil, fmt.Errorf("blenderasset.Compile: Vertex in %s has zero weight", cm.Object)
						}

					}
					mesh.Vertices = append(mesh.Vertices, assets.Vertex{
						Position:    maths.V3(v.Position[0], v.Position[1], v.Position[2]),
						Normal:      maths.V3(v.Normal[0], v.Normal[1], v.Normal[2]),
						UV0:         maths.V2(v.UV0[0], v.UV0[1]),
						UV1:         maths.V2(v.UV1[0], v.UV1[1]),
						Color:       v.Color,
						BoneIndices: bone_idx,
						BoneWeights: weights,
					})

				}
				for _, idx := range cm.Indices {
					group_indices[cm.Material] = append(group_indices[cm.Material], base+idx)
				}

			}
			for _, mat_name := range group_order {

				indices := group_indices[mat_name]
				start := uint32(len(mesh.Indices))
				mesh.Indices = append(mesh.Indices, indices...)
				mid, ok := material_i_ds[mat_name]
				if ok == true {
					mesh.Submeshes = append(mesh.Submeshes, assets.Submesh{
						Material: mid, IndexStart: start, IndexCount: uint32(len(indices)),
					})
				} else {
					return nil, fmt.Errorf("blenderasset.Compile: Mesh references material %q without manifest entry", mat_name)
				}

			}
			if len(mesh.Vertices) > 0 {

				min := maths.V3(mesh.Vertices[0].Position.X, mesh.Vertices[0].Position.Y, mesh.Vertices[0].Position.Z)
				max := min
				for _, v := range mesh.Vertices[1:] {

					p := v.Position
					if p.X < min.X {
						min.X = p.X
					}
					if p.Y < min.Y {
						min.Y = p.Y
					}
					if p.Z < min.Z {
						min.Z = p.Z
					}
					if p.X > max.X {
						max.X = p.X
					}
					if p.Y > max.Y {
						max.Y = p.Y
					}
					if p.Z > max.Z {
						max.Z = p.Z
					}

				}
				mesh.Bounds = maths.NewAABB(min, max)

			}
			pack.Meshes[meshID] = mesh

			// Clips.
			type clipMeta struct {
				key string
				cm  ClipManifest
			}
			by_action := make(map[string][]clipMeta, len(m.Clips))
			for key, cm := range m.Clips {

				action := cm.Action
				if action == "" {
					action = asset + "_" + key
				}
				by_action[action] = append(by_action[action], clipMeta{key: key, cm: cm})

			}
			for action := range by_action {
				sort.Slice(by_action[action], func(i, j int) bool { return by_action[action][i].key < by_action[action][j].key })
			}
			for _, cc := range c.Clips {

				entries, ok := by_action[cc.Action]
				if ok == false {
					return nil, fmt.Errorf("blenderasset.Compile: Undeclared action %s reached compile", cc.Action)
				} else if len(bones) == 0 {
					return nil, fmt.Errorf("blenderasset.Compile: Clip %s has no armature", cc.Action)
				} else {
					for _, entry := range entries {

						clipID := animations.ClipID(entry.cm.ID)
						if clipID == "" {
							clipID = animations.ClipID(fmt.Sprintf("%s/clip/%s/%s_%s", style, category, asset, entry.key))
						}
						clip_name := entry.cm.Name
						if clip_name == "" {
							clip_name = entry.key
						}
						clip := animations.Clip{
							ID: clipID, Name: clip_name, Loop: entry.cm.Loop,
						}
						if len(cc.Frames) >= 2 {

							duration := (cc.End - cc.Start) / cc.FPS
							clip.Duration = float32(duration)
							tracks := make([]animations.BoneTrack, len(bones))
							for bi := range bones {
								tracks[bi] = animations.BoneTrack{Bone: int32(bi)}
							}
							prev_quat := make([]maths.Quat, len(bones))
							for fi, fr := range cc.Frames {

								time := float32((fr.Frame - cc.Start) / cc.FPS)
								world_eng := make([]maths.Mat4, len(bones))
								for bi := range bones {
									if bi < len(fr.Matrices) {
										world_eng[bi] = blenderMatrixToEngine(fr.Matrices[bi])
									} else {
										return nil, fmt.Errorf("blenderasset.Compile: Clip %s frame %d missing bone %d", cc.Action, fi, bi)
									}
								}
								for bi, b := range bones {

									world := world_eng[bi]
									local := world
									if b.Parent != "" {

										p := bone_index[b.Parent]
										inv_parent, ok := world_eng[p].Inverse()
										if ok == true {
											local = inv_parent.Mul(world)
										} else {
											return nil, fmt.Errorf("blenderasset.Compile: Clip %s bone %s parent singular", cc.Action, b.Name)
										}

									}
									tr := decomposeTRS(local)
									if fi > 0 && prev_quat[bi].LengthSquared() > 0 && prev_quat[bi].W*tr.Rotation.W+prev_quat[bi].X*tr.Rotation.X+prev_quat[bi].Y*tr.Rotation.Y+prev_quat[bi].Z*tr.Rotation.Z < 0 {
										tr.Rotation = maths.Quat{W: -tr.Rotation.W, X: -tr.Rotation.X, Y: -tr.Rotation.Y, Z: -tr.Rotation.Z}
									}
									prev_quat[bi] = tr.Rotation
									tracks[bi].Position = append(tracks[bi].Position, animations.VectorKey{Time: time, Value: tr.Position})
									tracks[bi].Scale = append(tracks[bi].Scale, animations.VectorKey{Time: time, Value: tr.Scale})
									tracks[bi].Rotation = append(tracks[bi].Rotation, animations.QuatKey{Time: time, Value: tr.Rotation})

								}

							}
							for i := range tracks {
								clip.Tracks = append(clip.Tracks, tracks[i])
							}
							pack.Clips[clip.ID] = clip

						} else {
							return nil, fmt.Errorf("blenderasset.Compile: Clip %s has fewer than two frames", cc.Action)
						}

					}

				}

			}
			if err := pack.Validate(); err == nil {
				return pack, nil
			} else {
				return nil, fmt.Errorf("blenderasset.Compile: Compiled asset %s is invalid: %w", asset, err)
			}

		} else {
			return nil, fmt.Errorf("blenderasset.Compile: Asset %s manifest invalid: %v", c.Asset, diags)
		}

	} else {
		return nil, fmt.Errorf("blenderasset.Compile: Asset %s failed lint:%s", c.Asset, report.Error())
	}

}

const assetsBlendInvalid = assets.BlendMode(255)

// blenderToEngine maps Blender coordinates (X right, Y back, Z up) to engine
// coordinates (X right, Y up, Z front).
var blenderToEngine = [16]float64{
	1, 0, 0, 0,
	0, 0, 1, 0,
	0, -1, 0, 0,
	0, 0, 0, 1,
}

var engineToBlender = [16]float64{
	1, 0, 0, 0,
	0, 0, -1, 0,
	0, 1, 0, 0,
	0, 0, 0, 1,
}
