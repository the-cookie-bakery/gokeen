package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"unsafe"

	"gokeen/assets"
	"gokeen/engine/mathematics"
	"gokeen/levels"
	"gokeen/shaders"
)

type gpuTexture struct {
	image   C.VkImage
	memory  C.VkDeviceMemory
	view    C.VkImageView
	sampler C.VkSampler
}

type gpuMesh struct {
	vertexBuffer C.VkBuffer
	vertexMemory C.VkDeviceMemory
	indexBuffer  C.VkBuffer
	indexMemory  C.VkDeviceMemory
	indexCount   uint32
}

type gpuMaterial struct {
	descriptorSet C.VkDescriptorSet
	baseColor     [4]float32
	parameters    [4]float32
	emissive      [4]float32
	// Texture handles are retained so portal view passes can build descriptor
	// variants that differ only in the scene uniform buffer.
	baseView        C.VkImageView
	baseSampler     C.VkSampler
	lightmapView    C.VkImageView
	lightmapSampler C.VkSampler
	portalSets      []C.VkDescriptorSet
}

type drawItem struct {
	mesh       *gpuMesh
	material   *gpuMaterial
	model      maths.Mat4
	indexStart uint32
	indexCount uint32
	flash      float32
}

type MeshInstance struct {
	draws      []drawItem
	overlay    bool
	portalOnly bool
}

// SetPortalOnly hides the instance in the main view while still rendering it
// inside portal views (used for the local first-person body/gun reflection).
func (m *MeshInstance) SetPortalOnly(portalOnly bool) {
	if m != nil {
		m.portalOnly = portalOnly
	}
}

// SetOverlay draws this instance after opaque geometry with depth testing
// disabled, so it is never clipped by nearby world geometry (viewmodels).
func (m *MeshInstance) SetOverlay(overlay bool) {
	if m != nil {
		m.overlay = overlay
	}
}

func (m *MeshInstance) SetTransform(model maths.Mat4) {
	if m == nil {
		return
	}
	for i := range m.draws {
		m.draws[i].model = model
	}
}

// SetFlash sets a per-instance hit flash amount in [0,1].
func (m *MeshInstance) SetFlash(flash float32) {
	if m == nil {
		return
	}
	for i := range m.draws {
		m.draws[i].flash = flash
	}
}

const maxSceneLights = 32

type gpuLight struct {
	PosRadius      [4]float32 // xyz position, w radius
	ColorIntensity [4]float32 // rgb color * intensity
	DirType        [4]float32 // xyz spot direction, w 0=point 1=spot
	Cone           [4]float32 // x cos(inner), y cos(outer)
}

// DynamicLight is a transient world light (muzzle flash, impacts, etc.).
type DynamicLight struct {
	Position  maths.Vec3
	Color     [3]float32
	Radius    float32
	Intensity float32
}

type sceneUniforms struct {
	ViewProjection maths.Mat4
	CameraPosition [4]float32
	LightDirection [4]float32
	LightColor     [4]float32
	AmbientColor   [4]float32
	FogColor       [4]float32
	FogParams      [4]float32 // x=start, y=end, w=enabled
	SkyZenith      [4]float32
	SkyHorizon     [4]float32
	SkyGround      [4]float32
	LightParams    [4]float32 // x=count
	ShadowMatrices [shadowCascadeCount]maths.Mat4
	ShadowParams   [4]float32 // x=enabled, y=texel size, z=bias, w=strength
	ShadowSplits   [4]float32 // x=split0, y=split1, z=far, w=blend fraction
	ShadowBiases   [4]float32
	ShadowTexels   [4]float32 // per-cascade 1/size
	CameraForward  [4]float32
	Lights         [maxSceneLights]gpuLight
	// ClipPlane keeps world-space fragments in front of a portal's destination
	// gateway: dot(plane.xyz, pos) + plane.w >= 0. Main view uses (0,0,0,1).
	ClipPlane [4]float32
}

type pushConstants struct {
	Model      maths.Mat4
	BaseColor  [4]float32
	Parameters [4]float32
	Emissive   [4]float32
	// Effects: x = zap amount, y = zap phase, z = dissolve amount, w = seed.
	Effects [4]float32
}

