#version 450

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

float hash(vec2 p) {
    return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453);
}

float noise(vec2 p) {
    vec2 i = floor(p);
    vec2 f = fract(p);
    f = f * f * (3.0 - 2.0 * f);
    return mix(mix(hash(i), hash(i + vec2(1.0, 0.0)), f.x),
               mix(hash(i + vec2(0.0, 1.0)), hash(i + vec2(1.0, 1.0)), f.x), f.y);
}

void main() {
    if (dot(portal.clipPlane.xyz, vWorldPosition) + portal.clipPlane.w < 0.0) {
        discard;
    }
    float t = portal.viewport.w;
    vec2 p = vUV;
    float flow = sin((p.x + p.y * 0.7) * 18.0 + t * 2.4) * 0.5 + 0.5;
    float fine = noise(p * vec2(34.0, 26.0) + vec2(t * 0.7, -t * 0.45));
    float pulse = 0.78 + 0.22 * sin(t * 3.1 + p.y * 5.0);
    vec2 edge = abs(p - 0.5) * 2.0;
    float rim = smoothstep(0.72, 1.0, max(edge.x, edge.y));
    float center = smoothstep(0.85, 0.0, length(p - 0.5));
    vec3 base = mix(vec3(0.72, 0.88, 1.0), vec3(1.0, 1.0, 1.0), 0.65 + 0.35 * flow);
    float energy = (1.35 + 0.55 * flow + 0.25 * fine + 0.45 * center) * pulse + rim * 0.9;
    outColor = vec4(base * energy * portal.tint.rgb, portal.tint.a);
}
