#version 450

const int MAX_LIGHTS = 32;

struct Light {
    vec4 posRadius;
    vec4 colorIntensity;
    vec4 dirType;
    vec4 cone;
};

layout(location = 0) in vec3 vNormal;
layout(location = 1) in vec2 vUV0;
layout(location = 2) in vec2 vUV1;
layout(location = 3) in vec4 vColor;
layout(location = 4) in vec3 vWorldPosition;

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
    vec4 shadowParams; // x=enabled, y=texelSize, z=depthBias, w=strength
    vec4 shadowSplits; // x=split0, y=split1, z=max distance, w=blend fraction
    vec4 shadowBiases; // per-cascade depth bias
    vec4 shadowTexels; // per-cascade 1/size
    vec4 cameraForward;
    Light lights[MAX_LIGHTS];
    vec4 clipPlane;
} scene;

layout(set = 0, binding = 1) uniform sampler2D baseTexture;
layout(set = 0, binding = 2) uniform sampler2D lightmapTexture;
layout(set = 0, binding = 3) uniform sampler2D shadowTexture0;
layout(set = 0, binding = 4) uniform sampler2D shadowTexture1;
layout(set = 0, binding = 5) uniform sampler2D shadowTexture2;

layout(push_constant) uniform MaterialPush {
    mat4 model;
    vec4 baseColor;
    vec4 parameters;
    vec4 emissive;
    vec4 effects; // x=zap amount, y=zap phase, z=dissolve, w=seed
} material;

layout(location = 0) out vec4 outColor;

float hash31(vec3 p) {
    p = fract(p * 0.1031);
    p += dot(p, p.yzx + 33.33);
    return fract((p.x + p.y) * p.z);
}

float noise3(vec3 p) {
    vec3 i = floor(p);
    vec3 f = fract(p);
    f = f * f * (3.0 - 2.0 * f);
    float n000 = hash31(i);
    float n100 = hash31(i + vec3(1, 0, 0));
    float n010 = hash31(i + vec3(0, 1, 0));
    float n110 = hash31(i + vec3(1, 1, 0));
    float n001 = hash31(i + vec3(0, 0, 1));
    float n101 = hash31(i + vec3(1, 0, 1));
    float n011 = hash31(i + vec3(0, 1, 1));
    float n111 = hash31(i + vec3(1, 1, 1));
    return mix(mix(mix(n000, n100, f.x), mix(n010, n110, f.x), f.y),
               mix(mix(n001, n101, f.x), mix(n011, n111, f.x), f.y), f.z);
}

float lightningTrail(vec3 p, float seed, float phase) {
    // Thin, branching, crawling electrical filaments in world space.
    vec3 q = p * 3.6 + vec3(seed * 13.7, phase * 3.1, seed * 7.3);
    float warp = noise3(q * 0.65 + vec3(0.0, phase * 2.3, 0.0)) * 2.2;
    float a = abs(noise3(q + vec3(warp, 0.0, phase)) - 0.5);
    float b = abs(noise3(q * 2.15 + vec3(phase * 1.7, warp, seed)) - 0.5);
    float main = smoothstep(0.050, 0.004, a);
    float branch = smoothstep(0.032, 0.002, b) * 0.72;
    return clamp(main + branch, 0.0, 1.0);
}

