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
    if (portal.viewport.z < 0.) {
        float progress = -portal.viewport.z-1.;
        vec2 q = p*vec2(4.,6.);
        float frost = noise(q*7.)*.6 + noise(q*25.)*.4;
        vec2 edge = min(p,1.-p);
        float rim = 1.-smoothstep(.0,.11,min(edge.x,edge.y)+.04*(frost-.5));
        // Distances to the closest two crystal seeds form branching fractures.
        vec2 nearest = vec2(8.);
        q += .08*noise(q*5.);
        for (int i=-1;i<=1;i++) for (int j=-1;j<=1;j++) {
            vec2 cell = floor(q)+vec2(i,j);
            float d = length(cell+vec2(hash(cell),hash(cell+13.))-q);
            nearest = vec2(min(nearest.x,d),min(nearest.y,max(nearest.x,d)));
        }
        float vein = 1.-smoothstep(.0,.018+.045*progress,nearest.y-nearest.x);
        vein *= smoothstep(.63-progress*.65,.82-progress*.65,frost);
        float bubbles = 1.-smoothstep(.015,.05,nearest.x);
        float sheen = pow(max(0.,cos(p.x*11.+p.y*6.+t*.6)),20.);
        float white = clamp(.72*rim+vein+.5*bubbles+.22*sheen,0.,1.);
        vec3 ice = mix(vec3(.12,.52,.86)+.21*frost,vec3(1.2,1.52,1.7),white);
        outColor = vec4(ice,portal.tint.a*(.18+.16*frost+.62*white));
        return;
    }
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
