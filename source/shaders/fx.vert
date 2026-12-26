#version 450

layout(location = 0) in vec3 inPosition;
layout(location = 1) in vec2 inUV;
layout(location = 2) in vec4 inColor;
layout(location = 3) in vec2 inParams; // x=softness, y=depth tolerance

layout(push_constant) uniform FXPush {
    mat4 viewProjection;
    vec4 depthParams; // x=near, y=far, z=time, w=unused
    vec4 clipPlane;
} fx;

layout(location = 0) out vec2 vUV;
layout(location = 1) out vec4 vColor;
layout(location = 2) out vec2 vParams;
layout(location = 3) out float vViewDepth;
layout(location = 4) out vec3 vWorldPosition;

void main() {
    vec4 clip = fx.viewProjection * vec4(inPosition, 1.0);
    gl_Position = clip;
    vUV = inUV;
    vColor = inColor;
    vParams = inParams;
    vViewDepth = -clip.w;
    vWorldPosition = inPosition;
}
