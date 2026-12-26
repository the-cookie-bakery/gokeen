#version 450

layout(set = 0, binding = 0) uniform sampler2D fxTexture;
layout(set = 0, binding = 1) uniform sampler2D sceneDepth;

layout(push_constant) uniform FXPush {
    mat4 viewProjection;
    vec4 depthParams; // x=near, y=far, z=time, w=unused
    vec4 clipPlane;
} fx;

layout(location = 0) in vec2 vUV;
layout(location = 1) in vec4 vColor;
layout(location = 2) in vec2 vParams;
layout(location = 3) in float vViewDepth;
layout(location = 4) in vec3 vWorldPosition;

layout(location = 0) out vec4 outColor;

float linearDepth(float d, float near, float far) {
    return (near * far) / max(far - d * (far - near), 0.0001);
}

void main() {
    if (dot(fx.clipPlane.xyz, vWorldPosition) + fx.clipPlane.w < 0.0) {
        discard;
    }
    vec4 texel = texture(fxTexture, vUV);
    vec4 color = texel * vColor;
    vec2 depthUV = gl_FragCoord.xy / vec2(textureSize(sceneDepth, 0));
    float sceneD = texture(sceneDepth, depthUV).r;
    if (sceneD < 0.99999) {
        float near = fx.depthParams.x;
        float far = fx.depthParams.y;
        float fragmentLin = linearDepth(gl_FragCoord.z, near, far);
        float sceneLin = linearDepth(sceneD, near, far);
        float softness = vParams.x;
        // Reject pixels clearly behind opaque geometry; tolerate small offsets
        // so surface-aligned decals and blob shadows stay visible.
        if (fragmentLin > sceneLin + vParams.y) {
            discard;
        }
        if (softness > 0.0001) {
            float fade = clamp((sceneLin - fragmentLin) / softness, 0.0, 1.0);
            fade = fade * fade * (3.0 - 2.0 * fade);
            color.a *= fade;
            if (color.a <= 0.002) {
                discard;
            }
        }
    }
    outColor = color;
}