func (r *Renderer) createUniformBuffer() error {
	var buffer C.VkBuffer
	var memory C.VkDeviceMemory
	var mapped unsafe.Pointer
	if res := C.gk_vk_create_buffer(r.device, r.physical, C.VkDeviceSize(unsafe.Sizeof(sceneUniforms{})),
		C.VK_BUFFER_USAGE_UNIFORM_BUFFER_BIT, &buffer, &memory, &mapped); res != 0 {
		return fmt.Errorf("uniform buffer: %d", int(res))
	}
	r.uniformBuffer = buffer
	r.uniformMemory = memory
	r.uniformMapped = mapped
	return nil
}

func (r *Renderer) createPipeline() error {
	vert := C.CBytes(shaders.MeshVertex)
	defer C.free(vert)
	frag := C.CBytes(shaders.MeshFragment)
	defer C.free(frag)
	var layout C.VkPipelineLayout
	var pipeline C.VkPipeline
	res := C.gk_vk_create_mesh_pipeline(r.device, r.scenePass, r.descriptorLayout, nil, 0, 0,
		(*C.uint32_t)(vert), C.size_t(len(shaders.MeshVertex)),
		(*C.uint32_t)(frag), C.size_t(len(shaders.MeshFragment)),
		&layout, &pipeline)
	if res != 0 {
		return fmt.Errorf("mesh pipeline: %d", int(res))
	}
	r.pipelineLayout = layout
	r.pipeline = pipeline
	// Depth-disabled overlay pipeline for first-person viewmodels.
	var overlayLayout C.VkPipelineLayout
	var overlayPipeline C.VkPipeline
	overlayVert := C.CBytes(shaders.MeshVertex)
	defer C.free(overlayVert)
	overlayFrag := C.CBytes(shaders.MeshFragment)
	defer C.free(overlayFrag)
	res = C.gk_vk_create_mesh_pipeline(r.device, r.scenePass, r.descriptorLayout, nil, 0, 1,
		(*C.uint32_t)(overlayVert), C.size_t(len(shaders.MeshVertex)),
		(*C.uint32_t)(overlayFrag), C.size_t(len(shaders.MeshFragment)),
		&overlayLayout, &overlayPipeline)
	if res != 0 {
		return fmt.Errorf("overlay pipeline: %d", int(res))
	}
	r.overlayLayout = overlayLayout
	r.overlayPipeline = overlayPipeline
	return r.createSkinnedPipeline()
}

func (r *Renderer) createSkinnedPipeline() error {
	vert := C.CBytes(shaders.SkinnedVertex)
	defer C.free(vert)
	frag := C.CBytes(shaders.MeshFragment)
	defer C.free(frag)
	var layout C.VkPipelineLayout
	var pipeline C.VkPipeline
	res := C.gk_vk_create_mesh_pipeline(r.device, r.scenePass, r.descriptorLayout, r.boneLayout, 1, 0,
		(*C.uint32_t)(vert), C.size_t(len(shaders.SkinnedVertex)),
		(*C.uint32_t)(frag), C.size_t(len(shaders.MeshFragment)),
		&layout, &pipeline)
	if res != 0 {
		return fmt.Errorf("skinned pipeline: %d", int(res))
	}
	r.skinnedPipeline = pipeline
	// The skinned pipeline has its own layout because it uses set 1.
	// Store it separately by reusing pipelineLayout for static and a wrapper.
	r.skinnedPipelineLayout = layout
	return nil
}

func (r *Renderer) createWhiteTexture() error {
	rgba := image.NewRGBA(image.Rect(0, 0, 1, 1))
	for i := range rgba.Pix {
		rgba.Pix[i] = 255
	}
	tex, err := r.uploadTexturePixels(1, 1, rgba.Pix)
	if err != nil {
		return err
	}
	r.whiteTexture = tex
	return nil
}

