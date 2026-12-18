#version 450

layout(set = 0, binding = 0) uniform sampler2D sceneDepth;
layout(set = 0, binding = 1) uniform sampler2D unusedBloomTexture;
layout(set = 0, binding = 2) uniform sampler2D unusedAOTexture;

layout(push_constant) uniform SSAOParams {
    mat4 invViewProjection;
    mat4 viewProjection;
} ssao;

layout(location = 0) in vec2 vUV;
layout(location = 0) out vec4 outColor;

vec3 worldFromDepth(vec2 uv, float depth) {
    vec4 p = ssao.invViewProjection * vec4(uv * 2.0 - 1.0, depth, 1.0);
    return p.xyz / p.w;
}

void main() {
    float centerDepth = texture(sceneDepth, vUV).r;
    if (centerDepth >= 0.99999) {
        outColor = vec4(1.0);
        return;
    }
    vec3 worldPos = worldFromDepth(vUV, centerDepth);
    vec3 cameraNear = worldFromDepth(vec2(0.5), 0.0);

    // Reconstruct a geometric normal from world-position derivatives. This
    // avoids a separate normal G-buffer while remaining stable on flat surfaces.
    vec3 dx = dFdx(worldPos);
    vec3 dy = dFdy(worldPos);
    vec3 normal = normalize(cross(dx, dy));
    if (dot(normal, cameraNear - worldPos) < 0.0) {
        normal = -normal;
    }

    float noise = fract(sin(dot(vUV * vec2(1280.0, 720.0), vec2(12.9898, 78.233))) * 43758.5453) * 6.2831853;
    vec3 randomVec = vec3(cos(noise), sin(noise), 0.0);
    vec3 tangent = randomVec - normal * dot(randomVec, normal);
    if (dot(tangent, tangent) < 0.0001) {
        tangent = cross(normal, vec3(0.0, 1.0, 0.0));
    }
    tangent = normalize(tangent);
    vec3 bitangent = cross(normal, tangent);
    mat3 TBN = mat3(tangent, bitangent, normal);

    const vec3 kernelSamples[12] = vec3[12](
        vec3(0.10, 0.10, 0.12),
        vec3(-0.25, 0.12, 0.20),
        vec3(0.18, -0.28, 0.22),
        vec3(-0.30, -0.18, 0.35),
        vec3(0.38, 0.22, 0.42),
        vec3(-0.12, 0.42, 0.48),
        vec3(0.48, -0.22, 0.55),
        vec3(-0.42, 0.36, 0.62),
        vec3(0.22, 0.55, 0.68),
        vec3(-0.55, -0.36, 0.75),
        vec3(0.58, -0.48, 0.82),
        vec3(-0.30, 0.68, 0.88)
    );

    const float radius = 0.62;
    const float worldBias = 0.045;
    vec3 basePos = worldPos + normal * 0.03;
    float baseDist = length(basePos - cameraNear);
    float occlusion = 0.0;
    for (int i = 0; i < 12; i++) {
        vec3 samplePos = basePos + TBN * kernelSamples[i] * radius;
        vec4 clip = ssao.viewProjection * vec4(samplePos, 1.0);
        if (clip.w <= 0.0001) {
            continue;
        }
        vec3 ndc = clip.xyz / clip.w;
        vec2 uv = ndc.xy * 0.5 + 0.5;
        if (uv.x < 0.0 || uv.x > 1.0 || uv.y < 0.0 || uv.y > 1.0) {
            continue;
        }
        float sampleDepth = texture(sceneDepth, uv).r;
        if (sampleDepth >= 0.99999) {
            continue;
        }
        vec3 surfacePos = worldFromDepth(uv, sampleDepth);
        float sampleDist = length(samplePos - cameraNear);
        float surfaceDist = length(surfacePos - cameraNear);
        float range = smoothstep(0.0, 1.0, radius / max(abs(baseDist - surfaceDist), 0.0001));
        if (sampleDist - surfaceDist > worldBias && sampleDist < baseDist + radius * 1.4) {
            occlusion += mix(0.35, 1.0, range);
        }
    }

    float ao = 1.0 - (occlusion / 12.0);
    ao = clamp(pow(ao, 1.35), 0.28, 1.0);
    outColor = vec4(vec3(ao), 1.0);
}
