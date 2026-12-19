#version 450

layout(set = 0, binding = 0) uniform sampler2D lowTexture;
layout(set = 0, binding = 1) uniform sampler2D highTexture;
layout(set = 0, binding = 2) uniform sampler2D unusedA;

layout(location = 0) in vec2 vUV;
layout(location = 0) out vec4 outColor;

void main() {
    vec2 texel = 1.0 / vec2(textureSize(lowTexture, 0));
    vec3 low = texture(lowTexture, vUV).rgb * 4.0;
    low += texture(lowTexture, vUV + vec2(1.0, 0.0) * texel).rgb * 2.0;
    low += texture(lowTexture, vUV + vec2(-1.0, 0.0) * texel).rgb * 2.0;
    low += texture(lowTexture, vUV + vec2(0.0, 1.0) * texel).rgb * 2.0;
    low += texture(lowTexture, vUV + vec2(0.0, -1.0) * texel).rgb * 2.0;
    low += texture(lowTexture, vUV + vec2(1.0, 1.0) * texel).rgb;
    low += texture(lowTexture, vUV + vec2(-1.0, 1.0) * texel).rgb;
    low += texture(lowTexture, vUV + vec2(1.0, -1.0) * texel).rgb;
    low += texture(lowTexture, vUV + vec2(-1.0, -1.0) * texel).rgb;
    low /= 16.0;
    vec3 high = texture(highTexture, vUV).rgb;
    outColor = vec4(low + high, 1.0);
}
