package shaders

import _ "embed"

//go:embed generated/mesh.vert.spv
var MeshVertex []byte

//go:embed generated/mesh.frag.spv
var MeshFragment []byte

//go:embed generated/skinned.vert.spv
var SkinnedVertex []byte

//go:embed generated/ui.vert.spv
var UIVertex []byte

//go:embed generated/ui.frag.spv
var UIFragment []byte

//go:embed generated/fx.vert.spv
var FXVertex []byte

//go:embed generated/fx.frag.spv
var FXFragment []byte

//go:embed generated/sky.vert.spv
var SkyVertex []byte

//go:embed generated/sky.frag.spv
var SkyFragment []byte

//go:embed generated/post.vert.spv
var PostVertex []byte

//go:embed generated/bright.frag.spv
var BrightFragment []byte

//go:embed generated/blur.frag.spv
var BlurFragment []byte

//go:embed generated/composite.frag.spv
var CompositeFragment []byte

//go:embed generated/bloom_down.frag.spv
var BloomDownFragment []byte

//go:embed generated/bloom_up.frag.spv
var BloomUpFragment []byte

//go:embed generated/shadow.vert.spv
var ShadowVertex []byte

//go:embed generated/shadow_skinned.vert.spv
var ShadowSkinnedVertex []byte

//go:embed generated/shadow.frag.spv
var ShadowFragment []byte

//go:embed generated/ssao.frag.spv
var SSAOFragment []byte

//go:embed generated/ssao_blur.frag.spv
var SSAOBlurFragment []byte

//go:embed generated/blood.vert.spv
var BloodVertex []byte

//go:embed generated/blood.frag.spv
var BloodFragment []byte

//go:embed generated/portal.vert.spv
var PortalVertex []byte

//go:embed generated/portal.frag.spv
var PortalFragment []byte

//go:embed generated/shimmer.vert.spv
var ShimmerVertex []byte

//go:embed generated/shimmer.frag.spv
var ShimmerFragment []byte
