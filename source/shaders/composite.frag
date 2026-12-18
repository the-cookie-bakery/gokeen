#version 450

layout(set = 0, binding = 0) uniform sampler2D sceneTexture;
layout(set = 0, binding = 1) uniform sampler2D bloomTexture;
layout(set = 0, binding = 2) uniform sampler2D aoTexture;

layout(push_constant) uniform CompositeParams {
    vec4 params;  // x=exposure, y=bloomStrength, z=enable FXAA, w=vignette
    vec4 params2; // x=SSAO strength
} comp;

layout(location = 0) in vec2 vUV;
layout(location = 0) out vec4 outColor;

float luma(vec3 c) {
    return dot(c, vec3(0.2126, 0.7152, 0.0722));
}

vec3 aces(vec3 x) {
    const float a = 2.51;
    const float b = 0.03;
    const float c = 2.43;
    const float d = 0.59;
    const float e = 0.14;
    return clamp((x * (a * x + b)) / (x * (c * x + d) + e), 0.0, 1.0);
}

void main() {
    vec2 texel = 1.0 / vec2(textureSize(sceneTexture, 0));
    vec3 color = texture(sceneTexture, vUV).rgb;

    // Lightweight FXAA-style edge smoothing on the HDR image.
    if (comp.params.z > 0.5) {
        vec3 n = texture(sceneTexture, vUV + vec2(0.0, -texel.y)).rgb;
        vec3 s = texture(sceneTexture, vUV + vec2(0.0, texel.y)).rgb;
        vec3 e = texture(sceneTexture, vUV + vec2(texel.x, 0.0)).rgb;
        vec3 w = texture(sceneTexture, vUV + vec2(-texel.x, 0.0)).rgb;
        float lc = luma(color);
        float lmin = min(lc, min(min(luma(n), luma(s)), min(luma(e), luma(w))));
        float lmax = max(lc, max(max(luma(n), luma(s)), max(luma(e), luma(w))));
        float contrast = lmax - lmin;
        if (contrast > 0.12) {
            vec3 avg = (n + s + e + w) * 0.25;
            color = mix(color, avg, clamp((contrast - 0.12) * 2.5, 0.0, 0.65));
        }
    }

    // Screen-space ambient occlusion at half resolution, upsampled linearly.
    float ao = texture(aoTexture, vUV).r;
    color *= mix(1.0, ao, comp.params2.x);

    vec3 bloom = texture(bloomTexture, vUV).rgb;
    color += bloom * comp.params.y;
    color = max(color, vec3(0.0)) * comp.params.x;
    color = aces(color);

    // Subtle vignette.
    float dist = length(vUV - vec2(0.5));
    float vig = smoothstep(0.85, 0.30, dist);
    color *= mix(1.0, vig, comp.params.w * 0.55);

    outColor = vec4(color, 1.0);
}
