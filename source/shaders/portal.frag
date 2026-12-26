#version 450

layout(set = 0, binding = 0) uniform sampler2D portalTexture;

layout(push_constant) uniform PortalPush {
    mat4 viewProjection;
    mat4 model;
    vec4 tint;
    vec4 viewport;
    vec4 clipPlane;
} portal;

layout(location = 0) in vec2 vUV;
layout(location = 1) in vec3 vWorldPosition;
layout(location = 0) out vec4 outColor;

void main() {
    if (dot(portal.clipPlane.xyz, vWorldPosition) + portal.clipPlane.w < 0.0) {
        discard;
    }
    // The virtual camera shares our projection and aspect, so the destination
    // render can be sampled directly in screen space for correct parallax.
    vec2 screenUV = gl_FragCoord.xy / max(portal.viewport.xy, vec2(1.0));
    vec3 color = texture(portalTexture, screenUV).rgb;
    vec2 edge = abs(vUV - 0.5) * 2.0;
    float rim = smoothstep(0.88, 1.0, max(edge.x, edge.y));
    color = color * portal.tint.rgb + portal.tint.rgb * rim * 0.35;
    outColor = vec4(color, 1.0);
}
