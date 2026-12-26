#version 450

const int MAX_LIGHTS = 32;
struct Light { vec4 posRadius; vec4 colorIntensity; vec4 dirType; vec4 cone; };

layout(set = 0, binding = 0) uniform SceneUniforms {
    mat4 viewProjection;
    vec4 cameraPosition;
    vec4 lightDirection;
    vec4 lightColor;
    vec4 ambientColor;
    vec4 fogColor;
    vec4 fogParams;
    vec4 skyZenith;
    vec4 skyHorizon;
    vec4 skyGround;
    vec4 lightParams;
    mat4 shadowMatrices[3];
    vec4 shadowParams;
    vec4 shadowSplits;
    vec4 shadowBiases;
    vec4 shadowTexels;
    vec4 cameraForward;
    Light lights[MAX_LIGHTS];
    vec4 clipPlane;
} scene;

layout(set = 0, binding = 1) uniform sampler2D bloodTexture;
layout(set = 0, binding = 2) uniform sampler2D shadowTexture0;
layout(set = 0, binding = 3) uniform sampler2D shadowTexture1;
layout(set = 0, binding = 4) uniform sampler2D shadowTexture2;

layout(location = 0) in vec3 vWorldPosition;
layout(location = 1) in vec3 vNormal;
layout(location = 2) in vec2 vUV;
layout(location = 3) in vec4 vColor;
layout(location = 4) in vec4 vParams;

layout(location = 0) out vec4 outColor;

float pcfShadow(sampler2D shadowMap, mat4 matrix, float cascBias, float texel, vec3 worldPos, vec3 normal, vec3 lightDir) {
    vec3 biasedPos = worldPos + normal * 0.075;
    vec4 sc = matrix * vec4(biasedPos, 1.0);
    if (sc.w <= 0.0001) {
        return 1.0;
    }
    vec3 proj = sc.xyz / sc.w;
    vec2 uv = proj.xy * 0.5 + 0.5;
    if (uv.x < 0.0 || uv.x > 1.0 || uv.y < 0.0 || uv.y > 1.0 || proj.z < 0.0 || proj.z > 1.0) {
        return 1.0;
    }
    float bias = max(cascBias * (1.0 - max(dot(normal, lightDir), 0.0)), cascBias * 0.3);
    float lit = 0.0;
    for (int x = -1; x <= 1; x++) {
        for (int y = -1; y <= 1; y++) {
            float depth = texture(shadowMap, uv + vec2(float(x), float(y)) * texel).r;
            lit += (proj.z - bias <= depth) ? 1.0 : 0.0;
        }
    }
    return lit / 9.0;
}

float shadowFactor(vec3 worldPos, vec3 normal, vec3 lightDir) {
    if (scene.shadowParams.x < 0.5) {
        return 1.0;
    }
    float viewDepth = dot(worldPos - scene.cameraPosition.xyz, scene.cameraForward.xyz);
    if (viewDepth > scene.shadowSplits.z) {
        return 1.0;
    }
    float split0 = scene.shadowSplits.x;
    float split1 = scene.shadowSplits.y;
    float band0 = max(split0 * scene.shadowSplits.w, 0.35);
    float band1 = max(split1 * scene.shadowSplits.w, 0.5);
    float factor;
    if (viewDepth < split0 - band0) {
        factor = pcfShadow(shadowTexture0, scene.shadowMatrices[0], scene.shadowBiases.x, scene.shadowTexels.x, worldPos, normal, lightDir);
    } else if (viewDepth < split0 + band0) {
        float t = smoothstep(split0 - band0, split0 + band0, viewDepth);
        float a = pcfShadow(shadowTexture0, scene.shadowMatrices[0], scene.shadowBiases.x, scene.shadowTexels.x, worldPos, normal, lightDir);
        float b = pcfShadow(shadowTexture1, scene.shadowMatrices[1], scene.shadowBiases.y, scene.shadowTexels.y, worldPos, normal, lightDir);
        factor = mix(a, b, t);
    } else if (viewDepth < split1 - band1) {
        factor = pcfShadow(shadowTexture1, scene.shadowMatrices[1], scene.shadowBiases.y, scene.shadowTexels.y, worldPos, normal, lightDir);
    } else if (viewDepth < split1 + band1) {
        float t = smoothstep(split1 - band1, split1 + band1, viewDepth);
        float a = pcfShadow(shadowTexture1, scene.shadowMatrices[1], scene.shadowBiases.y, scene.shadowTexels.y, worldPos, normal, lightDir);
        float b = pcfShadow(shadowTexture2, scene.shadowMatrices[2], scene.shadowBiases.z, scene.shadowTexels.z, worldPos, normal, lightDir);
        factor = mix(a, b, t);
    } else {
        factor = pcfShadow(shadowTexture2, scene.shadowMatrices[2], scene.shadowBiases.z, scene.shadowTexels.z, worldPos, normal, lightDir);
    }
    return mix(1.0, factor, scene.shadowParams.w);
}

