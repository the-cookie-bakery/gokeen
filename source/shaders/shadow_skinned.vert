#version 450

layout(location = 0) in vec3 inPosition;
layout(location = 5) in uvec4 inJoints;
layout(location = 6) in vec4 inWeights;

layout(set = 0, binding = 0) uniform ShadowUniforms {
    mat4 viewProjection;
} shadow;

layout(set = 1, binding = 0) uniform BonePalette {
    mat4 bones[64];
} palette;

layout(push_constant) uniform MaterialPush {
    mat4 model;
    vec4 baseColor;
    vec4 parameters;
    vec4 emissive;
} material;

void main() {
    mat4 skin = palette.bones[inJoints.x] * inWeights.x
              + palette.bones[inJoints.y] * inWeights.y
              + palette.bones[inJoints.z] * inWeights.z
              + palette.bones[inJoints.w] * inWeights.w;
    vec4 local = skin * vec4(inPosition, 1.0);
    gl_Position = shadow.viewProjection * material.model * local;
}
