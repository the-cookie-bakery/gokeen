#version 450

layout(location = 0) in vec3 inPosition;
layout(location = 1) in vec3 inNormal;
layout(location = 2) in vec2 inUV0;
layout(location = 3) in vec2 inUV1;
layout(location = 4) in vec4 inColor;

struct Light {
    vec4 posRadius, colorIntensity, dirType, cone;
};

layout(set = 0, binding = 0) uniform SceneUniforms {
    mat4 viewProjection;
    vec4 cameraPosition;
    vec4 lightDirection;
    vec4 lightColor;
    vec4 ambientColor;
    vec4 fogColor, fogParams, skyZenith, skyHorizon, skyGround, lightParams;
    mat4 shadowMatrices[3];
    vec4 shadowParams, shadowSplits, shadowBiases, shadowTexels, cameraForward;
    Light lights[32];
    vec4 clipPlane;
    vec4 bites[8];
} scene;

layout(push_constant) uniform MaterialPush {
    mat4 model;
    vec4 baseColor;
    vec4 parameters;
} material;

layout(location = 0) out vec3 vNormal;
layout(location = 1) out vec2 vUV0;
layout(location = 2) out vec2 vUV1;
layout(location = 3) out vec4 vColor;
layout(location = 4) out vec3 vWorldPosition;

void main() {
    vec4 world = material.model * vec4(inPosition, 1.0);
    // See levels.addHazardMesh: procedural blocks reserve the second UV set.
    float t = scene.cameraPosition.w;
    float h = inUV1.y;
    if (inUV1.x == -10001.0) {
        float phase = dot(world.xz, vec2(12.7, 7.3)) - h*7.0;
        world.xz += h * vec2(.075*sin(phase+t*9.0), .048*cos(phase+t*13.0));
        world.y -= .18*h*(.5+.5*sin(phase+t*11.0));
    } else if (inUV1.x == -10002.0) {
        world.y -= h*.014*(2.0+sin(world.x*6.0+t*2.7)+sin(world.z*5.0-t*3.4));
    } else if (inUV1.x == -10003.0 || inUV1.x == -10004.0) {
        vec3 axis = inUV1.x == -10003.0 ? vec3(1,0,0) : vec3(0,0,1);
        vec3 hinge = world.xyz-axis*h;
        float close = .12+.09*sin(t*3.0+dot(hinge.xz, vec2(1,2)));
        for (int i=0; i<8; ++i) {
            vec3 d = abs(hinge-scene.bites[i].xyz);
            if (max(max(d.x,d.z),d.y)<.51) close = max(close,scene.bites[i].w);
        }
        // Close from the hinge rather than flattening the shell itself.
        float rise = clamp(world.y-floor(world.y-.001),0.,1.);
        world.xyz -= axis*sign(h)*min(abs(h),.32*rise)*close;
    }
    gl_Position = scene.viewProjection * world;
    vNormal = normalize(mat3(material.model) * inNormal);
    vUV0 = inUV0;
    vUV1 = inUV1;
    vColor = inColor;
    vWorldPosition = world.xyz;
}
