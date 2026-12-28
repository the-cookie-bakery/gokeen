package vulkan

/*
#include "bridge.h"
*/
import "C"
import "unsafe"

type SkinnedInstance struct {
	renderer    *Renderer
	mesh        *gpuMesh
	skeleton    animationsSkeleton
	clips       map[string]animationsClip
	clipName    string
	time        float32
	speed       float32
	paused      bool
	loop        bool
	headPitch   float32
	headBone    int
	boneIndex   map[string]int
	boneBuffer  C.VkBuffer
	boneMemory  C.VkDeviceMemory
	boneMapped  unsafe.Pointer
	boneSet     C.VkDescriptorSet
	submeshes   []skinnedSubmesh
	model       mathsMat4
	flash       float32
	zap         float32
	zapPhase    float32
	zapSeed     float32
	temperature float32
	dissolve    float32
	portalOnly  bool
	pose        animationsPose
	localPose   []mathsTransform
	useLocal    bool

	// Crossfade state. currentLocal is the last evaluated local pose (before
	// head-pitch), prevLocal is the pose a transition started from.
	currentLocal []mathsTransform
	prevLocal    []mathsTransform
	hasCurrent   bool
	fadeTimer    float32
	fadeDur      float32
}

// SetPortalOnly hides this skinned actor in the main view while keeping it
// visible in portal destination renders.
func (s *SkinnedInstance) SetPortalOnly(is_portal_only bool) {
	if s != nil {
		s.portalOnly = is_portal_only
	}
}

func (s *SkinnedInstance) beginFade(fade float32) {

	if s == nil || fade <= 0 || s.hasCurrent == false || len(s.currentLocal) == 0 {

		if s != nil {
			s.fadeTimer, s.fadeDur = 0, 0
		}
		return

	}
	if cap(s.prevLocal) < len(s.currentLocal) {
		s.prevLocal = make([]mathsTransform, len(s.currentLocal))
	} else {
		s.prevLocal = s.prevLocal[:len(s.currentLocal)]
	}
	copy(s.prevLocal, s.currentLocal)
	s.fadeDur = fade
	s.fadeTimer = fade

}

// SampleClip supplies a base pose for procedural layers without changing playback.
func (s *SkinnedInstance) SampleClip(name string, seconds float32) []mathsTransform {

	clip, ok := s.clips[name]
	if ok == true {
		return animationsSample(&s.skeleton, &clip, seconds)
	} else {
		return nil
	}

}

func (s *SkinnedInstance) ClipDuration(name string) float32 {
	return s.clips[name].Duration
}

func (s *SkinnedInstance) SetClip(name string) {

	if s == nil {
		return
	}
	clip, ok := s.clips[name]
	if ok == false {
		return
	}
	if s.clipName == name {

		if clip.Loop == false && clip.Duration > 0 && s.time >= clip.Duration {
			s.time = 0
		}
		return

	}
	s.beginFade(defaultPoseFade)
	s.clipName = name
	s.time = 0
	s.loop = clip.Loop

}

func (s *SkinnedInstance) SetPaused(is_paused bool) {
	s.paused = is_paused
}

func (s *SkinnedInstance) SetSpeed(speed float32) {
	s.speed = speed
}

func (s *SkinnedInstance) SetHeadPitch(pitch float32) {
	s.headPitch = pitch
}

func (s *SkinnedInstance) SetTransform(model mathsMat4) {
	s.model = model
}

