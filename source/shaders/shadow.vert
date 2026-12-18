#version 450

layout(location = 0) in vec3 inPosition;

layout(set = 0, binding = 0) uniform ShadowUniforms {
    mat4 viewProjection;
} shadow;

layout(push_constant) uniform MaterialPush {
    mat4 model;
    vec4 baseColor;
    vec4 parameters;
    vec4 emissive;
} material;

void main() {
    gl_Position = shadow.viewProjection * material.model * vec4(inPosition, 1.0);
}
