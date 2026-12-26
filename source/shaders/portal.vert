#version 450

layout(push_constant) uniform PortalPush {
    mat4 viewProjection;
    mat4 model;
    vec4 tint;
    vec4 viewport;
    vec4 clipPlane;
} portal;

layout(location = 0) out vec2 vUV;
layout(location = 1) out vec3 vWorldPosition;

void main() {
    vec2 corners[6] = vec2[6](
        vec2(-0.5, -0.5), vec2(0.5, -0.5), vec2(0.5, 0.5),
        vec2(-0.5, -0.5), vec2(0.5, 0.5), vec2(-0.5, 0.5)
    );
    vec2 c = corners[gl_VertexIndex];
    vec4 world = portal.model * vec4(c, 0.0, 1.0);
    gl_Position = portal.viewProjection * world;
    vUV = c + 0.5;
    vWorldPosition = world.xyz;
}
