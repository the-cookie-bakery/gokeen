package vulkan

/*
#include "bridge.h"
*/
import "C"

import (
	"fmt"
	"unsafe"

	"gokeen/engine/animations"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/render"
)

const maxBones = 64

type skinnedSubmesh struct {
	material   *gpuMaterial
	indexStart uint32
	indexCount uint32
}

type SkinnedInstance struct {
	renderer   *Renderer
	mesh       *gpuMesh
	skeleton   animations.Skeleton
	clips      map[string]animations.Clip
	clipName   string
	time       float32
	speed      float32
	paused     bool
	loop       bool
	headPitch  float32
	headBone   int
	boneIndex  map[string]int
	boneBuffer C.VkBuffer
	boneMemory C.VkDeviceMemory
	boneMapped unsafe.Pointer
	boneSet    C.VkDescriptorSet
	submeshes  []skinnedSubmesh
	model      maths.Mat4
	flash      float32
	zap        float32
	zapPhase   float32
	zapSeed    float32
	dissolve   float32
	portalOnly bool
	pose       animations.Pose
	localPose  []maths.Transform
	useLocal   bool

	// Crossfade state. currentLocal is the last evaluated local pose (before
	// head-pitch), prevLocal is the pose a transition started from.
	currentLocal []maths.Transform
	prevLocal    []maths.Transform
	hasCurrent   bool
	fadeTimer    float32
	fadeDur      float32
}

// SetPortalOnly hides this skinned actor in the main view while keeping it
// visible in portal destination renders.
func (s *SkinnedInstance) SetPortalOnly(portalOnly bool) {
	if s != nil {
		s.portalOnly = portalOnly
	}
}

const defaultPoseFade = 0.14

func (s *SkinnedInstance) beginFade(fade float32) {
	if s == nil || fade <= 0 || !s.hasCurrent || len(s.currentLocal) == 0 {
		if s != nil {
			s.fadeTimer, s.fadeDur = 0, 0
		}
		return
	}
	if cap(s.prevLocal) < len(s.currentLocal) {
		s.prevLocal = make([]maths.Transform, len(s.currentLocal))
	} else {
		s.prevLocal = s.prevLocal[:len(s.currentLocal)]
	}
	copy(s.prevLocal, s.currentLocal)
	s.fadeDur = fade
	s.fadeTimer = fade
}

func (r *Renderer) AddSkinnedInstance(resources render.Resources, meshID render.MeshID, clipIDs map[string]animations.ClipID) (*SkinnedInstance, error) {
	if r.bonePool == nil || r.skinnedPipeline == nil {
		return nil, fmt.Errorf("skinned renderer is not initialized")
	}
	mesh, err := resources.Mesh(meshID)
	if err != nil {
		return nil, err
	}
	if mesh.Skeleton == "" {
		return nil, fmt.Errorf("mesh %q has no skeleton", meshID)
	}
	skeleton, err := resources.Skeleton(mesh.Skeleton)
	if err != nil {
		return nil, err
	}
	if len(skeleton.Bones) > maxBones {
		return nil, fmt.Errorf("skeleton %q has %d bones (max %d)", skeleton.ID, len(skeleton.Bones), maxBones)
	}
	gpu, err := r.uploadMesh(mesh)
	if err != nil {
		return nil, err
	}
	inst := &SkinnedInstance{
		renderer: r, mesh: gpu, skeleton: skeleton,
		clips: make(map[string]animations.Clip), speed: 1,
		headBone: -1, boneIndex: make(map[string]int),
		model: maths.M4Identity(),
	}
	for i, bone := range skeleton.Bones {
		inst.boneIndex[bone.Name] = i
		if bone.Name == "Head" {
			inst.headBone = i
		}
	}
	for name, id := range clipIDs {
		clip, err := resources.Clip(id)
		if err != nil {
			return nil, err
		}
		inst.clips[name] = clip
	}
	var size = C.VkDeviceSize(maxBones * int(unsafe.Sizeof(maths.Mat4{})))
	if res := C.gk_vk_create_buffer(r.device, r.physical, size,
		C.VK_BUFFER_USAGE_UNIFORM_BUFFER_BIT, &inst.boneBuffer, &inst.boneMemory, &inst.boneMapped); res != 0 {
		return nil, fmt.Errorf("bone buffer: %d", int(res))
	}
	sets := make([]C.VkDescriptorSet, 1)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, r.bonePool, r.boneLayout, 1, &sets[0]); res != 0 {
		C.gk_vk_destroy_buffer(r.device, inst.boneBuffer, inst.boneMemory)
		return nil, fmt.Errorf("bone descriptor set: %d", int(res))
	}
	inst.boneSet = sets[0]
	C.gk_vk_update_bone_descriptor(r.device, inst.boneSet, inst.boneBuffer)
	for _, sub := range mesh.Submeshes {
		if sub.IndexCount == 0 {
			continue
		}
		var mat *gpuMaterial
		if sub.Material == "" {
			mat, err = r.ensureDefaultMaterial()
		} else {
			mat, err = r.ensureMaterial(resources, sub.Material)
		}
		if err != nil {
			return nil, err
		}
		inst.submeshes = append(inst.submeshes, skinnedSubmesh{
			material: mat, indexStart: sub.IndexStart, indexCount: sub.IndexCount,
		})
	}
	r.skinnedInstances = append(r.skinnedInstances, inst)
	return inst, nil
}

