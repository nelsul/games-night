import Foundation

extension Folia {
	/// The game's shaders, in the Metal Shading Language. They are compiled when the stage opens
	/// (`makeLibrary(source:)`) instead of with the app: building the app then needs no Metal toolchain,
	/// which Xcode downloads apart. Every name starts with folia_.
	static let shaders = #"""
#include <metal_stdlib>
using namespace metal;

struct FoliaUniforms {
	float4x4 viewProj;
	float4x4 lightViewProj;
	float4 cameraPos;    // xyz, w: time in seconds
	float4 cameraRight;
	float4 cameraUp;
	float4 sunDir;       // toward the sun; w: how dark its shadows are
	float4 sunColor;
	float4 skyLight;     // ambient light from above
	float4 groundLight;  // and bounced from the street
	float4 fogColor;
	float4 fog;          // x: where it starts, y: where it is full, z: night (0...1)
	float4 zenith;
	float4 horizon;
	float4 street;       // half width, where the square starts, where it is full, the square's half width
};

struct FoliaVertex {
	float3 position [[attribute(0)]];
	float3 normal [[attribute(1)]];
	float2 uv [[attribute(2)]];
	float part [[attribute(3)]];
};

// One drawn thing. A mesh's triangles carry a part number that picks one of its colors.
struct FoliaInstance {
	float4 posYaw;     // xyz, w: turn around y
	float4 sizePhase;  // xyz scale, w: where in its motion it is
	float4 misc;       // x: motion, y: flash (0...1), z: motion speed, w: material
	float4 c0;
	float4 c1;
	float4 c2;
};

struct FoliaLit {
	float4 position [[position]];
	float3 world;
	float3 normal;
	float3 color;
	float2 uv;
	float4 light;
	float flash [[flat]];
	float material [[flat]];
	float seed [[flat]];
};

static float folia_hash(float2 p) {
	float3 q = fract(float3(p.xyx) * 0.1031);
	q += dot(q, q.yzx + 33.33);
	return fract((q.x + q.y) * q.z);
}

// How a thing moves by itself, in its own space (y up, z forward).
static float3 folia_pose(float3 p, FoliaInstance inst, float time) {
	float motion = inst.misc.x;
	float ph = inst.sizePhase.w + time * inst.misc.z;
	if (motion == 1) {
		// A folião running: hops, squashes on landing, leans into the run.
		float hop = abs(sin(ph));
		p.y *= 1.0 + 0.12 * (hop - 0.5);
		p.xz *= 1.0 - 0.07 * (hop - 0.5);
		p.y += hop * 0.15;
		p.z += p.y * 0.18;
		p.x += sin(ph * 0.5) * 0.05 * p.y;
	} else if (motion == 2) {
		// Dancing on the spot.
		p.x += sin(ph) * 0.2 * p.y;
		p.y *= 1.0 + 0.06 * sin(ph * 2.0);
	} else if (motion == 3) {
		// A giant puppet rocking as it walks.
		p.x += sin(ph) * 0.14 * p.y;
		p.z += cos(ph * 0.7) * 0.06 * p.y;
	} else if (motion == 4) {
		// A little flag hanging from its string.
		p.z += sin(ph + p.x * 2.0) * 0.22 * -p.y;
	} else if (motion == 5) {
		// A balloon.
		p.y += sin(ph) * 0.07;
		p.x += sin(ph * 0.63) * 0.05;
	}
	return p;
}

static float3 folia_place(float3 p, FoliaInstance inst) {
	p *= inst.sizePhase.xyz;
	float c = cos(inst.posYaw.w), s = sin(inst.posYaw.w);
	return float3(p.x * c + p.z * s, p.y, -p.x * s + p.z * c) + inst.posYaw.xyz;
}

vertex FoliaLit folia_lit_vertex(FoliaVertex in [[stage_in]], constant FoliaUniforms &u [[buffer(1)]],
	const device FoliaInstance *instances [[buffer(2)]], uint id [[instance_id]]) {
	FoliaInstance inst = instances[id];
	float3 world = folia_place(folia_pose(in.position, inst, u.cameraPos.w), inst);
	float c = cos(inst.posYaw.w), s = sin(inst.posYaw.w);
	float3 n = in.normal / max(inst.sizePhase.xyz, float3(0.0001));
	FoliaLit out;
	out.position = u.viewProj * float4(world, 1);
	out.world = world;
	out.normal = float3(n.x * c + n.z * s, n.y, -n.x * s + n.z * c);
	out.color = in.part < 0.5 ? inst.c0.rgb : in.part < 1.5 ? inst.c1.rgb : in.part < 2.5 ? inst.c2.rgb : in.part < 3.5 ? float3(0.9) : float3(0.035);
	// On a wall, uv counts meters, so windows keep their size whatever the building's.
	float3 size = inst.sizePhase.xyz;
	float across = abs(in.normal.x) > 0.5 ? size.z : size.x;
	out.uv = inst.misc.w == 1 ? in.uv * float2(across, size.y) : in.uv;
	out.light = u.lightViewProj * float4(world, 1);
	out.flash = inst.misc.y;
	out.material = inst.misc.w;
	out.seed = inst.posYaw.x * 7.3 + inst.posYaw.z * 3.1;
	return out;
}

vertex float4 folia_shadow_vertex(FoliaVertex in [[stage_in]], constant FoliaUniforms &u [[buffer(1)]],
	const device FoliaInstance *instances [[buffer(2)]], uint id [[instance_id]]) {
	FoliaInstance inst = instances[id];
	return u.lightViewProj * float4(folia_place(folia_pose(in.position, inst, u.cameraPos.w), inst), 1);
}

static float folia_shadow(float4 light, depth2d<float> map, sampler compare) {
	float3 p = light.xyz / light.w;
	float2 uv = float2(p.x, -p.y) * 0.5 + 0.5;
	if (uv.x < 0 || uv.x > 1 || uv.y < 0 || uv.y > 1) return 1;
	float lit = 0;
	float texel = 1.0 / float(map.get_width());
	for (int y = 0; y < 2; y++) {
		for (int x = 0; x < 2; x++) {
			lit += map.sample_compare(compare, uv + (float2(x, y) - 0.5) * texel * 1.5, p.z - 0.0012);
		}
	}
	return lit * 0.25;
}

static float3 folia_shade(float3 albedo, float3 n, float3 world, float shadow, constant FoliaUniforms &u) {
	float sun = saturate(dot(n, u.sunDir.xyz) * 0.6 + 0.4);
	float3 ambient = mix(u.groundLight.rgb, u.skyLight.rgb, n.y * 0.5 + 0.5);
	float3 view = normalize(u.cameraPos.xyz - world);
	float rim = pow(1.0 - saturate(dot(n, view)), 3.0);
	float3 color = albedo * (ambient + u.sunColor.rgb * sun * mix(1.0 - u.sunDir.w, 1.0, shadow));
	return color + rim * 0.12 * u.skyLight.rgb;
}

static float3 folia_fog(float3 color, float3 world, constant FoliaUniforms &u) {
	float d = distance(world, u.cameraPos.xyz);
	return mix(color, u.fogColor.rgb, smoothstep(u.fog.x, u.fog.y, d) * 0.85);
}

fragment float4 folia_lit_fragment(FoliaLit in [[stage_in]], constant FoliaUniforms &u [[buffer(1)]],
	depth2d<float> shadowMap [[texture(0)]], sampler compare [[sampler(0)]]) {
	float3 n = normalize(in.normal);
	float3 albedo = in.color;
	float glow = 0;
	if (in.material == 1 && abs(n.y) < 0.5) {
		// A house front: rows of windows, some lit at night, over a plain ground floor.
		float2 g = float2(in.uv.x / 1.5, (in.uv.y - 0.4) / 1.8);
		float2 f = fract(g);
		float2 cell = floor(g);
		float window = step(0.24, f.x) * step(f.x, 0.76) * step(0.2, f.y) * step(f.y, 0.78) * step(0.0, g.y);
		float lit = step(0.45, folia_hash(cell + in.seed)) * u.fog.z;
		float3 pane = mix(float3(0.05, 0.08, 0.13), float3(1.0, 0.78, 0.36), lit);
		albedo = mix(albedo, pane, window);
		glow = window * lit;
	}
	float shadow = folia_shadow(in.light, shadowMap, compare);
	float3 color = folia_shade(albedo, n, in.world, shadow, u);
	if (in.material == 2) {
		// Banners and painted strips keep their color in any light.
		color = albedo * (0.82 + 0.18 * shadow);
	}
	color = mix(color, albedo * 1.6, glow);
	color = mix(color, float3(1.0), in.flash * (in.material == 2 ? 0.3 : 0.65));
	return float4(folia_fog(color, in.world, u), 1);
}

// MARK: The ground

struct FoliaGround {
	float4 position [[position]];
	float3 world;
	float4 light;
};

vertex FoliaGround folia_ground_vertex(uint vid [[vertex_id]], constant FoliaUniforms &u [[buffer(1)]]) {
	float2 corner = float2(vid & 1, vid >> 1);
	float3 world = float3(mix(-70.0, 70.0, corner.x), 0, mix(-26.0, 110.0, corner.y));
	FoliaGround out;
	out.position = u.viewProj * float4(world, 1);
	out.world = world;
	out.light = u.lightViewProj * float4(world, 1);
	return out;
}

static float3 folia_confetti(float h) {
	float3 colors[5] = { float3(1.0, 0.25, 0.3), float3(1.0, 0.8, 0.1), float3(0.1, 0.75, 0.9), float3(0.3, 0.85, 0.35), float3(0.95, 0.35, 0.85) };
	return colors[int(h * 4.999)];
}

fragment float4 folia_ground_fragment(FoliaGround in [[stage_in]], constant FoliaUniforms &u [[buffer(1)]],
	depth2d<float> shadowMap [[texture(0)]], sampler compare [[sampler(0)]]) {
	float x = in.world.x, z = in.world.z;
	float t = saturate((z - u.street.y) / (u.street.z - u.street.y));
	float halfw = mix(u.street.x, u.street.w, t * t * (3.0 - 2.0 * t));
	float ax = abs(x);
	float3 albedo;
	if (z < -1.6) {
		// Behind the cannon: the pavement goes on.
		albedo = float3(0.33, 0.31, 0.3);
	} else if (ax < halfw) {
		if (z < u.street.y + 1.0) {
			// Cobblestones.
			float row = floor(z * 2.6);
			float2 g = float2(x * 1.9 + fmod(row, 2.0) * 0.5, z * 2.6);
			float2 f = fract(g);
			float edge = smoothstep(0.0, 0.09, min(min(f.x, 1.0 - f.x), min(f.y, 1.0 - f.y)));
			float tone = folia_hash(floor(g));
			albedo = mix(float3(0.16, 0.15, 0.16), mix(float3(0.34, 0.32, 0.33), float3(0.44, 0.41, 0.4), tone), edge);
		} else {
			// The square: two tones of stone in waves.
			float wave = sin(z * 0.9 + sin(x * 0.55) * 1.6);
			float band = smoothstep(-0.08, 0.08, wave);
			albedo = mix(float3(0.2, 0.2, 0.23), float3(0.7, 0.67, 0.6), band);
		}
		// The line the rivals must not cross.
		float line = step(0.25, z) * step(z, 0.55) * step(0.5, fract(x * 0.9));
		albedo = mix(albedo, float3(1.0, 0.85, 0.25), line);
		// Confetti left on the ground.
		float2 cell = floor(in.world.xz * 5.0);
		float h = folia_hash(cell);
		float2 spot = fract(in.world.xz * 5.0) - 0.5 - (float2(folia_hash(cell + 3.1), folia_hash(cell + 7.7)) - 0.5) * 0.6;
		float speck = step(0.9, h) * step(length(spot), 0.17);
		albedo = mix(albedo, folia_confetti(fract(h * 37.0)), speck);
	} else if (ax < halfw + 1.5) {
		// The sidewalk and its curb.
		float curb = step(ax, halfw + 0.22);
		float2 f = fract(float2(ax, z) * 0.9);
		float joint = smoothstep(0.0, 0.05, min(f.x, f.y));
		albedo = mix(float3(0.55, 0.52, 0.48) * mix(0.82, 1.0, joint), float3(0.78, 0.76, 0.72), curb);
	} else {
		albedo = float3(0.3, 0.28, 0.27);
	}
	float shadow = folia_shadow(in.light, shadowMap, compare);
	float3 color = folia_shade(albedo, float3(0, 1, 0), in.world, shadow, u);
	return float4(folia_fog(color, in.world, u), 1);
}

// MARK: The sky

struct FoliaSky {
	float4 position [[position]];
	float2 uv;
};

vertex FoliaSky folia_sky_vertex(uint vid [[vertex_id]]) {
	float2 p = float2((vid << 1) & 2, vid & 2);
	FoliaSky out;
	out.position = float4(p * 2.0 - 1.0, 1.0, 1.0);
	out.uv = p;
	return out;
}

fragment float4 folia_sky_fragment(FoliaSky in [[stage_in]], constant FoliaUniforms &u [[buffer(1)]]) {
	// The sky only shows in the top of the screen, so the whole gradient fits there.
	float up = saturate((in.uv.y - 0.72) / 0.28);
	float3 color = mix(u.horizon.rgb, u.zenith.rgb, pow(up, 0.8));
	float2 cell = floor(in.position.xy / 14.0);
	float star = step(0.985, folia_hash(cell)) * step(length(fract(in.position.xy / 14.0) - 0.5), 0.09);
	color += star * u.fog.z * up * 0.9;
	return float4(color, 1);
}

// MARK: Numbers and letters

struct FoliaGlyph {
	float4 posHeight;  // the middle of the glyph, w: its height in meters
	float4 uvRect;     // in the atlas: x, y, width, height
	float4 color;      // rgb, w: 1 turns it to face the camera
	float4 misc;       // x: width in meters, y: flash
};

struct FoliaText {
	float4 position [[position]];
	float2 uv;
	float3 color;
	float3 world;
};

vertex FoliaText folia_text_vertex(uint vid [[vertex_id]], constant FoliaUniforms &u [[buffer(1)]],
	const device FoliaGlyph *glyphs [[buffer(2)]], uint id [[instance_id]]) {
	FoliaGlyph g = glyphs[id];
	float2 corner = float2(vid & 1, vid >> 1);
	float3 right = g.color.w > 0.5 ? u.cameraRight.xyz : float3(1, 0, 0);
	float3 up = g.color.w > 0.5 ? u.cameraUp.xyz : float3(0, 1, 0);
	float3 world = g.posHeight.xyz + right * (corner.x - 0.5) * g.misc.x + up * (0.5 - corner.y) * g.posHeight.w;
	FoliaText out;
	out.position = u.viewProj * float4(world, 1);
	out.uv = g.uvRect.xy + corner * g.uvRect.zw;
	out.color = mix(g.color.rgb, float3(1), g.misc.y * 0.5);
	out.world = world;
	return out;
}

fragment float4 folia_text_fragment(FoliaText in [[stage_in]], constant FoliaUniforms &u [[buffer(1)]],
	texture2d<float> atlas [[texture(0)]], sampler linear [[sampler(0)]]) {
	// The atlas holds white glyphs with a black outline, alpha already multiplied in.
	float4 t = atlas.sample(linear, in.uv);
	if (t.a < 0.02) discard_fragment();
	float fade = 1.0 - smoothstep(u.fog.x, u.fog.y, distance(in.world, u.cameraPos.xyz)) * 0.6;
	return float4(t.rgb * in.color, t.a) * fade;
}

// MARK: Confetti

struct FoliaSpeck {
	float4 posSize;  // xyz, w: size in meters
	float4 color;    // rgb, w: turn
};

struct FoliaSpeckOut {
	float4 position [[position]];
	float3 color;
};

vertex FoliaSpeckOut folia_speck_vertex(uint vid [[vertex_id]], constant FoliaUniforms &u [[buffer(1)]],
	const device FoliaSpeck *specks [[buffer(2)]], uint id [[instance_id]]) {
	FoliaSpeck s = specks[id];
	float2 corner = float2(vid & 1, vid >> 1) - 0.5;
	float c = cos(s.color.w), sn = sin(s.color.w);
	// A paper rectangle tumbling: it turns, and thins as it shows its edge.
	float2 p = float2(corner.x * c - corner.y * sn, corner.x * sn + corner.y * c) * float2(1.0, 0.35 + 0.65 * abs(cos(s.color.w * 1.7)));
	float3 world = s.posSize.xyz + (u.cameraRight.xyz * p.x + u.cameraUp.xyz * p.y) * s.posSize.w;
	FoliaSpeckOut out;
	out.position = u.viewProj * float4(world, 1);
	out.color = s.color.rgb;
	return out;
}

fragment float4 folia_speck_fragment(FoliaSpeckOut in [[stage_in]]) {
	return float4(in.color, 1);
}
"""#
}
