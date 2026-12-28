#version 450

layout(location = 0) in vec2 vNDC;
layout(location = 0) out vec4 outColor;

layout(push_constant) uniform SkyPush {
    mat4 invViewProjection;
    vec4 cameraPos;
    vec4 zenith;
    vec4 horizon;
    vec4 sunDirIntensity;
} sky;

float hash21(vec2 p) {
    p = fract(p * vec2(123.34, 456.21));
    p += dot(p, p + 45.32);
    return fract(p.x * p.y);
}

float hash31(vec3 p) {
    p = fract(p * 0.1031);
    p += dot(p, p.yzx + 33.33);
    return fract((p.x + p.y) * p.z);
}

void main() {
    vec4 farPoint = sky.invViewProjection * vec4(vNDC, 1.0, 1.0);
    vec3 dir = normalize(farPoint.xyz / farPoint.w - sky.cameraPos.xyz);
    if (sky.zenith.w == 0.0) {
        vec3 blue = mix(sky.horizon.rgb, sky.zenith.rgb, smoothstep(0.0, .39, dir.y));
        vec2 p = dir.xy * vec2(9.0, 27.0);
        float cloud = 0.0;
        for (int i = 0; i < 4; ++i) {
            vec2 f = fract(p);
            f = f*f*(3.0-2.0*f);
            vec2 c = floor(p);
            cloud += exp2(-float(i)) * mix(
                mix(hash21(c), hash21(c+vec2(1,0)), f.x),
                mix(hash21(c+vec2(0,1)), hash21(c+1.0), f.x), f.y);
            p *= 2.08;
        }
        outColor = vec4(mix(blue, vec3(1.35,1.35,1.45), smoothstep(1.22,1.38,cloud)),0);
        return;
    }

    float h = clamp(dir.y * 0.5 + 0.5, 0.0, 1.0);
    vec3 col = mix(sky.horizon.rgb, sky.zenith.rgb, smoothstep(0.48, 0.92, h));
    // Ground haze below the horizon.
    col = mix(sky.horizon.rgb * 0.7, col, smoothstep(0.44, 0.55, h));

    // Sun glow.
    vec3 sunDir = normalize(sky.sunDirIntensity.xyz);
    float sunAmount = max(dot(dir, sunDir), 0.0);
    float sunIntensity = sky.sunDirIntensity.w;
    col += vec3(1.0, 0.65, 0.35) * pow(sunAmount, 18.0) * 0.35 * sunIntensity;
    col += vec3(1.0, 0.85, 0.65) * pow(sunAmount, 180.0) * 1.2 * sunIntensity;

    // Procedural stars in the upper hemisphere.
    if (dir.y > 0.02) {
        vec3 p = dir * 140.0;
        vec3 cell = floor(p);
        float n = hash31(cell);
        vec3 f = fract(p) - 0.5;
        float star = smoothstep(0.12, 0.0, length(f)) * step(0.992, n);
        float twinkle = 0.65 + 0.35 * hash31(cell + 7.0);
        col += vec3(0.75, 0.85, 1.0) * star * twinkle * smoothstep(0.02, 0.25, dir.y);
    }

    // A soft nebula band crossing the sky.
    float band = exp(-pow((dir.y - 0.38 - 0.08 * sin(dir.x * 3.0 + dir.z * 2.0)) * 3.5, 2.0));
    col += vec3(0.16, 0.08, 0.26) * band * 0.45;
    col += vec3(0.05, 0.12, 0.20) * exp(-pow((dir.x * 2.2 + dir.z * 1.1) * 2.0, 2.0)) * smoothstep(0.1, 0.5, dir.y) * 0.35;

    outColor = vec4(col, 0.0);
}