func (r *Renderer) UploadScene(store *assets.Store, level *levels.Level) error {
	if r.descriptorPool != nil {
		C.vkDeviceWaitIdle(r.device)
		r.destroyScene()
		C.vkDestroyDescriptorPool(r.device, r.descriptorPool, nil)
		r.descriptorPool = nil
	}
	r.meshes = make(map[assets.MeshID]*gpuMesh)
	r.materials = make(map[assets.MaterialID]*gpuMaterial)
	r.textures = make(map[assets.TextureID]*gpuTexture)
	r.draws = nil
	r.instances = nil
	r.skinnedInstances = nil
	if r.portal != nil {
		r.portal.materialsSet = false
		r.portal.materialsOK = false
	}
	if err := r.createWhiteTexture(); err != nil {
		return err
	}
	materialSet := make(map[assets.MaterialID]bool)
	type pendingMaterial struct {
		id  assets.MaterialID
		mat assets.Material
	}
	var pending []pendingMaterial
	type sceneMeshEntry struct {
		mesh  assets.Mesh
		model maths.Mat4
	}
	var sceneMeshes []sceneMeshEntry
	for _, geometry := range level.Geometry {
		if geometry.Visible != nil && !*geometry.Visible {
			continue
		}
		mesh, err := store.Mesh(assets.MeshID(geometry.Mesh))
		if err != nil {
			return err
		}
		sceneMeshes = append(sceneMeshes, sceneMeshEntry{
			mesh: mesh, model: geometry.Transform.Transform().Matrix(),
		})
	}
	if tileVisual, _, hasTiles, err := levels.BuildTileMeshes(level, store.Pack()); err != nil {
		return err
	} else if hasTiles {
		sceneMeshes = append(sceneMeshes, sceneMeshEntry{mesh: tileVisual, model: maths.M4Identity()})
	}
	for _, entry := range sceneMeshes {
		mesh := entry.mesh
		gpu, err := r.uploadMesh(mesh)
		if err != nil {
			return err
		}
		model := entry.model
		for _, sub := range mesh.Submeshes {
			if sub.IndexCount == 0 {
				continue
			}
			var material *gpuMaterial
			matID := sub.Material
			if matID == "" {
				if fallback, ok := store.Pack().TileMaterial(level.Style, levels.TileFloor); ok {
					matID = fallback
				} else {
					matID = "shared/material/debug/default"
				}
			}
			if !materialSet[matID] {
				mat, err := store.Material(matID)
				if err != nil {
					return err
				}
				pending = append(pending, pendingMaterial{id: matID, mat: mat})
				r.materials[matID] = &gpuMaterial{}
				materialSet[matID] = true
			}
			material = r.materials[matID]
			r.draws = append(r.draws, drawItem{
				mesh: gpu, material: material, model: model,
				indexStart: sub.IndexStart, indexCount: sub.IndexCount,
			})
		}
	}
	maxSets := len(pending) + 128
	if maxSets == 0 {
		maxSets = 1
	}
	var pool C.VkDescriptorPool
	if res := C.gk_vk_create_descriptor_pool(r.device, C.uint32_t(maxSets), &pool); res != 0 {
		return fmt.Errorf("descriptor pool: %d", int(res))
	}
	r.descriptorPool = pool
	if len(pending) > 0 {
		sets := make([]C.VkDescriptorSet, len(pending))
		if res := C.gk_vk_allocate_descriptor_sets(r.device, pool, r.descriptorLayout, C.uint32_t(len(pending)), &sets[0]); res != 0 {
			return fmt.Errorf("allocate descriptor sets: %d", int(res))
		}
		for i, item := range pending {
			gm := r.materials[item.id]
			gm.descriptorSet = sets[i]
			gm.baseColor = item.mat.BaseColor
			gm.parameters = [4]float32{0, item.mat.Shininess, 0, 1}
			gm.emissive = [4]float32{item.mat.Emissive[0], item.mat.Emissive[1], item.mat.Emissive[2], 1}
			base, lightmap, textureMode, err := r.materialTextures(store, item.mat)
			if err != nil {
				return err
			}
			gm.baseView, gm.baseSampler = base.view, base.sampler
			gm.lightmapView, gm.lightmapSampler = lightmap.view, lightmap.sampler
			gm.parameters[0] = float32(textureMode)
			if gm.parameters[1] < 1 {
				gm.parameters[1] = 16
			}
			sv, ss := r.shadowDescriptorViews()
			C.gk_vk_update_descriptors_shadow(r.device, gm.descriptorSet, r.uniformBuffer,
				base.view, base.sampler, lightmap.view, lightmap.sampler,
				sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
		}
	}
	// Draw items without a material still need a descriptor set. Use the first
	// material if present; otherwise keep a default material with white textures.
	if len(pending) == 0 {
		fallback := &gpuMaterial{baseColor: [4]float32{1, 1, 1, 1}, parameters: [4]float32{0, 16, 0, 1}}
		fallback.baseView, fallback.baseSampler = r.whiteTexture.view, r.whiteTexture.sampler
		fallback.lightmapView, fallback.lightmapSampler = r.whiteTexture.view, r.whiteTexture.sampler
		sets := make([]C.VkDescriptorSet, 1)
		if res := C.gk_vk_allocate_descriptor_sets(r.device, pool, r.descriptorLayout, 1, &sets[0]); res != 0 {
			return fmt.Errorf("allocate fallback descriptor set: %d", res)
		}
		fallback.descriptorSet = sets[0]
		sv, ss := r.shadowDescriptorViews()
		C.gk_vk_update_descriptors_shadow(r.device, fallback.descriptorSet, r.uniformBuffer,
			r.whiteTexture.view, r.whiteTexture.sampler, r.whiteTexture.view, r.whiteTexture.sampler,
			sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
		for i := range r.draws {
			r.draws[i].material = fallback
		}
		r.materials[""] = fallback
	}
	if level.Environment.Sun != nil {
		d := level.Environment.Sun.Direction.Vector()
		if d.LengthSquared() < 1e-8 {
			d = maths.V3(0, -1, 0)
		}
		d = d.Normalize()
		c := level.Environment.Sun.Color
		intensity := level.Environment.Sun.Intensity
		r.lightDirection = [4]float32{d.X, d.Y, d.Z, 0}
		r.lightColor = [4]float32{c[0] * intensity, c[1] * intensity, c[2] * intensity, 1}
	} else {
		r.lightDirection = [4]float32{0, -1, 0, 0}
		r.lightColor = [4]float32{1, 1, 1, 1}
	}
	a := level.Environment.Ambient
	r.ambientColor = [4]float32{a[0], a[1], a[2], 1}
	// Fog and sky colors. When a level has no fog, use a subtle deep-space
	// horizon so the sky is still more interesting than a flat clear color.
	fogCol := [3]float32{0.10, 0.11, 0.22}
	r.fogParams = [4]float32{80, 400, 0, 0}
	if level.Environment.Fog != nil {
		f := level.Environment.Fog
		fogCol = [3]float32{f.Color[0], f.Color[1], f.Color[2]}
		r.fogParams = [4]float32{f.Start, f.End, 0, 1}
	}
	r.fogColor = [4]float32{fogCol[0], fogCol[1], fogCol[2], 1}
	r.skyHorizon = [4]float32{fogCol[0]*0.85 + 0.03, fogCol[1]*0.85 + 0.035, fogCol[2]*0.85 + 0.07, 1}
	r.skyGround = [4]float32{fogCol[0] * 0.35, fogCol[1] * 0.35, fogCol[2] * 0.4, 1}
	r.skyZenith = [4]float32{fogCol[0]*0.22 + 0.015, fogCol[1]*0.24 + 0.022, fogCol[2]*0.4 + 0.065, 1}
	r.levelLights = r.levelLights[:0]
	addPointLight := func(pos maths.Vec3, col levels.RGB, intensity, radius float32) {
		if radius <= 0 {
			radius = 18
		}
		if len(r.levelLights) >= maxSceneLights {
			return
		}
		r.levelLights = append(r.levelLights, gpuLight{
			PosRadius:      [4]float32{pos.X, pos.Y, pos.Z, radius},
			ColorIntensity: [4]float32{col[0] * intensity, col[1] * intensity, col[2] * intensity, 1},
			DirType:        [4]float32{0, 0, 0, 0},
		})
	}
	for _, spec := range level.Lights {
		var l gpuLight
		pos := spec.Transform.Position.Vector()
		dir := spec.Transform.Rotation.Quaternion().Rotate(maths.V3(0, 0, -1))
		if dir.LengthSquared() < 1e-6 {
			dir = maths.V3(0, -1, 0)
		}
		dir = dir.Normalize()
		col := spec.Color
		intensity := spec.Intensity
		radius := spec.Range
		if radius <= 0 {
			radius = 18
		}
		switch spec.Type {
		case levels.LightPoint:
			l = gpuLight{
				PosRadius:      [4]float32{pos.X, pos.Y, pos.Z, radius},
				ColorIntensity: [4]float32{col[0] * intensity, col[1] * intensity, col[2] * intensity, 1},
				DirType:        [4]float32{0, 0, 0, 0},
			}
		case levels.LightSpot:
			inner := float32(20) * maths.DegToRad
			outer := float32(35) * maths.DegToRad
			if spec.InnerCone > 0 {
				inner = spec.InnerCone * maths.DegToRad
			}
			if spec.OuterCone > 0 {
				outer = spec.OuterCone * maths.DegToRad
			}
			l = gpuLight{
				PosRadius:      [4]float32{pos.X, pos.Y, pos.Z, radius},
				ColorIntensity: [4]float32{col[0] * intensity, col[1] * intensity, col[2] * intensity, 1},
				DirType:        [4]float32{dir.X, dir.Y, dir.Z, 1},
				Cone:           [4]float32{float32(math.Cos(float64(inner))), float32(math.Cos(float64(outer))), 0, 0},
			}
		default:
			continue
		}
		if len(r.levelLights) < maxSceneLights {
			r.levelLights = append(r.levelLights, l)
		}
	}
	for _, src := range levels.TileLightSources(level) {
		addPointLight(src.Position, src.Light.Color, src.Light.Intensity, src.Light.Range)
	}
	r.dynamicLights = nil
	return nil
}

func (r *Renderer) AddMeshInstance(store *assets.Store, meshID assets.MeshID) (*MeshInstance, error) {
	if r.descriptorPool == nil {
		return nil, fmt.Errorf("scene must be uploaded before adding mesh instances")
	}
	mesh, err := store.Mesh(meshID)
	if err != nil {
		return nil, err
	}
	gpu, err := r.uploadMesh(mesh)
	if err != nil {
		return nil, err
	}
	inst := &MeshInstance{}
	for _, sub := range mesh.Submeshes {
		if sub.IndexCount == 0 {
			continue
		}
		var mat *gpuMaterial
		if sub.Material == "" {
			mat, err = r.ensureDefaultMaterial(store)
		} else {
			mat, err = r.ensureMaterial(store, sub.Material)
		}
		if err != nil {
			return nil, err
		}
		inst.draws = append(inst.draws, drawItem{
			mesh: gpu, material: mat, model: maths.M4Identity(),
			indexStart: sub.IndexStart, indexCount: sub.IndexCount,
		})
	}
	r.instances = append(r.instances, inst)
	return inst, nil
}

// AddSolidBoxInstance creates a runtime unit-cube mesh instance with a flat
// colored PBR-ish material. Scale the returned instance to the desired block or
// door-frame dimensions. Used for dynamic elevators and portal doors that do
// not depend on a style-specific model asset.
func (r *Renderer) AddSolidBoxInstance(color [4]float32, emissive [3]float32) (*MeshInstance, error) {
	if r.descriptorPool == nil {
		return nil, fmt.Errorf("scene must be uploaded before adding solid instances")
	}
	const meshID assets.MeshID = "runtime/solid_box"
	mesh, err := r.uploadMesh(unitBoxMesh(meshID))
	if err != nil {
		return nil, err
	}
	gm := &gpuMaterial{
		baseColor:  color,
		parameters: [4]float32{0, 24, 0, 1},
		emissive:   [4]float32{emissive[0], emissive[1], emissive[2], 1},
		baseView:   r.whiteTexture.view, baseSampler: r.whiteTexture.sampler,
		lightmapView: r.whiteTexture.view, lightmapSampler: r.whiteTexture.sampler,
	}
	sets := make([]C.VkDescriptorSet, 1)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, r.descriptorPool, r.descriptorLayout, 1, &sets[0]); res != 0 {
		return nil, fmt.Errorf("solid box descriptor: %d", int(res))
	}
	gm.descriptorSet = sets[0]
	sv, ss := r.shadowDescriptorViews()
	C.gk_vk_update_descriptors_shadow(r.device, gm.descriptorSet, r.uniformBuffer,
		r.whiteTexture.view, r.whiteTexture.sampler, r.whiteTexture.view, r.whiteTexture.sampler,
		sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
	inst := &MeshInstance{draws: []drawItem{{
		mesh: mesh, material: gm, model: maths.M4Identity(),
		indexStart: 0, indexCount: mesh.indexCount,
	}}}
	r.instances = append(r.instances, inst)
	if r.portal != nil {
		r.portal.materialsSet = false
		r.portal.materialsOK = false
	}
	return inst, nil
}

func unitBoxMesh(id assets.MeshID) assets.Mesh {
	faces := []struct {
		normal  maths.Vec3
		corners [4]maths.Vec3
	}{
		{maths.V3(0, 0, 1), [4]maths.Vec3{maths.V3(-.5, -.5, .5), maths.V3(.5, -.5, .5), maths.V3(.5, .5, .5), maths.V3(-.5, .5, .5)}},
		{maths.V3(0, 0, -1), [4]maths.Vec3{maths.V3(.5, -.5, -.5), maths.V3(-.5, -.5, -.5), maths.V3(-.5, .5, -.5), maths.V3(.5, .5, -.5)}},
		{maths.V3(1, 0, 0), [4]maths.Vec3{maths.V3(.5, -.5, .5), maths.V3(.5, -.5, -.5), maths.V3(.5, .5, -.5), maths.V3(.5, .5, .5)}},
		{maths.V3(-1, 0, 0), [4]maths.Vec3{maths.V3(-.5, -.5, -.5), maths.V3(-.5, -.5, .5), maths.V3(-.5, .5, .5), maths.V3(-.5, .5, -.5)}},
		{maths.V3(0, 1, 0), [4]maths.Vec3{maths.V3(-.5, .5, .5), maths.V3(.5, .5, .5), maths.V3(.5, .5, -.5), maths.V3(-.5, .5, -.5)}},
		{maths.V3(0, -1, 0), [4]maths.Vec3{maths.V3(-.5, -.5, -.5), maths.V3(.5, -.5, -.5), maths.V3(.5, -.5, .5), maths.V3(-.5, -.5, .5)}},
	}
	mesh := assets.Mesh{ID: id, Name: "Runtime Solid Box"}
	uvs := [4]maths.Vec2{maths.V2(0, 1), maths.V2(1, 1), maths.V2(1, 0), maths.V2(0, 0)}
	for _, f := range faces {
		base := uint32(len(mesh.Vertices))
		for i, c := range f.corners {
			mesh.Vertices = append(mesh.Vertices, assets.Vertex{
				Position: c, Normal: f.normal, UV0: uvs[i], UV1: uvs[i],
				Color: [4]uint8{255, 255, 255, 255},
			})
		}
		mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
	}
	mesh.Submeshes = []assets.Submesh{{IndexStart: 0, IndexCount: uint32(len(mesh.Indices))}}
	return mesh
}

func (r *Renderer) ensureDefaultMaterial(store *assets.Store) (*gpuMaterial, error) {
	if mat, ok := r.materials[""]; ok && mat.descriptorSet != nil {
		return mat, nil
	}
	fallback := &gpuMaterial{baseColor: [4]float32{1, 1, 1, 1}, parameters: [4]float32{0, 16, 0, 1}}
	fallback.baseView, fallback.baseSampler = r.whiteTexture.view, r.whiteTexture.sampler
	fallback.lightmapView, fallback.lightmapSampler = r.whiteTexture.view, r.whiteTexture.sampler
	sets := make([]C.VkDescriptorSet, 1)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, r.descriptorPool, r.descriptorLayout, 1, &sets[0]); res != 0 {
		return nil, fmt.Errorf("allocate fallback descriptor set: %d", int(res))
	}
	fallback.descriptorSet = sets[0]
	sv, ss := r.shadowDescriptorViews()
	C.gk_vk_update_descriptors_shadow(r.device, fallback.descriptorSet, r.uniformBuffer,
		r.whiteTexture.view, r.whiteTexture.sampler, r.whiteTexture.view, r.whiteTexture.sampler,
		sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
	r.materials[""] = fallback
	if r.portal != nil {
		r.portal.materialsSet = false
		r.portal.materialsOK = false
	}
	return fallback, nil
}

func (r *Renderer) ensureMaterial(store *assets.Store, id assets.MaterialID) (*gpuMaterial, error) {
	if mat, ok := r.materials[id]; ok && mat.descriptorSet != nil {
		return mat, nil
	}
	src, err := store.Material(id)
	if err != nil {
		return nil, err
	}
	gm := &gpuMaterial{baseColor: src.BaseColor, parameters: [4]float32{0, src.Shininess, 0, 0}}
	if gm.parameters[1] < 1 {
		gm.parameters[1] = 16
	}
	base, lightmap, textureMode, err := r.materialTextures(store, src)
	if err != nil {
		return nil, err
	}
	gm.baseView, gm.baseSampler = base.view, base.sampler
	gm.lightmapView, gm.lightmapSampler = lightmap.view, lightmap.sampler
	gm.parameters[0] = float32(textureMode)
	sets := make([]C.VkDescriptorSet, 1)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, r.descriptorPool, r.descriptorLayout, 1, &sets[0]); res != 0 {
		return nil, fmt.Errorf("allocate descriptor set for %q: %d", id, int(res))
	}
	gm.descriptorSet = sets[0]
	sv, ss := r.shadowDescriptorViews()
	C.gk_vk_update_descriptors_shadow(r.device, gm.descriptorSet, r.uniformBuffer,
		base.view, base.sampler, lightmap.view, lightmap.sampler,
		sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
	r.materials[id] = gm
	return gm, nil
}

// materialTextures resolves the material's two texture slots. mode is 0 for
// no second texture, 1 for a legacy lightmap sampled at UV1, and 2 for a
// packed PBR surface map sampled at UV0.
func (r *Renderer) materialTextures(store *assets.Store, mat assets.Material) (*gpuTexture, *gpuTexture, int, error) {
	var base, second *gpuTexture
	mode := 0
	baseIndex := -1
	for i, layer := range mat.Layers {
		if layer.Texture == "" || layer.Flags&assets.MaterialLayerFlagSurface != 0 {
			continue
		}
		if layer.UVSet == 0 && baseIndex < 0 {
			tex, err := r.getTexture(store, layer.Texture)
			if err != nil {
				return nil, nil, 0, err
			}
			base = tex
			baseIndex = i
		}
	}
	for i, layer := range mat.Layers {
		if layer.Texture == "" || i == baseIndex {
			continue
		}
		if layer.Flags&assets.MaterialLayerFlagSurface != 0 {
			tex, err := r.getTexture(store, layer.Texture)
			if err != nil {
				return nil, nil, 0, err
			}
			second = tex
			mode = 2
			break
		}
	}
	if mode == 0 {
		for i, layer := range mat.Layers {
			if layer.Texture == "" || i == baseIndex {
				continue
			}
			if layer.UVSet == 1 || layer.Blend == assets.BlendMultiply || layer.Blend == assets.BlendMultiply2 {
				tex, err := r.getTexture(store, layer.Texture)
				if err != nil {
					return nil, nil, 0, err
				}
				second = tex
				mode = 1
				break
			}
		}
	}
	if base == nil {
		base = r.whiteTexture
	}
	if second == nil {
		second = r.whiteTexture
	}
	return base, second, mode, nil
}

func (r *Renderer) getTexture(store *assets.Store, id assets.TextureID) (*gpuTexture, error) {
	if id == "" {
		return r.whiteTexture, nil
	}
	if tex, ok := r.textures[id]; ok {
		return tex, nil
	}
	tex, err := store.Texture(id)
	if err != nil {
		return nil, err
	}
	var pixels []byte
	width, height := int(tex.Width), int(tex.Height)
	switch tex.Format {
	case assets.TextureFormatRGBA8:
		pixels = tex.Data
	case assets.TextureFormatPNG:
		img, err := png.Decode(bytes.NewReader(tex.Data))
		if err != nil {
			return nil, fmt.Errorf("decode texture %q: %w", id, err)
		}
		rgba := image.NewRGBA(image.Rect(0, 0, width, height))
		draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
		pixels = rgba.Pix
	default:
		return nil, fmt.Errorf("texture %q has unsupported format", id)
	}
	if len(pixels) < width*height*4 {
		return nil, fmt.Errorf("texture %q has incomplete pixel data", id)
	}
	gpu, err := r.uploadTexturePixels(width, height, pixels)
	if err != nil {
		return nil, err
	}
	r.textures[id] = gpu
	return gpu, nil
}

func (r *Renderer) uploadTexturePixels(width, height int, pixels []byte) (*gpuTexture, error) {
	var imageHandle C.VkImage
	var memory C.VkDeviceMemory
	var view C.VkImageView
	var sampler C.VkSampler
	res := C.gk_vk_create_texture(r.device, r.physical, r.graphicsQueue, r.commandPool,
		C.uint32_t(width), C.uint32_t(height), (*C.uint8_t)(unsafe.Pointer(&pixels[0])),
		&imageHandle, &memory, &view, &sampler)
	if res != 0 {
		return nil, fmt.Errorf("create texture: %d", int(res))
	}
	return &gpuTexture{image: imageHandle, memory: memory, view: view, sampler: sampler}, nil
}

func (r *Renderer) uploadMesh(mesh assets.Mesh) (*gpuMesh, error) {
	if existing, ok := r.meshes[mesh.ID]; ok {
		return existing, nil
	}
	if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
		return nil, fmt.Errorf("mesh %q is empty", mesh.ID)
	}
	if unsafe.Sizeof(assets.Vertex{}) != 64 {
		return nil, fmt.Errorf("unexpected vertex size %d", unsafe.Sizeof(assets.Vertex{}))
	}
	gpu := &gpuMesh{indexCount: uint32(len(mesh.Indices))}
	vertexBytes := unsafe.Slice((*byte)(unsafe.Pointer(&mesh.Vertices[0])), len(mesh.Vertices)*int(unsafe.Sizeof(assets.Vertex{})))
	if err := r.uploadBuffer(vertexBytes, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT, &gpu.vertexBuffer, &gpu.vertexMemory); err != nil {
		return nil, fmt.Errorf("mesh %q vertices: %w", mesh.ID, err)
	}
	indexBytes := unsafe.Slice((*byte)(unsafe.Pointer(&mesh.Indices[0])), len(mesh.Indices)*4)
	if err := r.uploadBuffer(indexBytes, C.VK_BUFFER_USAGE_INDEX_BUFFER_BIT, &gpu.indexBuffer, &gpu.indexMemory); err != nil {
		C.gk_vk_destroy_buffer(r.device, gpu.vertexBuffer, gpu.vertexMemory)
		return nil, fmt.Errorf("mesh %q indices: %w", mesh.ID, err)
	}
	r.meshes[mesh.ID] = gpu
	return gpu, nil
}

func (r *Renderer) uploadBuffer(data []byte, usage C.VkBufferUsageFlags, buffer *C.VkBuffer, memory *C.VkDeviceMemory) error {
	var mapped unsafe.Pointer
	if res := C.gk_vk_create_buffer(r.device, r.physical, C.VkDeviceSize(len(data)), usage, buffer, memory, &mapped); res != 0 {
		return fmt.Errorf("create buffer: %d", int(res))
	}
	dst := unsafe.Slice((*byte)(mapped), len(data))
	copy(dst, data)
	C.gk_vk_unmap(r.device, *memory)
	return nil
}

func (r *Renderer) destroyScene() {
	if r.device == nil {
		return
	}
	for _, inst := range r.skinnedInstances {
		inst.destroy()
	}
	r.skinnedInstances = nil
	if r.bonePool != nil {
		C.vkResetDescriptorPool(r.device, r.bonePool, 0)
	}
	for _, mesh := range r.meshes {
		if mesh == nil {
			continue
		}
		C.gk_vk_destroy_buffer(r.device, mesh.vertexBuffer, mesh.vertexMemory)
		C.gk_vk_destroy_buffer(r.device, mesh.indexBuffer, mesh.indexMemory)
	}
	for _, tex := range r.textures {
		if tex == nil {
			continue
		}
		C.gk_vk_destroy_texture(r.device, tex.image, tex.memory, tex.view, tex.sampler)
	}
	if r.whiteTexture != nil {
		C.gk_vk_destroy_texture(r.device, r.whiteTexture.image, r.whiteTexture.memory, r.whiteTexture.view, r.whiteTexture.sampler)
		r.whiteTexture = nil
	}
	r.meshes = nil
	r.materials = nil
	r.textures = nil
	r.draws = nil
}
