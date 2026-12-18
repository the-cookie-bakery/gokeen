#version 450

layout(set = 0, binding = 0) uniform sampler2D sceneTexture;
layout(set = 0, binding = 1) uniform sampler2D bloomTexture;

layout(location = 0) in vec2 vUV;
layout(location = 0) out vec4 outColor;

void main() {
    vec3 color = texture(sceneTexture, vUV).rgb;
    color = min(color, vec3(16.0));
    float brightness = max(color.r, max(color.g, color.b));
    float soft = clamp((brightness - 0.85) / 0.6, 0.0, 1.0);
    outColor = vec4(color * soft, 1.0);
}
