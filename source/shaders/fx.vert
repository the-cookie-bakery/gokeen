#version 450

layout(location = 0) in vec3 inPosition;
layout(location = 1) in vec2 inUV;
layout(location = 2) in vec4 inColor;

layout(push_constant) uniform FXPush {
    mat4 viewProjection;
} fx;

layout(location = 0) out vec2 vUV;
layout(location = 1) out vec4 vColor;

void main() {
    gl_Position = fx.viewProjection * vec4(inPosition, 1.0);
    vUV = inUV;
    vColor = inColor;
}
