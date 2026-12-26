package shaders

//go:generate glslc -fshader-stage=vertex mesh.vert -o generated/mesh.vert.spv
//go:generate glslc -fshader-stage=fragment mesh.frag -o generated/mesh.frag.spv
//go:generate glslc -fshader-stage=vertex skinned.vert -o generated/skinned.vert.spv
//go:generate glslc -fshader-stage=vertex ui.vert -o generated/ui.vert.spv
//go:generate glslc -fshader-stage=fragment ui.frag -o generated/ui.frag.spv
//go:generate glslc -fshader-stage=vertex fx.vert -o generated/fx.vert.spv
//go:generate glslc -fshader-stage=fragment fx.frag -o generated/fx.frag.spv
//go:generate glslc -fshader-stage=vertex blood.vert -o generated/blood.vert.spv
//go:generate glslc -fshader-stage=fragment blood.frag -o generated/blood.frag.spv
//go:generate glslc -fshader-stage=vertex sky.vert -o generated/sky.vert.spv
//go:generate glslc -fshader-stage=fragment sky.frag -o generated/sky.frag.spv
//go:generate glslc -fshader-stage=vertex post.vert -o generated/post.vert.spv
//go:generate glslc -fshader-stage=fragment bright.frag -o generated/bright.frag.spv
//go:generate glslc -fshader-stage=fragment blur.frag -o generated/blur.frag.spv
//go:generate glslc -fshader-stage=fragment composite.frag -o generated/composite.frag.spv
//go:generate glslc -fshader-stage=vertex shadow.vert -o generated/shadow.vert.spv
//go:generate glslc -fshader-stage=vertex shadow_skinned.vert -o generated/shadow_skinned.vert.spv
//go:generate glslc -fshader-stage=fragment shadow.frag -o generated/shadow.frag.spv
//go:generate glslc -fshader-stage=fragment ssao.frag -o generated/ssao.frag.spv
//go:generate glslc -fshader-stage=fragment ssao_blur.frag -o generated/ssao_blur.frag.spv
//go:generate glslc -fshader-stage=fragment bloom_down.frag -o generated/bloom_down.frag.spv
//go:generate glslc -fshader-stage=fragment bloom_up.frag -o generated/bloom_up.frag.spv
//go:generate glslc -fshader-stage=vertex portal.vert -o generated/portal.vert.spv
//go:generate glslc -fshader-stage=fragment portal.frag -o generated/portal.frag.spv
//go:generate glslc -fshader-stage=vertex shimmer.vert -o generated/shimmer.vert.spv
//go:generate glslc -fshader-stage=fragment shimmer.frag -o generated/shimmer.frag.spv
