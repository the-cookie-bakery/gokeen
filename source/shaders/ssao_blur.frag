#version 450

layout(set = 0, binding = 0) uniform sampler2D aoTexture;
layout(set = 0, binding = 1) uniform sampler2D unusedA;
layout(set = 0, binding = 2) uniform sampler2D unusedB;

layout(location = 0) in vec2 vUV;
layout(location = 0) out vec4 outColor;

void main() {
    vec2 texel = 1.0 / vec2(textureSize(aoTexture, 0));
    float result = 0.0;
    for (int y = -1; y <= 1; y++) {
        for (int x = -1; x <= 1; x++) {
            float weight = (x == 0 ? 2.0 : 1.0) * (y == 0 ? 2.0 : 1.0);
            result += texture(aoTexture, vUV + vec2(float(x), float(y)) * texel).r * weight;
        }
    }
    outColor = vec4(vec3(result / 16.0), 1.0);
}
