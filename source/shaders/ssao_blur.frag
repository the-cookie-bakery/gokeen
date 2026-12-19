#version 450

layout(set = 0, binding = 0) uniform sampler2D aoTexture;
layout(set = 0, binding = 1) uniform sampler2D unusedA;
layout(set = 0, binding = 2) uniform sampler2D sceneDepth;

layout(push_constant) uniform SSAOBlurParams {
    vec4 nearFar; // x=near, y=far
} blur;

layout(location = 0) in vec2 vUV;
layout(location = 0) out vec4 outColor;

float linearDepth(float d, float near, float far) {
    return (near * far) / max(far - d * (far - near), 0.0001);
}

void main() {
    vec2 texel = 1.0 / vec2(textureSize(aoTexture, 0));
    float centerDepth = texture(sceneDepth, vUV).r;
    if (centerDepth >= 0.99999) {
        outColor = vec4(1.0);
        return;
    }
    float near = blur.nearFar.x;
    float far = blur.nearFar.y;
    float centerLin = linearDepth(centerDepth, near, far);
    float result = 0.0;
    float total = 0.0;
    for (int y = -1; y <= 1; y++) {
        for (int x = -1; x <= 1; x++) {
            vec2 uv = vUV + vec2(float(x), float(y)) * texel;
            float d = texture(sceneDepth, uv).r;
            float spatial = (x == 0 ? 2.0 : 1.0) * (y == 0 ? 2.0 : 1.0);
            float weight = spatial;
            if (d < 0.99999) {
                float lin = linearDepth(d, near, far);
                weight *= exp(-abs(lin - centerLin) * 2.5);
            } else {
                weight *= 0.05;
            }
            result += texture(aoTexture, uv).r * weight;
            total += weight;
        }
    }
    outColor = vec4(vec3(result / max(total, 0.0001)), 1.0);
}