void main() {
    if (dot(scene.clipPlane.xyz, vWorldPosition) + scene.clipPlane.w < 0.0) {
        discard;
    }
    vec4 tex = texture(bloodTexture, vUV);
    float coverage = tex.r * vColor.a;
    if (coverage < 0.006) {
        discard;
    }
    vec3 normal = normalize(vNormal);
    vec3 viewDir = normalize(scene.cameraPosition.xyz - vWorldPosition);
    vec3 lightDir = normalize(-scene.lightDirection.xyz);
    vec3 halfDir = normalize(lightDir + viewDir);

    float wet = clamp(vParams.x * (0.55 + 0.45 * tex.b), 0.0, 1.0);
    float dry = clamp(vParams.y, 0.0, 1.0);

    // Thin films look saturated; deep fluid absorbs more light and reads darker.
    vec3 albedo = vColor.rgb * mix(1.0, 0.56, tex.g * (1.0 - 0.25 * wet));
    albedo *= mix(1.0, 0.68, dry);
    albedo = mix(albedo, albedo * vec3(0.62, 0.42, 0.36), dry * 0.35);

    float ndl = max(dot(normal, lightDir), 0.0);
    float sunShadow = shadowFactor(vWorldPosition, normal, lightDir);
    vec3 color = albedo * (scene.ambientColor.rgb + scene.lightColor.rgb * ndl * sunShadow);

    // Fresh blood is glossy: tight sun highlight plus a broad sky/ambient sheen.
    float specPower = mix(18.0, 130.0, wet);
    float spec = pow(max(dot(normal, halfDir), 0.0), specPower);
    spec *= (0.25 + 0.75 * tex.a) * (0.15 + 1.85 * wet);
    color += scene.lightColor.rgb * spec * sunShadow * 0.9;
    float fresnel = pow(1.0 - max(dot(normal, viewDir), 0.0), 4.0);
    color += scene.ambientColor.rgb * fresnel * wet * 0.38;

    int lightCount = int(scene.lightParams.x + 0.5);
    for (int i = 0; i < MAX_LIGHTS; i++) {
        if (i >= lightCount) {
            break;
        }
        Light L = scene.lights[i];
        vec3 toLight = L.posRadius.xyz - vWorldPosition;
        float dist = length(toLight);
        float radius = max(L.posRadius.w, 0.001);
        if (dist >= radius) {
            continue;
        }
        vec3 ld = toLight / max(dist, 0.001);
        float atten = clamp(1.0 - dist / radius, 0.0, 1.0);
        atten *= atten;
        if (L.dirType.w > 0.5) {
            vec3 spotDir = normalize(L.dirType.xyz);
            float spotCos = dot(-ld, spotDir);
            atten *= smoothstep(L.cone.y, L.cone.x, spotCos);
        }
        if (atten <= 0.0001) {
            continue;
        }
        vec3 lc = L.colorIntensity.rgb * atten;
        float lndl = max(dot(normal, ld), 0.0);
        color += albedo * lc * lndl;
        vec3 h = normalize(ld + viewDir);
        float lspec = pow(max(dot(normal, h), 0.0), specPower) * (0.15 + 1.4 * wet) * (0.3 + 0.7 * tex.a);
        color += lc * lspec;
    }

    if (scene.fogParams.w > 0.5) {
        float fogDist = distance(scene.cameraPosition.xyz, vWorldPosition);
        float fogFactor = smoothstep(scene.fogParams.x, scene.fogParams.y, fogDist);
        color = mix(color, scene.fogColor.rgb, fogFactor);
    }
    outColor = vec4(color, coverage);
}
