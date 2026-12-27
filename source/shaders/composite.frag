#version 450

layout(set = 0, binding = 0) uniform sampler2D sceneTexture;
layout(set = 0, binding = 1) uniform sampler2D bloomTexture;
layout(set = 0, binding = 2) uniform sampler2D aoTexture;

layout(push_constant) uniform CompositeParams {
    vec4 p0; // x=exposure, y=bloomStrength, z=enable FXAA, w=vignette
    vec4 p1; // x=SSAO strength, y=grain, z=time, w=damage
    vec4 p2; // x=lowHealth, y=fade, z=flash, w=shock strength
    vec4 p3; // xy=shock center UV, z=shock radius, w=unused
} comp;

layout(location = 0) in vec2 vUV;
layout(location = 0) out vec4 outColor;

float luma(vec3 c) {
    return dot(c, vec3(0.2126, 0.7152, 0.0722));
}

// Perceptual luma used by FXAA to detect edges evenly across shadows/highlights.
float perceptualLuma(vec3 c) {
    vec3 g = sqrt(max(c, vec3(0.0)));
    return dot(g, vec3(0.299, 0.587, 0.114));
}

vec3 aces(vec3 x) {
    const float a = 2.51;
    const float b = 0.03;
    const float c = 2.43;
    const float d = 0.59;
    const float e = 0.14;
    return clamp((x * (a * x + b)) / (x * (c * x + d) + e), 0.0, 1.0);
}

vec2 distortionOffset(vec2 uv) {
    float strength = comp.p2.w;
    float radius = comp.p3.z;
    if (strength <= 0.001 || radius <= 0.0001) {
        return vec2(0.0);
    }
    vec2 size = vec2(textureSize(sceneTexture, 0));
    float aspect = size.x / max(size.y, 1.0);
    vec2 d = uv - comp.p3.xy;
    d.x *= aspect;
    float dist = length(d);
    if (dist < 0.0001) {
        return vec2(0.0);
    }
    float ring = exp(-pow((dist - radius * 0.55) / max(radius * 0.28, 0.001), 2.0));
    vec2 off = (d / dist) * ring * strength * 0.018;
    off.x /= aspect;
    return off;
}

vec3 fxaaSample(vec2 sceneUV, vec2 texel) {
    vec3 color = texture(sceneTexture, sceneUV).rgb;
    vec3 n = texture(sceneTexture, sceneUV + vec2(0.0, -texel.y)).rgb;
    vec3 s = texture(sceneTexture, sceneUV + vec2(0.0, texel.y)).rgb;
    vec3 e = texture(sceneTexture, sceneUV + vec2(texel.x, 0.0)).rgb;
    vec3 w = texture(sceneTexture, sceneUV + vec2(-texel.x, 0.0)).rgb;
    vec3 nw = texture(sceneTexture, sceneUV + vec2(-texel.x, -texel.y)).rgb;
    vec3 ne = texture(sceneTexture, sceneUV + vec2(texel.x, -texel.y)).rgb;
    vec3 sw = texture(sceneTexture, sceneUV + vec2(-texel.x, texel.y)).rgb;
    vec3 se = texture(sceneTexture, sceneUV + vec2(texel.x, texel.y)).rgb;

    float lM = perceptualLuma(color);
    float lN = perceptualLuma(n);
    float lS = perceptualLuma(s);
    float lE = perceptualLuma(e);
    float lW = perceptualLuma(w);
    float lNW = perceptualLuma(nw);
    float lNE = perceptualLuma(ne);
    float lSW = perceptualLuma(sw);
    float lSE = perceptualLuma(se);
    float lMin = min(lM, min(min(lN, lS), min(lE, lW)));
    float lMax = max(lM, max(max(lN, lS), max(lE, lW)));

    vec2 dir = vec2(-((lNW + lNE) - (lSW + lSE)), ((lNW + lSW) - (lNE + lSE)));
    float dirReduce = max((lNW + lNE + lSW + lSE) * 0.25 * 0.125, 1.0 / 128.0);
    float rcp = 1.0 / (min(abs(dir.x), abs(dir.y)) + dirReduce);
    dir = clamp(dir * rcp, vec2(-8.0), vec2(8.0)) * texel;

    vec3 resultA = 0.5 * (texture(sceneTexture, sceneUV + dir * (1.0 / 3.0 - 0.5)).rgb +
                          texture(sceneTexture, sceneUV + dir * (2.0 / 3.0 - 0.5)).rgb);
    vec3 resultB = resultA * 0.5 + 0.25 * (texture(sceneTexture, sceneUV - dir * 0.5).rgb +
                                           texture(sceneTexture, sceneUV + dir * 0.5).rgb);
    float lB = perceptualLuma(resultB);
    if (lB < lMin || lB > lMax) {
        return resultA;
    }
    return resultB;
}

