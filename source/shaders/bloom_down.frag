#version 450

layout(set = 0, binding = 0) uniform sampler2D sourceTexture;
layout(set = 0, binding = 1) uniform sampler2D unusedA;
layout(set = 0, binding = 2) uniform sampler2D unusedB;

layout(location = 0) in vec2 vUV;
layout(location = 0) out vec4 outColor;

void main() {
    vec2 texel = 1.0 / vec2(textureSize(sourceTexture, 0));
    vec3 c = texture(sourceTexture, vUV).rgb * 4.0;
    c += texture(sourceTexture, vUV + vec2(1.0, 0.0) * texel).rgb * 2.0;
    c += texture(sourceTexture, vUV + vec2(-1.0, 0.0) * texel).rgb * 2.0;
    c += texture(sourceTexture, vUV + vec2(0.0, 1.0) * texel).rgb * 2.0;
    c += texture(sourceTexture, vUV + vec2(0.0, -1.0) * texel).rgb * 2.0;
    c += texture(sourceTexture, vUV + vec2(1.0, 1.0) * texel).rgb;
    c += texture(sourceTexture, vUV + vec2(-1.0, 1.0) * texel).rgb;
    c += texture(sourceTexture, vUV + vec2(1.0, -1.0) * texel).rgb;
    c += texture(sourceTexture, vUV + vec2(-1.0, -1.0) * texel).rgb;
    outColor = vec4(c / 16.0, 1.0);
}
