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
} scene;

layout(location = 0) in vec3 inPosition;
layout(location = 1) in vec3 inNormal;
layout(location = 2) in vec2 inUV;
layout(location = 3) in vec4 inColor;
layout(location = 4) in vec4 inParams;

layout(location = 0) out vec3 vWorldPosition;
layout(location = 1) out vec3 vNormal;
layout(location = 2) out vec2 vUV;
layout(location = 3) out vec4 vColor;
layout(location = 4) out vec4 vParams;

void main() {
    vWorldPosition = inPosition;
    vNormal = inNormal;
    vUV = inUV;
    vColor = inColor;
    vParams = inParams;
    gl_Position = scene.viewProjection * vec4(inPosition, 1.0);
}