float pcfShadow(sampler2D shadowMap, mat4 matrix, float cascBias, float texel, vec3 worldPos, vec3 normal, vec3 lightDir) {
    vec3 biasedPos = worldPos + normal * 0.065;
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
    if (material.effects.z > 0.001) {
        vec3 cell = floor(vWorldPosition * 72.0) + vec3(material.effects.w * 37.0);
        if (hash31(cell) < material.effects.z) {
            discard;
        }
    }
    vec4 base = texture(baseTexture, vUV0) * material.baseColor * vColor;
    float time = scene.cameraPosition.w;
    if (abs(vUV1.x+10001.0)<.25) {
        vec3 p = vWorldPosition*vec3(8,3,8)-vec3(0,time*4.,0);
        float warp = noise3(p*.7+vec3(0,time,0));
        float turbulence = noise3(p+warp*2.7)+.42*noise3(p*2.7+warp*3.);
        float heat = clamp(.55-vUV1.y+.76*turbulence,0.,1.);
        if (heat < .19) discard;
        vec3 flame = mix(vec3(1.3,.018,.002),vec3(3.2,.69,.012),smoothstep(.2,.82,heat));
        outColor = vec4(mix(flame,vec3(3.8,2.25,.44),pow(heat,6.)),0.);
        return;
    }
    if (abs(vUV1.x+10002.0)<.25) {
        vec2 p = (vWorldPosition.xz + vWorldPosition.yy)*9.;
        float wave = sin(p.x+sin(p.y+time*1.6))+cos(p.y-time+sin(p.x+time));
        float glint = pow(1.-abs(wave)*.5,10.);
        base.rgb *= .48 + .65*vUV1.y;
        base.rgb += vec3(.12,.45,.65)*glint*(.17+.83*vUV1.y);
    }
    if (material.emissive.a < 0.5) {
        // Unlit palette art: encode the linear albedo directly and flag the
        // pixel in alpha so the composite pass skips tone mapping/grade.
        outColor = vec4(base.rgb, 2.0);
        return;
    }
    vec3 lightmap = vec3(1.0);
    bool surfacePBR = material.parameters.x > 1.5;
    vec4 surface = vec4(0.5, 0.5, 1.0, 0.0);
    if (surfacePBR) {
        // R,G = OpenGL tangent-space normal XY; B = roughness; A = metallic.
        surface = texture(lightmapTexture, vUV0);
    } else if (material.parameters.x > 0.5) {
        lightmap = texture(lightmapTexture, vUV1).rgb;
    }

    vec3 normal = normalize(vNormal);
    if (surfacePBR) {
        // Derivative cotangent frame avoids a tangent vertex attribute.
        vec3 dp1 = dFdx(vWorldPosition);
        vec3 dp2 = dFdy(vWorldPosition);
        vec2 duv1 = dFdx(vUV0);
        vec2 duv2 = dFdy(vUV0);
        vec3 dp2perp = cross(dp2, normal);
        vec3 dp1perp = cross(normal, dp1);
        vec3 tangent = dp2perp * duv1.x + dp1perp * duv2.x;
        vec3 bitangent = dp2perp * duv1.y + dp1perp * duv2.y;
        float invmax = inversesqrt(max(dot(tangent, tangent), dot(bitangent, bitangent)) + 1e-8);
        vec2 nxy = surface.rg * 2.0 - 1.0;
        float nz = sqrt(max(1.0 - dot(nxy, nxy), 0.0));
        normal = normalize(mat3(tangent * invmax, bitangent * invmax, normal) * vec3(nxy, nz));
    }
    float roughness = surfacePBR ? clamp(surface.b, 0.05, 1.0) : 1.0;
    float metallic = surfacePBR ? clamp(surface.a, 0.0, 1.0) : 0.0;
    vec3 lightDir = normalize(-scene.lightDirection.xyz);
    vec3 viewDir = normalize(scene.cameraPosition.xyz - vWorldPosition);
    vec3 halfDir = normalize(lightDir + viewDir);

    float diffuse = max(dot(normal, lightDir), 0.0);
    float shininess = surfacePBR ? mix(128.0, 2.0, roughness * roughness) : max(material.parameters.y, 1.0);
    float specStrength = surfacePBR ? 0.04 + 0.72 * metallic : 0.25;
    float specular = pow(max(dot(normal, halfDir), 0.0), shininess) * specStrength;
    float sunShadow = shadowFactor(vWorldPosition, normal, lightDir);

    vec3 albedo = base.rgb;
    vec3 specColor = mix(vec3(1.0), albedo, metallic);
    vec3 diffuseAlbedo = albedo * (1.0 - metallic * 0.55);
    vec3 ambient = scene.ambientColor.rgb * lightmap;
    vec3 direct = scene.lightColor.rgb * diffuse * lightmap * sunShadow;
    vec3 spec = scene.lightColor.rgb * specular * specColor * lightmap * sunShadow;
    vec3 color = diffuseAlbedo * (ambient + direct) + spec;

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
        float ndl = max(dot(normal, ld), 0.0);
        vec3 h = normalize(ld + viewDir);
        float sp = pow(max(dot(normal, h), 0.0), shininess) * specStrength;
        vec3 lc = L.colorIntensity.rgb * atten;
        vec3 lit = diffuseAlbedo * lc * ndl * lightmap + lc * sp * specColor * lightmap;
        color += lit;
    }

    // Emissive materials glow independently of scene lighting.
    color += material.emissive.rgb * material.parameters.w;

    // Per-instance hit flash.
    float flash = clamp(material.parameters.z, 0.0, 1.0);
    if (flash > 0.001) {
        color = mix(color, vec3(1.0, 0.93, 0.80), flash * 0.72);
        color += vec3(0.6, 0.55, 0.45) * flash;
    }

    // Electrocution: crawling blue/white filaments and a cold fresnel rim.
    // Negative surface effect codes use the same push space as zap.
    if (material.effects.x < -1.5) {
        float rim = pow(1.-abs(dot(normal,viewDir)),2.);
        color = mix(color,color*vec3(.4,.8,1.)+vec3(.24,.64,.92)*(.3+rim),material.effects.y);
    } else if (material.effects.x < -.5) {
        vec3 p = vWorldPosition*vec3(9,4,9)-vec3(0,time*6.,0);
        float hot = smoothstep(.3,.8,noise3(p+noise3(p*.55)*2.));
        color *= mix(.18,.75,material.effects.y);
        color += vec3(2.,.33,.012)*hot*hot*material.effects.y;
    }
    float zap = clamp(material.effects.x, 0.0, 1.0);
    if (zap > 0.001) {
        float phase = material.effects.y;
        float seed = material.effects.w;
        float trail = lightningTrail(vWorldPosition * 1.7, seed, phase);
        float pulse = 0.65 + 0.35 * sin(phase * 42.0 + seed * 11.0);
        float fresnel = pow(1.0 - max(dot(normal, viewDir), 0.0), 2.2);
        float core = clamp(trail * (0.85 + 0.55 * fresnel) + fresnel * 0.30, 0.0, 1.4);
        vec3 cyan = vec3(0.10, 0.52, 1.0);
        vec3 hot = vec3(0.92, 0.98, 1.0);
        vec3 electric = mix(cyan, hot, smoothstep(0.28, 0.95, core));
        color = mix(color, color * 0.42 + electric * 0.55, clamp(zap * 0.72 * pulse, 0.0, 1.0));
        color += electric * core * zap * (0.75 + 1.65 * pulse);
    }

    // Ambient share of the final radiance. Written to alpha so the composite
    // pass can apply SSAO to ambient light without darkening emissives or fog.
    float aoWeight = dot(ambient * albedo, vec3(0.2126, 0.7152, 0.0722)) /
                     max(dot(color, vec3(0.2126, 0.7152, 0.0722)), 0.0001);

    // Distance fog blends toward the horizon color.
    if (scene.fogParams.w > 0.5) {
        float fogDist = distance(scene.cameraPosition.xyz, vWorldPosition);
        float fogFactor = smoothstep(scene.fogParams.x, scene.fogParams.y, fogDist);
        color = mix(color, scene.fogColor.rgb, fogFactor);
        aoWeight *= 1.0 - fogFactor;
    }

    outColor = vec4(color, clamp(aoWeight, 0.0, 1.0));
}