float hash12(vec2 p) {
    vec3 p3 = fract(vec3(p.xyx) * 0.1031);
    p3 += dot(p3, p3.yzx + 33.33);
    return fract((p3.x + p3.y) * p3.z);
}

void main() {
    vec2 texel = 1.0 / vec2(textureSize(sceneTexture, 0));
    vec2 sceneUV = vUV + distortionOffset(vUV);

    vec4 sceneSample = texture(sceneTexture, sceneUV);
    vec3 color = sceneSample.rgb;
    if (sceneSample.a > 1.5) {
        outColor = vec4(clamp(color, 0.0, 1.0), 1.0);
        return;
    }
    float aoWeight = sceneSample.a;

    // Ambient occlusion only darkens surfaces that actually receive ambient
    // light (emissive, sun-dominated and fogged pixels stay untouched).
    float ao = texture(aoTexture, vUV).r;
    float aoFactor = clamp(comp.p1.x * aoWeight, 0.0, 1.0);
    color *= mix(1.0, ao, aoFactor);

    // Bloom is added while still in HDR so it participates in tone mapping.
    vec3 bloom = texture(bloomTexture, vUV).rgb;
    color += bloom * comp.p0.y;
    color = max(color, vec3(0.0)) * comp.p0.x;
    color = aces(color);

    // Anti-aliasing runs after tone mapping in perceptual space.
    if (comp.p0.z > 0.5) {
        color = fxaaSample(sceneUV, texel);
    }

    // Subtle cinematic grade: cool shadows, warm highlights, slight contrast.
    float l = luma(color);
    color = mix(vec3(l), color, 1.05);
    vec3 shadowTint = vec3(0.95, 0.99, 1.06);
    vec3 highlightTint = vec3(1.05, 1.01, 0.96);
    color *= mix(shadowTint, highlightTint, smoothstep(0.06, 0.72, l));
    color = max(color, vec3(0.0));
    color = mix(vec3(luma(color)), color, 1.0);
    color = pow(color, vec3(0.985));

    // Low-health desaturation and pulse.
    if (comp.p2.x > 0.001) {
        float pulse = 0.75 + 0.25 * sin(comp.p1.z * 5.2);
        float gray = luma(color);
        color = mix(color, vec3(gray) * vec3(1.0, 0.86, 0.82), comp.p2.x * 0.55 * pulse);
    }

    // Vignette.
    float dist = length(vUV - vec2(0.5));
    float vig = smoothstep(0.85, 0.30, dist);
    color *= mix(1.0, vig, comp.p0.w * 0.55);

    // Directional damage vignette.
    if (comp.p1.w > 0.001) {
        float edge = smoothstep(0.32, 0.78, dist);
        color = mix(color, vec3(0.62, 0.03, 0.02), edge * comp.p1.w * 0.55);
    }

    // Film grain.
    if (comp.p1.y > 0.0001) {
        float n = hash12(gl_FragCoord.xy + vec2(comp.p1.z * 61.7, comp.p1.z * 37.3));
        color += (n - 0.5) * comp.p1.y;
    }

    // Respawn/death flash or fade.
    color += vec3(0.82, 0.90, 1.0) * comp.p2.z;
    color *= 1.0 - clamp(comp.p2.y, 0.0, 1.0) * 0.82;

    outColor = vec4(clamp(color, 0.0, 1.0), 1.0);
}
