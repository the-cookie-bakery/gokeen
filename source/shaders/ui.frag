#version 450

layout(set = 0, binding = 0) uniform sampler2D uiTexture;

layout(location = 0) in vec2 vUV;
layout(location = 1) in vec4 vColor;

layout(location = 0) out vec4 outColor;

void main() {
    // The shared texture uploader uses linear filtering. Bitmap strokes must
    // sample exactly one texel, including at the edges of adjacent cells.
    vec4 texel = texelFetch(uiTexture, ivec2(vUV * textureSize(uiTexture, 0)), 0);
    outColor = texel * vColor;
}
