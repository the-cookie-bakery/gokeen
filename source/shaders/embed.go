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
