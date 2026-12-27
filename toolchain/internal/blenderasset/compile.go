package blenderasset

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"sort"

	"gokeen/assets"
	"gokeen/engine/animations"
	maths "gokeen/engine/mathematics"
)

const assetsBlendInvalid = assets.BlendMode(255)

func parseBlend(v string) assets.BlendMode {
	switch v {
	case "", "replace":
		return assets.BlendReplace
	case "alpha":
		return assets.BlendAlpha
	case "multiply":
		return assets.BlendMultiply
	case "add":
		return assets.BlendAdd
	case "multiply2":
		return assets.BlendMultiply2
	default:
		return assetsBlendInvalid
	}
}

// Compile converts a validated capture into runtime pack records. workDir is
// the temporary directory containing packed texture bytes from Extract.
func Compile(c *Capture, workDir string) (*assets.Pack, error) {
	report := Lint(c)
	if report.HasErrors() {
		return nil, fmt.Errorf("asset %s failed lint:%s", c.Asset, report.Error())
	}
	m, diags := ParseManifest(c)
	if len(diags) > 0 {
		return nil, fmt.Errorf("asset %s manifest invalid: %v", c.Asset, diags)
	}
	pack := assets.NewPack()
	asset := m.Asset
	style := m.Style
	category := m.Category
	group := m.Group
	meshID := assets.MeshID(m.MeshID)
	if meshID == "" {
		meshID = assets.MeshID(fmt.Sprintf("%s/mesh/%s/%s", style, category, group))
	}
	meshName := m.MeshName
	if meshName == "" {
		meshName = asset
	}

	// Skeleton.
	bones := []CaptureBone(nil)
	boneIndex := make(map[string]int32)
	var skeletonID animations.SkeletonID
	if c.Armature != nil {
		skeletonID = animations.SkeletonID(m.SkeletonID)
		if skeletonID == "" {
			skeletonID = animations.SkeletonID(fmt.Sprintf("%s/skeleton/%s/%s", style, category, asset))
		}
		bones = c.Armature.Bones
		for i, b := range bones {
			boneIndex[b.Name] = int32(i)
		}
		restEng := make([]maths.Mat4, len(bones))
		for i, b := range bones {
			restEng[i] = blenderMatrixToEngine(b.Matrix)
		}
		skel := animations.Skeleton{ID: skeletonID, Name: asset}
		for i, b := range bones {
			parent := int32(-1)
			if b.Parent != "" {
				p, ok := boneIndex[b.Parent]
				if !ok || int(p) >= i {
					return nil, fmt.Errorf("bone %q parent %q is invalid", b.Name, b.Parent)
				}
				parent = p
			}
			world := restEng[i]
			local := world
			if parent >= 0 {
				invParent, ok := restEng[parent].Inverse()
				if !ok {
					return nil, fmt.Errorf("bone %q rest parent is singular", b.Name)
				}
				local = invParent.Mul(world)
			}
			invBind, ok := world.Inverse()
			if !ok {
				return nil, fmt.Errorf("bone %q rest matrix is singular", b.Name)
			}
			skel.Bones = append(skel.Bones, animations.Bone{
				Name: b.Name, Parent: parent, Local: decomposeTRS(local), InverseBind: invBind,
			})
		}
		pack.Skeletons[skeletonID] = skel
	}

	// Materials and textures.
	matNames := make([]string, 0, len(m.Materials))
	for name := range m.Materials {
		matNames = append(matNames, name)
	}
	sort.Strings(matNames)
	materialIDs := make(map[string]assets.MaterialID, len(matNames))
	textureIDFor := func(imgName string) assets.TextureID {
		return assets.TextureID(fmt.Sprintf("%s/texture/%s/%s", style, category, imgName))
	}
	loadTexture := func(imgName string) (assets.TextureID, error) {
		img, ok := c.Images[imgName]
		if !ok {
			return "", fmt.Errorf("missing image %s", imgName)
		}
		data, err := ReadPackedPNG(workDir, img)
		if err != nil {
			return "", fmt.Errorf("read packed image %s: %w", imgName, err)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return "", fmt.Errorf("image %s is not a valid PNG: %w", imgName, err)
		}
		if cfg.Width != img.Width || cfg.Height != img.Height {
			return "", fmt.Errorf("image %s dimensions changed during extraction", imgName)
		}
		tid := textureIDFor(imgName)
		pack.Textures[tid] = assets.Texture{
			ID: tid, Name: imgName, Width: uint32(cfg.Width), Height: uint32(cfg.Height),
			Format: assets.TextureFormatPNG, Data: data,
		}
		return tid, nil
	}
	for _, name := range matNames {
		mm := m.Materials[name]
		mid := assets.MaterialID(mm.ID)
		if mid == "" {
			mid = assets.MaterialID(fmt.Sprintf("%s/material/%s/%s", style, category, name))
		}
		materialIDs[name] = mid
		var layers []assets.MaterialLayer
		if mm.Albedo != "" {
			tid, err := loadTexture(mm.Albedo)
			if err != nil {
				return nil, err
			}
			layers = append(layers, assets.MaterialLayer{
				Texture: tid, UVSet: mm.AlbedoUVSet, Blend: parseBlend(mm.AlbedoBlend), Flags: mm.AlbedoFlags,
			})
		}
		if mm.Surface != "" {
			tid, err := loadTexture(mm.Surface)
			if err != nil {
				return nil, err
			}
			layers = append(layers, assets.MaterialLayer{
				Texture: tid, UVSet: 0, Blend: assets.BlendReplace, Flags: assets.MaterialLayerFlagSurface,
			})
		}
		for _, extra := range mm.ExtraLayers {
			tid, err := loadTexture(extra.Image)
			if err != nil {
				return nil, err
			}
			layers = append(layers, assets.MaterialLayer{
				Texture: tid, UVSet: extra.UVSet, Blend: parseBlend(extra.Blend), Flags: extra.Flags,
			})
		}
		baseColor := mm.BaseColor
		if baseColor == [4]float32{} {
			baseColor = [4]float32{1, 1, 1, 1}
		}
		if mm.AlphaMode == "" {
			mm.AlphaMode = "opaque"
		}
		alphaMode := assets.AlphaOpaque
		switch mm.AlphaMode {
		case "mask":
			alphaMode = assets.AlphaMask
		case "blend":
			alphaMode = assets.AlphaBlend
		}
		cutoff := mm.AlphaCutoff
		if cutoff == 0 {
			cutoff = 0.5
		}
		matName := mm.Name
		if matName == "" {
			matName = name
		}
		pack.Materials[mid] = assets.Material{
			ID: mid, Name: matName, BaseColor: baseColor, Specular: mm.Specular,
			Shininess: mm.Shininess, Emissive: mm.Emissive, AlphaMode: alphaMode,
			AlphaCutoff: cutoff, DoubleSided: mm.DoubleSided, Layers: layers,
		}
	}

	// Mesh: merge export mesh objects and group indices into one submesh per
	// material, preserving deterministic object/material order.
	mesh := assets.Mesh{ID: meshID, Name: meshName, Skeleton: skeletonID}
	groupOrder := []string{}
	groupIndices := map[string][]uint32{}
	for _, cm := range c.Meshes {
		if _, ok := groupIndices[cm.Material]; !ok {
			groupOrder = append(groupOrder, cm.Material)
		}
		base := uint32(len(mesh.Vertices))
		for _, v := range cm.Vertices {
			var boneIdx [4]uint8
			var weights [4]float32
			var sum float32
			if len(bones) > 0 {
				for i, g := range v.Groups {
					if i >= 4 {
						break
					}
					idx, ok := boneIndex[g.Name]
					if !ok {
						return nil, fmt.Errorf("vertex references unknown bone %q", g.Name)
					}
					boneIdx[i] = uint8(idx)
					weights[i] = g.Weight
					sum += g.Weight
				}
				if sum <= 0 {
					return nil, fmt.Errorf("vertex in %s has zero weight", cm.Object)
				}
				if math.Abs(float64(sum)-1) > 1e-4 {
					for i := range weights {
						weights[i] /= sum
					}
				}
			}
			mesh.Vertices = append(mesh.Vertices, assets.Vertex{
				Position:    maths.V3(v.Position[0], v.Position[1], v.Position[2]),
				Normal:      maths.V3(v.Normal[0], v.Normal[1], v.Normal[2]),
				UV0:         maths.V2(v.UV0[0], v.UV0[1]),
				UV1:         maths.V2(v.UV1[0], v.UV1[1]),
				Color:       v.Color,
				BoneIndices: boneIdx,
				BoneWeights: weights,
			})
		}
		for _, idx := range cm.Indices {
			groupIndices[cm.Material] = append(groupIndices[cm.Material], base+idx)
		}
	}
	for _, matName := range groupOrder {
		indices := groupIndices[matName]
		start := uint32(len(mesh.Indices))
		mesh.Indices = append(mesh.Indices, indices...)
		mid, ok := materialIDs[matName]
		if !ok {
			return nil, fmt.Errorf("mesh references material %q without manifest entry", matName)
		}
		mesh.Submeshes = append(mesh.Submeshes, assets.Submesh{
			Material: mid, IndexStart: start, IndexCount: uint32(len(indices)),
		})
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
	byAction := make(map[string]clipMeta, len(m.Clips))
	for key, cm := range m.Clips {
		action := cm.Action
		if action == "" {
			action = asset + "_" + key
		}
		byAction[action] = clipMeta{key: key, cm: cm}
	}
	for _, cc := range c.Clips {
		entry, ok := byAction[cc.Action]
		if !ok {
			return nil, fmt.Errorf("undeclared action %s reached compile", cc.Action)
		}
		if len(bones) == 0 {
			return nil, fmt.Errorf("clip %s has no armature", cc.Action)
		}
		clipID := animations.ClipID(entry.cm.ID)
		if clipID == "" {
			clipID = animations.ClipID(fmt.Sprintf("%s/clip/%s/%s", style, category, cc.Action))
		}
		clipName := entry.cm.Name
		if clipName == "" {
			clipName = cc.Action
		}
		clip := animations.Clip{
			ID: clipID, Name: clipName, Loop: entry.cm.Loop,
		}
		if len(cc.Frames) < 2 {
			return nil, fmt.Errorf("clip %s has fewer than two frames", cc.Action)
		}
		duration := (cc.End - cc.Start) / cc.FPS
		clip.Duration = float32(duration)
		tracks := make([]animations.BoneTrack, len(bones))
		for bi := range bones {
			tracks[bi] = animations.BoneTrack{Bone: int32(bi)}
		}
		prevQuat := make([]maths.Quat, len(bones))
		for fi, fr := range cc.Frames {
			time := float32((fr.Frame - cc.Start) / cc.FPS)
			worldEng := make([]maths.Mat4, len(bones))
			for bi := range bones {
				if bi < len(fr.Matrices) {
					worldEng[bi] = blenderMatrixToEngine(fr.Matrices[bi])
				} else {
					return nil, fmt.Errorf("clip %s frame %d missing bone %d", cc.Action, fi, bi)
				}
			}
			for bi, b := range bones {
				world := worldEng[bi]
				local := world
				if b.Parent != "" {
					p := boneIndex[b.Parent]
					invParent, ok := worldEng[p].Inverse()
					if !ok {
						return nil, fmt.Errorf("clip %s bone %s parent singular", cc.Action, b.Name)
					}
					local = invParent.Mul(world)
				}
				tr := decomposeTRS(local)
				if fi > 0 && prevQuat[bi].LengthSquared() > 0 && prevQuat[bi].W*tr.Rotation.W+prevQuat[bi].X*tr.Rotation.X+prevQuat[bi].Y*tr.Rotation.Y+prevQuat[bi].Z*tr.Rotation.Z < 0 {
					tr.Rotation = maths.Quat{W: -tr.Rotation.W, X: -tr.Rotation.X, Y: -tr.Rotation.Y, Z: -tr.Rotation.Z}
				}
				prevQuat[bi] = tr.Rotation
				tracks[bi].Position = append(tracks[bi].Position, animations.VectorKey{Time: time, Value: tr.Position})
				tracks[bi].Scale = append(tracks[bi].Scale, animations.VectorKey{Time: time, Value: tr.Scale})
				tracks[bi].Rotation = append(tracks[bi].Rotation, animations.QuatKey{Time: time, Value: tr.Rotation})
			}
		}
		for i := range tracks {
			clip.Tracks = append(clip.Tracks, tracks[i])
		}
		pack.Clips[clip.ID] = clip
	}
	if err := pack.Validate(); err != nil {
		return nil, fmt.Errorf("compiled asset %s is invalid: %w", asset, err)
	}
	return pack, nil
}

// MergeInto adds all entries from src to dst, replacing matching IDs.
func MergeInto(dst, src *assets.Pack) {
	for id, v := range src.Meshes {
		dst.Meshes[id] = v
	}
	for id, v := range src.Materials {
		dst.Materials[id] = v
	}
	for id, v := range src.Textures {
		dst.Textures[id] = v
	}
	for id, v := range src.Skeletons {
		dst.Skeletons[id] = v
	}
	for id, v := range src.Clips {
		dst.Clips[id] = v
	}
	for id, v := range src.Audio {
		dst.Audio[id] = v
	}
	for id, v := range src.Styles {
		dst.Styles[id] = v
	}
}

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

func blenderMatrixToEngine(raw []float64) maths.Mat4 {
	if len(raw) != 16 {
		return maths.M4Identity()
	}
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
}

func mulRow4(a, b [16]float64) [16]float64 {
	var r [16]float64
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			var sum float64
			for k := 0; k < 4; k++ {
				sum += a[row*4+k] * b[k*4+col]
			}
			r[row*4+col] = sum
		}
	}
	return r
}

