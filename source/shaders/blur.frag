#version 450

layout(set = 0, binding = 0) uniform sampler2D sceneTexture;
layout(set = 0, binding = 1) uniform sampler2D bloomTexture;

layout(push_constant) uniform BlurParams {
    vec4 direction; // xy = texel step
} blur;

layout(location = 0) in vec2 vUV;
layout(location = 0) out vec4 outColor;

void main() {
    vec2 stepUV = blur.direction.xy;
    vec3 color = texture(sceneTexture, vUV).rgb * 0.227027;
    color += texture(sceneTexture, vUV + stepUV * 1.0).rgb * 0.1945946;
    color += texture(sceneTexture, vUV - stepUV * 1.0).rgb * 0.1945946;
    color += texture(sceneTexture, vUV + stepUV * 2.0).rgb * 0.1216216;
    color += texture(sceneTexture, vUV - stepUV * 2.0).rgb * 0.1216216;
    color += texture(sceneTexture, vUV + stepUV * 3.0).rgb * 0.054054;
    color += texture(sceneTexture, vUV - stepUV * 3.0).rgb * 0.054054;
    color += texture(sceneTexture, vUV + stepUV * 4.0).rgb * 0.016216;
    color += texture(sceneTexture, vUV - stepUV * 4.0).rgb * 0.016216;
    outColor = vec4(color, 1.0);
}