func (s *SkinnedInstance) SetClip(name string) {
	if s == nil {
		return
	}
	clip, ok := s.clips[name]
	if !ok {
		return
	}
	if s.clipName == name {
		if !clip.Loop && clip.Duration > 0 && s.time >= clip.Duration {
			s.time = 0
		}
		return
	}
	s.beginFade(defaultPoseFade)
	s.clipName = name
	s.time = 0
	s.loop = clip.Loop
}

func (s *SkinnedInstance) SetPaused(paused bool) {
	s.paused = paused
}

func (s *SkinnedInstance) SetSpeed(speed float32) {
	s.speed = speed
}

func (s *SkinnedInstance) SetHeadPitch(pitch float32) {
	s.headPitch = pitch
}

func (s *SkinnedInstance) SetTransform(model maths.Mat4) {
	s.model = model
}

// SetFlash sets a per-instance hit flash amount in [0,1].
func (s *SkinnedInstance) SetFlash(flash float32) {
	if s != nil {
		s.flash = flash
	}
}

// SetZap controls the blue/white electrical surface effect. amount is 0..1,
// phase advances over time, and seed varies the trail pattern between hits.
func (s *SkinnedInstance) SetZap(amount, phase, seed float32) {
	if s != nil {
		s.zap, s.zapPhase, s.zapSeed = amount, phase, seed
	}
}

// SetDissolve hides the instance through a dithered dissolve (0 visible,
// 1 fully gone). Used while a corpse disappears behind its blood splatter.
func (s *SkinnedInstance) SetDissolve(amount float32) {
	if s != nil {
		if amount < 0 {
			amount = 0
		}
		if amount > 1 {
			amount = 1
		}
		s.dissolve = amount
	}
}

func (s *SkinnedInstance) Update(dt float32) {
	if s == nil {
		return
	}
	var local []maths.Transform
	if s.useLocal {
		local = append([]maths.Transform(nil), s.localPose...)
	} else {
		clip, ok := s.clips[s.clipName]
		if !ok && len(s.clips) > 0 {
			for name, c := range s.clips {
				s.clipName = name
				clip = c
				ok = true
				break
			}
		}
		if !ok {
			return
		}
		if !s.paused {
			s.time += dt * s.speed
			if clip.Duration > 0 {
				if clip.Loop {
					for s.time > clip.Duration {
						s.time -= clip.Duration
					}
				} else if s.time > clip.Duration {
					s.time = clip.Duration
				}
			}
		}
		local = animations.Sample(&s.skeleton, &clip, s.time)
	}
	if len(local) == 0 {
		return
	}
	if s.fadeTimer > 0 && s.fadeDur > 0 && len(s.prevLocal) == len(local) {
		progress := 1 - s.fadeTimer/s.fadeDur
		if progress < 0 {
			progress = 0
		}
		if progress > 1 {
			progress = 1
		}
		local = animations.BlendLocal(s.prevLocal, local, animations.SmoothStep(progress))
		s.fadeTimer -= dt
		if s.fadeTimer <= 0 {
			s.fadeTimer = 0
		}
	}
	if cap(s.currentLocal) < len(local) {
		s.currentLocal = make([]maths.Transform, len(local))
	} else {
		s.currentLocal = s.currentLocal[:len(local)]
	}
	copy(s.currentLocal, local)
	s.hasCurrent = true
	if s.headBone >= 0 && s.headBone < len(local) && s.headPitch != 0 {
		extra := maths.QFromAxisAngle(maths.V3(1, 0, 0), s.headPitch)
		local[s.headBone].Rotation = local[s.headBone].Rotation.Mul(extra).Normalize()
	}
	s.pose = animations.BuildPose(&s.skeleton, local)
	if s.boneMapped != nil {
		dst := unsafe.Slice((*maths.Mat4)(s.boneMapped), maxBones)
		for i := 0; i < maxBones; i++ {
			if i < len(s.pose.Skin) {
				dst[i] = s.pose.Skin[i]
			} else {
				dst[i] = maths.M4Identity()
			}
		}
	}
}

// SetLocalPose overrides clip sampling with an externally evaluated local
// skeleton pose. The pose is copied; call Update afterward to skin it.
func (s *SkinnedInstance) SetLocalPose(local []maths.Transform) {
	if s == nil {
		return
	}
	if !s.useLocal {
		s.beginFade(defaultPoseFade)
	}
	if cap(s.localPose) < len(local) {
		s.localPose = make([]maths.Transform, len(local))
	} else {
		s.localPose = s.localPose[:len(local)]
	}
	copy(s.localPose, local)
	s.useLocal = true
}

// ClearLocalPose returns the instance to normal clip sampling.
func (s *SkinnedInstance) ClearLocalPose() {
	if s != nil && s.useLocal {
		s.beginFade(defaultPoseFade)
		s.useLocal = false
	}
}

func (s *SkinnedInstance) BoneModelPosition(name string) (maths.Vec3, bool) {
	if s == nil {
		return maths.Vec3{}, false
	}
	index, ok := s.boneIndex[name]
	if !ok || index >= len(s.pose.World) {
		return maths.Vec3{}, false
	}
	return s.pose.World[index].TransformPoint(maths.Vec3{}), true
}

func (s *SkinnedInstance) destroy() {
	if s == nil || s.renderer == nil {
		return
	}
	if s.boneBuffer != nil || s.boneMemory != nil {
		C.gk_vk_unmap(s.renderer.device, s.boneMemory)
		C.gk_vk_destroy_buffer(s.renderer.device, s.boneBuffer, s.boneMemory)
		s.boneBuffer = nil
		s.boneMemory = nil
		s.boneMapped = nil
	}
}