func decomposeTRS(m maths.Mat4) maths.Transform {
	tr := maths.IdentityTransform()
	tr.Position = maths.V3(m[12], m[13], m[14])
	sx := vecLen(maths.V3(m[0], m[1], m[2]))
	sy := vecLen(maths.V3(m[4], m[5], m[6]))
	sz := vecLen(maths.V3(m[8], m[9], m[10]))
	if sx < 1e-8 || sy < 1e-8 || sz < 1e-8 {
		return tr
	}
	tr.Scale = maths.V3(sx, sy, sz)
	r00, r10, r20 := m[0]/sx, m[1]/sx, m[2]/sx
	r01, r11, r21 := m[4]/sy, m[5]/sy, m[6]/sy
	r02, r12, r22 := m[8]/sz, m[9]/sz, m[10]/sz
	trace := r00 + r11 + r22
	var q maths.Quat
	switch {
	case trace > 0:
		s := float32(math.Sqrt(float64(trace+1)) * 2)
		q.W = 0.25 * s
		q.X = (r21 - r12) / s
		q.Y = (r02 - r20) / s
		q.Z = (r10 - r01) / s
	case r00 > r11 && r00 > r22:
		s := float32(math.Sqrt(float64(1+r00-r11-r22)) * 2)
		q.W = (r21 - r12) / s
		q.X = 0.25 * s
		q.Y = (r01 + r10) / s
		q.Z = (r02 + r20) / s
	case r11 > r22:
		s := float32(math.Sqrt(float64(1+r11-r00-r22)) * 2)
		q.W = (r02 - r20) / s
		q.X = (r01 + r10) / s
		q.Y = 0.25 * s
		q.Z = (r12 + r21) / s
	default:
		s := float32(math.Sqrt(float64(1+r22-r00-r11)) * 2)
		q.W = (r10 - r01) / s
		q.X = (r02 + r20) / s
		q.Y = (r12 + r21) / s
		q.Z = 0.25 * s
	}
	tr.Rotation = q.Normalize()
	return tr
}

func vecLen(v maths.Vec3) float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z)))
}