func (s *SkinnedInstance) Transform() mathsMat4 {
	return s.model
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

// SetTemperature adds frost (-1) or hot embers (+1) to the animated skin.
func (s *SkinnedInstance) SetTemperature(amount float32) {
	s.temperature = amount
}

func (s *SkinnedInstance) surfaceEffects() [4]float32 {

	if s.temperature < 0 {
		return [4]float32{-2, -s.temperature, s.dissolve, s.zapSeed}
	} else if s.temperature > 0 {
		return [4]float32{-1, s.temperature, s.dissolve, s.zapSeed}
	} else {
		return [4]float32{s.zap, s.zapPhase, s.dissolve, s.zapSeed}
	}

}

// PosePoints returns the current world-space joints for attached FX.
func (s *SkinnedInstance) PosePoints(dst []mathsVec3) []mathsVec3 {

	for _, joint := range s.pose.World {
		dst = append(dst, s.model.TransformPoint(joint.TransformPoint(mathsVec3{})))
	}
	return dst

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
	var local []mathsTransform
	if s.useLocal == true {
		local = append([]mathsTransform(nil), s.localPose...)
	} else {

		clip, ok := s.clips[s.clipName]
		if ok == false && len(s.clips) > 0 {
			for name, c := range s.clips {

				s.clipName = name
				clip = c
				ok = true
				break

			}
		}
		if ok == false {
			return
		}
		if s.paused == false {

			s.time += dt * s.speed
			if clip.Duration > 0 {
				if clip.Loop == true {
					for s.time > clip.Duration {
						s.time -= clip.Duration
					}
				} else if s.time > clip.Duration {
					s.time = clip.Duration
				}
			}

		}
		local = animationsSample(&s.skeleton, &clip, s.time)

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
		local = animationsBlendLocal(s.prevLocal, local, animationsSmoothStep(progress))
		s.fadeTimer -= dt
		if s.fadeTimer <= 0 {
			s.fadeTimer = 0
		}

	}
	if cap(s.currentLocal) < len(local) {
		s.currentLocal = make([]mathsTransform, len(local))
	} else {
		s.currentLocal = s.currentLocal[:len(local)]
	}
	copy(s.currentLocal, local)
	s.hasCurrent = true
	if s.headBone >= 0 && s.headBone < len(local) && s.headPitch != 0 {

		extra := mathsQFromAxisAngle(mathsV3(1, 0, 0), s.headPitch)
		local[s.headBone].Rotation = local[s.headBone].Rotation.Mul(extra).Normalize()

	}
	s.pose = animationsBuildPose(&s.skeleton, local)
	if s.boneMapped != nil {

		dst := unsafe.Slice((*mathsMat4)(s.boneMapped), maxBones)
		for i := 0; i < maxBones; i++ {
			if i < len(s.pose.Skin) {
				dst[i] = s.pose.Skin[i]
			} else {
				dst[i] = mathsM4Identity()
			}
		}

	}

}

// SetLocalPose overrides clip sampling with an externally evaluated local
// skeleton pose. The pose is copied; call Update afterward to skin it.
func (s *SkinnedInstance) SetLocalPose(local []mathsTransform) {

	if s == nil {
		return
	}
	if s.useLocal == false {
		s.beginFade(defaultPoseFade)
	}
	if cap(s.localPose) < len(local) {
		s.localPose = make([]mathsTransform, len(local))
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

// SkinTransform follows a bind-space attachment through the final blended pose.
func (s *SkinnedInstance) SkinTransform(name string) (mathsMat4, bool) {

	index, ok := s.boneIndex[name]
	if ok == true && index < len(s.pose.Skin) {
		return s.pose.Skin[index], true
	} else {
		return mathsMat4{}, false
	}

}

func (s *SkinnedInstance) SkinnedPoint(name string, bind mathsVec3) (mathsVec3, bool) {

	skin, ok := s.SkinTransform(name)
	return skin.TransformPoint(bind), ok

}

func (s *SkinnedInstance) BoneModelPosition(name string) (mathsVec3, bool) {

	if s == nil {
		return mathsVec3{}, false
	}
	index, ok := s.boneIndex[name]
	if (ok == false || index >= len(s.pose.World)) == false {
		return s.pose.World[index].TransformPoint(mathsVec3{}), true
	} else {
		return mathsVec3{}, false
	}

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
