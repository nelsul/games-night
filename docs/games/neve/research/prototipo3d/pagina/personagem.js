// The hero, put together from parts: one skeleton, hands and a head, and over them whatever is chosen, clothes and hair.
// The page that shows him (oficina.js) and the one that examines him (inspecao.js) use this same file, so what is
// measured is what is seen.
import * as THREE from 'three';
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';
import { CARREGA, Corpo, corte, DURA, GUARDA, MARCAS, pose } from './poses.js';

const $ = (id) => document.getElementById(id), V = (x = 0, y = 0, z = 0) => new THREE.Vector3(x, y, z), Q = () => new THREE.Quaternion(), M4 = () => new THREE.Matrix4(), rad = Math.PI / 180;
const glb = (f) => new GLTFLoader().loadAsync(`pecas/${f}.glb`), pic = (f) => new THREE.TextureLoader().loadAsync(f);
const [gltf, knight, heads, paint, knightPic, shortPic, tailPic, shieldPic, swordPic, ...faces] = await Promise.all([glb('corpo'), glb('cavaleiro'), glb('cabecas'), ...['bento.webp', 'pecas/cavaleiro.webp', 'pecas/cabelo-curto.webp', 'pecas/cabelo-rabo.webp', 'escudo.webp', 'espada.webp', ...['calmo', 'decidido', 'grito', 'dor', 'sorriso'].map((n) => `pecas/rosto-${n}.webp`)].map(pic)]);
for (const t of [paint, knightPic, shortPic, tailPic, ...faces]) t.flipY = false; for (const t of [paint, knightPic, shortPic, tailPic, shieldPic, swordPic, ...faces]) { t.colorSpace = THREE.SRGBColorSpace; t.anisotropy = 8; }

// ---- light like a drawing's: two tones with a soft edge between them ----
const ramp = (() => { const n = 128, d = new Uint8Array(n * 4); for (let i = 0; i < n; i++) { const x = i / (n - 1), s = THREE.MathUtils.smoothstep(x, 0.47, 0.545), v = Math.round(255 * s); d.set([v, v, v, 255], i * 4); } const t = new THREE.DataTexture(d, n, 1); t.minFilter = t.magFilter = THREE.LinearFilter; t.needsUpdate = true; return t; })();
const renderer = new THREE.WebGLRenderer({ canvas: $('c3') ?? document.createElement('canvas'), alpha: true, antialias: true }); renderer.shadowMap.enabled = true; renderer.shadowMap.type = THREE.PCFShadowMap;
const scene = new THREE.Scene(), camera = new THREE.PerspectiveCamera(17, 1, 0.1, 50);
// In the light, the painting's own colors; in the shade, a little darker and toward violet. The two always add up to one.
const SHADE = [0.6, 0.53, 0.62], shade = new THREE.AmbientLight(), sun = new THREE.DirectionalLight(); shade.color.setRGB(...SHADE); shade.intensity = sun.intensity = Math.PI; sun.color.setRGB(...SHADE.map((x) => 1.02 - x)); scene.add(shade, sun, sun.target);
sun.castShadow = true; sun.shadow.mapSize.set(2048, 2048); Object.assign(sun.shadow.camera, { left: -1.6, right: 1.6, top: 2.3, bottom: -0.6, near: 0.5, far: 12 }); sun.shadow.bias = -0.0006; sun.shadow.normalBias = 0.022; sun.shadow.radius = 3;
const ground = new THREE.Mesh(new THREE.PlaneGeometry(8, 8), new THREE.ShadowMaterial({ color: '#3a2a1c', opacity: 0.34 })); ground.rotation.x = -Math.PI / 2; ground.receiveShadow = true; scene.add(ground);
const toon = (map, more = {}) => new THREE.MeshToonMaterial({ map, gradientMap: ramp, ...more });
// The color of the hair: the painting keeps its lights and darks, and gives up its color. The brows follow it.
export const CORES = { palha: '#d6b579', castanho: '#674d3e', preto: '#3a3640', ruivo: '#b5562f', grisalho: '#a9a39c' };
const TINGE = { value: new THREE.Color(CORES.palha) }, MUCH = { value: 1 }, light = (hex) => { const c = new THREE.Color(hex); return c.r * 0.3 + c.g * 0.6 + c.b * 0.1; };
/** What changes in the painting before the light falls on it. hair is how light its own color is. */
const dye = (s, hair, brows) => { if (!hair) return; s.uniforms.tinge = TINGE; s.uniforms.howMuch = brows ? { value: 1 } : MUCH; s.fragmentShader = s.fragmentShader.replace('#include <common>', '#include <common>\nuniform vec3 tinge; uniform float howMuch;').replace('#include <map_fragment>', `#include <map_fragment>
	{ float l = dot(diffuseColor.rgb, vec3(.3, .6, .1)) / ${hair.toFixed(4)}, much = ${brows ? '1. - smoothstep(.62, .9, diffuseColor.a)' : '1.'}; diffuseColor.rgb = mix(diffuseColor.rgb, ${brows ? '.62 * ' : ''}tinge * min(l, 1.5) + vec3(.2) * max(l - 1.18, 0.), much * howMuch); }`); };
/** On the face nothing casts a shadow: an artist would leave it clean. */
function clean(m, hair, brows) {
	m.onBeforeCompile = (s) => { dye(s, hair, brows); s.vertexShader = s.vertexShader.replace('#include <common>', '#include <common>\nattribute float face; varying float vFace;').replace('#include <begin_vertex>', '#include <begin_vertex>\nvFace = face;');
		s.fragmentShader = s.fragmentShader.replace('#include <common>', '#include <common>\nvarying float vFace;').replace('#include <lights_fragment_begin>', THREE.ShaderChunk.lights_fragment_begin.replace(/\? (getShadow\( directionalShadowMap[^;]*?\)) : 1\.0;/, '? max( vFace, $1 ) : 1.0;')); };
	m.customProgramCacheKey = () => `clean${hair ?? ''}${brows ?? ''}`; return m;
}
/** The line around: the same shape a little bigger, seen from inside, in a dark version of its own color. */
const INK = { width: { value: 0.0052 } };
function ink(map, hair, cut) {
	const m = new THREE.MeshBasicMaterial({ map, side: THREE.BackSide, alphaTest: cut ? 0.5 : 0 });
	m.onBeforeCompile = (s) => { dye(s, hair); s.uniforms.inkWidth = INK.width; s.vertexShader = s.vertexShader.replace('#include <common>', '#include <common>\nuniform float inkWidth;\n#ifdef USE_SKINNING\nattribute vec3 inkN; attribute float inkW; attribute float inkZ;\n#endif').replace('#include <beginnormal_vertex>', '#ifdef USE_SKINNING\nvec3 objectNormal = inkN;\n#else\nvec3 objectNormal = normal;\n#endif').replace('#include <project_vertex>', `#include <project_vertex>
		#ifdef USE_SKINNING
		vec3 out3 = -transformedNormal; float some = inkW, back = .0035 + .03 * inkZ; // three.js turns the normals of a mesh seen from inside
		#else
		vec3 out3 = normalMatrix * normal; float some = 1., back = .002;
		#endif
		vec2 away = normalize((projectionMatrix * vec4(normalize(out3), 0.)).xy + 1e-5); gl_Position.xy += away * some * inkWidth * vec2(projectionMatrix[0][0] / projectionMatrix[1][1], 1.) * gl_Position.w;
		vec4 behind = projectionMatrix * vec4(mvPosition.xy, mvPosition.z - back, 1.); gl_Position.z = behind.z / behind.w * gl_Position.w; // a step back: small bumps get no line of their own`);
		s.fragmentShader = s.fragmentShader.replace('#include <map_fragment>', '#include <map_fragment>\n//dyed').replace('//dyed', '').replace('#include <alphamap_fragment>', '#include <alphamap_fragment>\ndiffuseColor.rgb = diffuseColor.rgb * vec3(.09, .065, .07) + vec3(.008, .005, .005);'); };
	m.customProgramCacheKey = () => `ink${hair ?? ''}`; return m;
}
/** A shape on a skeleton, drawn like the rest: its paint, and its line. */
function drawn(geo, skeleton, map, { hair, brows, cut, faceful = 0, bumps = 0 } = {}) {
	const n = geo.attributes.position.count, fill = (k, v) => { if (!geo.attributes[k]) geo.setAttribute(k, new THREE.BufferAttribute(new Float32Array(n).fill(v), 1)); }; geo.setAttribute('inkN', geo.attributes.inkN ?? geo.attributes.normal.clone()); fill('inkW', 1); fill('inkZ', bumps); fill('face', faceful);
	// Both sides are drawn: at the waist the shirt has a gap under the belt.
	const mesh = new THREE.SkinnedMesh(geo, clean(toon(map, { side: THREE.DoubleSide, alphaTest: cut ? 0.5 : 0 }), hair, brows)), line = new THREE.SkinnedMesh(geo, ink(map, hair, cut)); mesh.castShadow = mesh.receiveShadow = true;
	for (const m of [mesh, line]) { m.bind(skeleton, M4()); m.frustumCulled = false; } mesh.userData.line = line; return mesh;
}

// ---- the body: one skeleton, and the parts that go on it ----
const root = new THREE.Group(), body = gltf.scene; root.add(body); scene.add(root); body.updateMatrixWorld(true); knight.scene.updateMatrixWorld(true); heads.scene.updateMatrixWorld(true);
const plain = (n) => n.replace(/^mixamorig:?/, ''), bones = {}; body.traverse((o) => { if (o.isBone) bones[plain(o.name)] = o; }); const atRest = Object.fromEntries(Object.entries(bones).map(([k, b]) => [k, b.matrixWorld.clone()]));
const placed = (m) => { const p = V(), q = Q(); m.decompose(p, q, V()); return M4().compose(p, q, V(1, 1, 1)); }, found = (g, n) => { let r; g.traverse((o) => { if (o.isMesh && (o.name === n || o.parent?.name === n)) r ??= o; }); return r; };
/** Clothes made for another body: each bone of theirs goes where ours is, and takes its cloth along. */
// Plates have bones of their own, that follow the limb part of the way: [bone, limb, what it starts from, how much of the turn].
const plates = [], PLATES = { Ombreira1: ['Arm', 'Shoulder', 0.42], Ombreira2: ['Arm', 'Shoulder', 0.6], Ombreira3: ['Arm', 'Shoulder', 0.78], Joelheira: ['Leg', 'UpLeg', 0.5] };
function fitted(mesh) { const theirs = Object.fromEntries(mesh.skeleton.bones.map((b) => [plain(b.name), b.matrixWorld])), list = mesh.skeleton.bones.map((b) => { const n = plain(b.name); if (bones[n]) return bones[n]; const side = n.startsWith('Left') ? 'Left' : 'Right', [limb, from, much] = PLATES[n.slice(side.length)], own = new THREE.Bone(), up = bones[side + from]; atRest[n] = atRest[side + limb].clone(); theirs[n] = theirs[side + limb]; atRest[side + from].clone().invert().multiply(atRest[n]).decompose(own.position, own.quaternion, own.scale); own.name = n; up.add(own); plates.push({ own, side, limb: side + limb, from: limb === 'Arm' ? 'Spine2' : side + from, much, rest: placed(atRest[n]), at: own.position.clone() }); return own; }), inv = mesh.skeleton.bones.map((b, i) => { const n = plain(b.name), home = atRest[n]; return home.clone().invert().multiply(placed(home)).multiply(placed(theirs[n]).invert()).multiply(b.matrixWorld).multiply(mesh.skeleton.boneInverses[i]); }); return new THREE.Skeleton(list, inv); }
const own = found(body, 'tunica'), hands = found(body, 'maos'), armor = found(knight.scene, 'cavaleiro');
const roupas = { tunica: drawn(own.geometry, new THREE.Skeleton(own.skeleton.bones, own.skeleton.boneInverses), paint), cavaleiro: drawn(armor.geometry, fitted(armor), knightPic) }, maos = drawn(hands.geometry, new THREE.Skeleton(hands.skeleton.bones, hands.skeleton.boneInverses), paint);
for (const o of [own, hands]) o.removeFromParent();

// The head: made to stand where his was. Everything of it hangs from the head's bone; the neck bends with the neck.
const inPlace = (n) => { const o = found(heads.scene, n), g = o.geometry.clone(); return g.applyMatrix4(o.matrixWorld); }, skull = inPlace('cabeca'), shortHair = inPlace('curto'), tailHair = inPlace('rabo');
const mid = V(); { const p = skull.attributes.position; let c = 0; for (let i = 0; i < p.count; i++) if (p.getY(i) > 0.86) { mid.add(V().fromBufferAttribute(p, i)); c++; } mid.divideScalar(c); }
const neckOf = (y) => 1 - THREE.MathUtils.smoothstep(y, 0.832, 0.852);
function weigh(geo, of) { const n = geo.attributes.position.count, si = new Uint16Array(n * 4), sw = new Float32Array(n * 4); for (let i = 0; i < n; i++) of(i).forEach(([b, w], j) => { si[i * 4 + j] = b; sw[i * 4 + j] = w; }); geo.setAttribute('skinIndex', new THREE.BufferAttribute(si, 4)); geo.setAttribute('skinWeight', new THREE.BufferAttribute(sw, 4)); }
/** A face lit as a ball: no hard shadows under the nose and the brows. Hair is lit as the ball itself. */
function soft(geo, hair) {
	const p = geo.attributes.position, n = geo.attributes.normal, N = p.count, v = V(), m = V(), FRONT = V(1, 0.75, 0).normalize(), mark = new Float32Array(N), inkW = new Float32Array(N).fill(1); geo.setAttribute('inkN', n.clone());
	for (let i = 0; i < N; i++) {
		v.fromBufferAttribute(p, i); const neck = hair ? 0 : neckOf(v.y), front = m.fromBufferAttribute(n, i).x; mark[i] = hair ? 0.96 : 1 - neck; v.sub(mid);
		if (!hair && front > 0.15 && v.x > 0) inkW[i] = 1 - THREE.MathUtils.smoothstep(front, 0.15, 0.4); // the line keeps the true shape; inside the face there is none
		v.normalize(); const was = m.clone(); m.lerp(v, hair ? 1 : 0.86); if (!hair) m.multiplyScalar(0.4).add(FRONT); m.normalize().lerp(was, neck).normalize(); n.setXYZ(i, m.x, m.y, m.z);
	}
	geo.setAttribute('face', new THREE.BufferAttribute(mark, 1)); geo.setAttribute('inkW', new THREE.BufferAttribute(inkW, 1)); n.needsUpdate = true;
}
const upTop = new THREE.Skeleton([bones.Head, bones.Neck], ['Head', 'Neck'].map((k) => atRest[k].clone().invert()));
soft(skull, false); weigh(skull, (i) => { const k = neckOf(skull.attributes.position.getY(i)); return [[0, 1 - k], [1, k]]; }); soft(shortHair, true); weigh(shortHair, () => [[0, 1]]); soft(tailHair, true);
// The ponytail has three bones of its own, from the cord to the tip.
const tail = (() => {
	const p = tailHair.attributes.position, u = tailHair.attributes.uv1, at = (lo, hi) => { const c = V(); let n = 0; for (let i = 0; i < p.count; i++) if (u.getX(i) > lo && u.getX(i) < hi) { c.add(V().fromBufferAttribute(p, i)); n++; } return c.divideScalar(n || 1); }, spots = [at(0.001, 0.22), at(0.36, 0.48), at(0.64, 0.76)], list = [];
	spots.forEach((s, i) => { const b = new THREE.Bone(), up = i ? M4().makeTranslation(spots[i - 1]) : atRest.Head; up.clone().invert().multiply(M4().makeTranslation(s)).decompose(b.position, b.quaternion, b.scale); (i ? list[i - 1] : bones.Head).add(b); b.userData.rest = b.quaternion.clone(); b.name = `rabo${i + 1}`; list.push(b); });
	weigh(tailHair, (i) => { const t = u.getX(i); if (t < 0.02) return [[0, 1]]; const a = THREE.MathUtils.smoothstep(t, 0.02, 0.2), b = THREE.MathUtils.smoothstep(t, 0.26, 0.56), c = THREE.MathUtils.smoothstep(t, 0.54, 0.84); return [[0, 1 - a], [1, a * (1 - b)], [2, a * b * (1 - c)], [3, a * b * c]]; });
	return { list, skeleton: new THREE.Skeleton([bones.Head, ...list], [atRest.Head.clone().invert(), ...spots.map((s) => M4().makeTranslation(s.clone().negate()))]) };
})();
const STRAW = light('#d6b579'), BROWN = light('#674d3e'), cabeca = drawn(skull, upTop, faces[0], { hair: light('#b99a5c'), brows: true, bumps: 1 }), cabelos = { curto: drawn(shortHair, upTop, shortPic, { hair: STRAW, cut: true, bumps: 1 }), rabo: drawn(tailHair, tail.skeleton, tailPic, { hair: BROWN, cut: true, bumps: 1 }), careca: null };
// The tufts of the fur collar get no line of their own.
{ const g = roupas.cavaleiro.geometry, u = g.attributes.uv, z = g.attributes.inkZ, c = document.createElement('canvas'), k = 512; c.width = c.height = k; const x = c.getContext('2d', { willReadFrequently: true }); x.drawImage(knightPic.image, 0, 0, k, k); const d = x.getImageData(0, 0, k, k).data; for (let i = 0; i < u.count; i++) { const o = (Math.min(k - 1, Math.floor(u.getY(i) * k)) * k + Math.min(k - 1, Math.floor(u.getX(i) * k))) * 4; if (d[o] > 165 && d[o] - d[o + 2] > 24) z.setX(i, 0.7); } }
for (const m of [...Object.values(roupas), maos, cabeca, ...Object.values(cabelos)]) if (m) root.add(m, m.userData.line);
body.scale.multiplyScalar(1.8); root.updateMatrixWorld(true);
// What he has on now.
const usa = { roupa: 'tunica', cabelo: 'curto', cor: 'palha' }; let lines = true;
/** Changes clothes, hair or the color of the hair. */
export function veste(o = {}) {
	Object.assign(usa, o); for (const [set, on] of [[roupas, usa.roupa], [cabelos, usa.cabelo]]) for (const k in set) if (set[k]) set[k].visible = set[k].userData.line.visible = k === on; TINGE.value.set(CORES[usa.cor] ?? usa.cor); MUCH.value = usa.cor === { curto: 'palha', rabo: 'castanho' }[usa.cabelo] ? 0 : 1; /* its own color is the painting itself */ linhas(lines);
}
/** The parts he has on. */
export const malhas = () => [roupas[usa.roupa], maos, cabeca, cabelos[usa.cabelo]].filter(Boolean);
/** With the line around, or without it. */
export function linhas(on) { lines = on; for (const m of malhas()) m.userData.line.visible = on; }

// ---- what he carries, made from the paintings ----
const pixels = (t) => { const i = t.image, c = document.createElement('canvas'); c.width = i.width; c.height = i.height; const g = c.getContext('2d'); g.drawImage(i, 0, 0); return g.getImageData(0, 0, i.width, i.height); };
function build(pos, uv, idx) { const g = new THREE.BufferGeometry(); g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3)); g.setAttribute('uv', new THREE.Float32BufferAttribute(uv, 2)); g.setIndex(idx); g.computeVertexNormals(); return g; }
function thing(geo, map) { const g = new THREE.Group(), a = new THREE.Mesh(geo, toon(map, { side: THREE.DoubleSide })), b = new THREE.Mesh(geo, ink(map)); a.castShadow = a.receiveShadow = true; g.add(a, b); return g; }
const sword = (() => { // each row of the painting gives the width; what the row belongs to gives the section
	const { width: w, height: h, data } = pixels(swordPic), L = 0.86, k = L / h, pos = [], uv = [], idx = [], rows = 120, n = 16;
	const PARTS = [[0, 0.02, 0.004, 1], [0.02, 0.692, 0.0075, 1], [0.692, 0.74, 0.013, 5], [0.74, 0.925, 0.0125, 2], [0.925, 1.01, 0.02, 2.4]]; // from, to, half thickness, roundness: 1 a blade's diamond, 2 round, 5 a bar
	for (let r = 0; r <= rows; r++) {
		const f = r / rows, y = Math.min(h - 1, Math.round(f * (h - 1))), [, , t, e] = PARTS.find((p) => f < p[1]); let a = w, b = 0; for (let x = 0; x < w; x++) if (data[(y * w + x) * 4 + 3] > 120) { a = Math.min(a, x); b = Math.max(b, x); } if (b < a) a = b = w / 2;
		for (let i = 0; i < n; i++) { const q = (i / n) * Math.PI * 2, c = Math.cos(q), z = Math.sin(q), m = (Math.abs(c) ** e + Math.abs(z) ** e) ** (-1 / e), u = c * m; pos.push(((a + b) / 2 - w / 2 + (u * (b - a)) / 2) * k, (0.832 - f) * L, z * m * Math.min(t, e === 1 ? t : ((b - a) * k) / 2)); uv.push(((a + b) / 2 + u * (b - a) * 0.485 + 0.5) / w, 1 - y / h); }
	}
	for (let r = 0; r < rows; r++) for (let i = 0; i < n; i++) { const a = r * n + i, b = r * n + ((i + 1) % n); idx.push(a, b, a + n, b, b + n, a + n); }
	const g = thing(build(pos, uv, idx), swordPic); g.userData.alca = [[0, 0.075, 0], [0, -0.055, 0]]; g.userData.lamina = [0.13, 0.71];
	// A blade is too thin for the shadow map: a thicker one, that nobody sees, casts its shadow.
	const cast = new THREE.Mesh(new THREE.BoxGeometry(0.05, 0.6, 0.03), new THREE.MeshBasicMaterial({ colorWrite: false, depthWrite: false })); cast.position.y = 0.4; cast.castShadow = true; g.add(cast); return g;
})();
const shield = (() => {
	// The front is the painting. The back is planks: the painting's own wood, away from the bell, laid side by side.
	const R = 0.335, n = 48, m = 8, side = (rings) => { const pos = [], uv = [], idx = []; for (const [r, z] of rings) for (let i = 0; i < n; i++) { const a = (i / n) * Math.PI * 2, x = Math.cos(a) * r, y = Math.sin(a) * r; pos.push(x * R, y * R, z); uv.push(0.5 + x * 0.495, 0.5 + y * 0.495); } for (let j = 0; j < rings.length - 1; j++) for (let i = 0; i < n; i++) { const a = j * n + i, b = j * n + ((i + 1) % n); idx.push(a, a + n, b, b, a + n, b + n); } return build(pos, uv, idx); };
	const front = []; for (let j = 0; j <= m; j++) { const r = Math.max(j / m, 0.001); front.push([r, 0.075 * (1 - r * r) + (r > 0.9 ? 0.012 : 0)]); } front.push([1, -0.03], [0.9, -0.03]);
	const back = [[0.9, -0.03], [0.895, -0.012]]; for (let j = 5; j >= 0; j--) { const r = Math.max((j / 6) * 0.9, 0.001); back.push([r, -0.02 + 0.06 * (1 - r * r)]); }
	const planks = (() => { const i = shieldPic.image, w = i.width, h = i.height, c = document.createElement('canvas'); c.width = c.height = 512; const g = c.getContext('2d'), P = 7; for (let k = 0; k < P; k++) { g.save(); g.translate((k * 512) / P, 0); if (k % 2) { g.translate(0, 512); g.scale(1, -1); } g.drawImage(i, w * (k % 3 === 1 ? 0.79 : 0.125), h * 0.36, w * 0.075, h * 0.26, 0, 0, 512 / P, 512); g.restore(); g.fillStyle = 'rgba(44,24,14,.85)'; g.fillRect((k * 512) / P - 1.5, 0, 3, 512); } g.fillStyle = 'rgba(60,32,18,.22)'; g.fillRect(0, 0, 512, 512); const t = new THREE.CanvasTexture(c); t.colorSpace = THREE.SRGBColorSpace; return t; })();
	const g = thing(side(front), shieldPic); g.add(thing(side(back), planks)); return g;
})();
const W = (o, v = V()) => o.getWorldPosition(v), wq = (o) => o.getWorldQuaternion(Q());
/** The hand's own directions, from where its fingers start: along them, across the palm (from the little finger to the index), and out of it. */
function hand(s) {
	const h = bones[s + 'Hand'], o = W(h), i = W(bones[s + 'HandIndex1']), p = W(bones[s + 'HandPinky1']), m = W(bones[s + 'HandMiddle1']), inv = wq(h).invert(), along = m.clone().sub(o).normalize(), across = i.clone().sub(p).normalize(), palm = along.clone().cross(across).multiplyScalar(s === 'Right' ? -1 : 1).normalize();
	across.copy(palm).cross(along).multiplyScalar(s === 'Right' ? -1 : 1).normalize(); if (across.dot(i.clone().sub(p)) < 0) across.negate();
	return { h, along: along.applyQuaternion(inv), across: across.applyQuaternion(inv), palm: palm.applyQuaternion(inv), size: m.distanceTo(o) };
}
const HR = hand('Right'), HL = hand('Left');
const scaleOf = (o) => o.getWorldScale(V()).x, dir = (H, v) => v.clone().applyQuaternion(wq(H.h)).normalize();
function hold(obj, H, off, along, face) { const s = 1 / scaleOf(H.h); obj.scale.setScalar(s); const y = along.clone().normalize(), z = face.clone().addScaledVector(y, -face.dot(y)).normalize(), x = y.clone().cross(z); obj.quaternion.setFromRotationMatrix(new THREE.Matrix4().makeBasis(x, y, z)); obj.position.copy(off).multiplyScalar(s); H.h.add(obj); obj.updateMatrixWorld(true); }
/** Where a bar goes through a fist: under the first joints of the fingers, on the side of the palm. */
const inFist = (H) => H.along.clone().multiplyScalar(H.size * 0.93).addScaledVector(H.palm, 0.027);
// A blade isn't square to the forearm: in a fist it leans toward the fingers.
HR.blade = HR.across.clone().multiplyScalar(Math.cos(24 * rad)).addScaledVector(HR.along, Math.sin(24 * rad)).normalize(); hold(sword, HR, inFist(HR).addScaledVector(HR.blade, -0.024), HR.blade, HR.palm); // the edge looks where the knuckles look

/** Closes the fingers on a bar, joint by joint, until each one touches it; the thumb comes from the other side. */
function grasp(s, H, a, b, r) {
	const near = (p) => { const d = b.clone().sub(a), t = THREE.MathUtils.clamp(p.clone().sub(a).dot(d) / d.lengthSq(), 0, 1); return p.distanceTo(a.clone().addScaledVector(d, t)); }, turnBy = (o, axis, x) => { const l = axis.clone().applyQuaternion(wq(o.parent).invert()).normalize(); o.quaternion.premultiply(Q().setFromAxisAngle(l, x)); o.updateWorldMatrix(false, true); }, tip = (f, j) => bones[`${s}Hand${f}${j}`];
	const across = dir(H, H.across), palm = dir(H, H.palm), sign = Math.sign(dir(H, H.along).applyAxisAngle(across, 0.2).dot(palm));
	for (const f of ['Index', 'Middle', 'Ring', 'Pinky']) for (const j of [1, 2, 3]) { const o = tip(f, j), end = tip(f, j + 1); if (!o || !end) continue; let last = 9; for (let x = 0; x < [80, 105, 75][j - 1]; x += 2) { turnBy(o, across, sign * 2 * rad); const d = near(W(end)); if (d < r + 0.0085 || (d > last + 0.0004 && x > 24)) break; last = d; } }
	const T = [1, 2, 3].map((j) => tip('Thumb', j)), end = tip('Thumb', 4) ?? T[2], over = W(tip('Index', 2)).lerp(W(tip('Middle', 2)), 0.5), cost = () => (near(W(end)) - r - 0.02) ** 2 * 3 + (near(W(T[2])) - r - 0.016) ** 2 + W(end).distanceToSquared(over) * 0.8; // it lies over the first two fingers
	for (let pass = 0, step = 8; pass < 60; pass++) { let better = false; for (const o of T) for (const ax of [across, palm, dir(H, H.along)]) for (const g of [step, -step]) { const q = o.quaternion.clone(), c = cost(); turnBy(o, ax, g * rad); const away = o.quaternion.angleTo(o.userData.livre ??= q.clone()); if (cost() < c - 1e-9 && away < 62 * rad) better = true; else { o.quaternion.copy(q); o.updateWorldMatrix(false, true); } } if (!better) { step /= 2; if (step < 0.5) break; } }
}
const barOf = (o) => o.userData.alca.map((p) => o.localToWorld(V(...p)));
grasp('Right', HR, ...barOf(sword), 0.0125);
// A round shield of planks is held by its middle: the fist closes on a bar that crosses its back, inside the hollow.
const BAR = -0.008; hold(shield, HL, inFist(HL).addScaledVector(HL.along, -BAR), HL.across, HL.along); shield.userData.alca = [[0, 0.06, BAR], [0, -0.06, BAR]];
{
	const wood = (c) => { const e = document.createElement('canvas'); e.width = e.height = 4; const g = e.getContext('2d'); g.fillStyle = c; g.fillRect(0, 0, 4, 4); const t = new THREE.CanvasTexture(e); t.colorSpace = THREE.SRGBColorSpace; return t; }, bar = (half, wide, deep, map) => { const g = new THREE.BoxGeometry(wide, half * 2, deep, 1, 1, 1), o = thing(g, map); o.position.z = BAR; shield.add(o); };
	bar(0.292, 0.026, 0.013, wood('#7d5233')); bar(0.062, 0.03, 0.019, wood('#4e3226'));
}
grasp('Left', HL, ...barOf(shield), 0.012);
bones.Head.scale.setScalar(1.1);
const corpo = new Corpo(root, bones, HR, HL);
// The bones as they are now, hands closed, are the ones every pose starts from.
for (const k in bones) if (/Hand(Index|Middle|Ring|Pinky|Thumb)/.test(k)) corpo.local[k][1].copy(bones[k].quaternion);
// Every pose of every movement finds its elbows once, here.
corpo.settle(Object.assign(GUARDA, { lu: 0, ru: 0 }));
for (const [n, m] of Object.entries(MARCAS)) for (const p of m) { if (p.cut) p.ed = Object.assign(corte(n, p.t + p.cut), { said: true }); else if (p.cut === 0) p.ed = Object.assign([...m[m.indexOf(p) - 1].ed], { said: true }); corpo.settle(Object.assign(p, { lu: 0, ru: 0 }));
	// A held pose shows the flat of the blade: from its edge a sword is only a rod.
	if (p.chapa === undefined && !p.back) p.chapa = m[m.indexOf(p) - 1]?.chapa;
	if (p.chapa) { const D = V(...p.rd).normalize(), e = V(0, 0, 1).cross(D).normalize(); if (e.dot(V(...p.ed)) < 0) e.negate(); p.ed = Object.assign(e.toArray(), { said: true }); corpo.settle(p); } }

// ---- movement ----
// The clip is read by hand, at any moment and in any order: the same moment always gives the same body.
const clip = gltf.animations[0], TRACKS = clip.tracks.filter((t) => !/Hand(Index|Middle|Ring|Pinky|Thumb)|scale$/.test(t.name)).map((t) => { const [n, prop] = t.name.split('.'); return { o: bones[n.replace(/^mixamorig:?/, '')], prop, at: t.createInterpolant() }; }).filter((t) => t.o);
const sample = (q) => { for (const t of TRACKS) t.o[t.prop].fromArray(t.at.evaluate(THREE.MathUtils.clamp(q, 0, clip.duration))); };

/** Standing on guard, he breathes: the chest goes up, the arms a moment later. */
function breathing(P, t) {
	const b = Math.sin(t * 1.85), c = Math.sin(t * 1.85 - 0.8), w = Math.sin(t * 0.925 + 0.4); // breath, what follows it, and his weight going from one leg to the other
	return { ...P, hp: [P.hp[0] + w * 0.018, P.hp[1] + b * 0.012, P.hp[2] - w * 0.006], hr: [P.hr[0] + w * 1.6, P.hr[1], P.hr[2]], c: [P.c[0] + c * 1.4, P.c[1] - b * 3, P.c[2]], k: [P.k[0] - w, P.k[1] + c * 1.6, P.k[2]], rn: [P.rn[0] + w * 0.016, P.rn[1] + c * 0.02, P.rn[2]], ln: [P.ln[0] + w * 0.018, P.ln[1] + c * 0.022, P.ln[2]], rd: [P.rd[0], P.rd[1] + c * 0.075, P.rd[2]], ld: [P.ld[0], P.ld[1] - c * 0.03, P.ld[2] + w * 0.03] };
}
/** The soles of what he has on, to stand him on the ground. */
const soles = {}; for (const k in roupas) { corpo.rested(); root.updateMatrixWorld(true); const m = roupas[k], l = (soles[k] = []), v = V(); for (let i = 0; i < m.geometry.attributes.position.count; i++) if (m.getVertexPosition(i, v).applyMatrix4(m.matrixWorld).y < 0.02) l.push(i); l.low = Math.min(...l.map((i) => m.getVertexPosition(i, v).applyMatrix4(m.matrixWorld).y)); }
// The walk that came with the model starts and ends away from its own step: the best loop inside it is found here.
const walk = (() => {
	const D = clip.duration, dt = 1 / 30, N = Math.floor(D / dt), keys = ['Hips', 'LeftUpLeg', 'LeftLeg', 'RightUpLeg', 'RightLeg', 'LeftFoot', 'RightFoot', 'Spine2'], S = []; for (let i = 0; i < N; i++) { sample(i * dt); S.push(keys.map((k) => bones[k].quaternion.clone())); }
	const far = (i, j) => keys.reduce((s, _, k) => s + S[i][k].angleTo(S[j][k]), 0); let best = [9e9, 0, N - 1]; for (let i = 4; i < N - 26; i++) for (let j = i + 24; j < N - 3; j++) { const d = far(i, j) + far(i + 1, j + 1); if (d < best[0]) best = [d, i, j]; } return { from: best[1] * dt, long: (best[2] - best[1]) * dt };
})();
corpo.settle(CARREGA, () => corpo.arms(CARREGA, corpo.turned('Hips')));
export const MOVIMENTOS = { guarda: 3.4, atacar: DURA.atacar, defender: DURA.defender, apanhar: DURA.apanhar, vencer: DURA.vencer, andar: walk.long };
/** Puts him at a moment of a movement, seen from any side. The same call for the page and for the inspector. */
export function ponha(name, t, turn = 0, still = false) {
	const walks = name === 'andar', a = turn * rad; root.rotation.set(0, a + (walks ? -42 * rad : 0), 0); root.position.set(0, 0, 0); let P = GUARDA; corpo.rested();
	if (walks) {
		// The end of the loop melts into its beginning.
		const x = (((t % walk.long) + walk.long) % walk.long), at = sample, melt = 0.14; at(walk.from + x); if (x > walk.long - melt) { const now = {}; for (const k in bones) now[k] = [bones[k].quaternion.clone(), bones[k].position.clone()]; at(walk.from + x - walk.long); const k = 1 - (1 - (x - walk.long + melt) / melt) ; for (const b in bones) { bones[b].quaternion.slerpQuaternions(now[b][0], bones[b].quaternion, k * k * (3 - 2 * k)); bones[b].position.lerpVectors(now[b][1], bones[b].position, k * k * (3 - 2 * k)); } }
		for (const b in bones) if (/Hand(Index|Middle|Ring|Pinky|Thumb)/.test(b)) bones[b].quaternion.copy(corpo.local[b][1]);
		root.updateMatrixWorld(true); corpo.base = root.getWorldQuaternion(Q()); root.updateMatrixWorld(true); const step = THREE.MathUtils.clamp(root.worldToLocal(W(bones.LeftFoot)).x - root.worldToLocal(W(bones.RightFoot)).x, -0.6, 0.6) / 0.6, beat = 1 - Math.abs(step), late = Math.sin((x / walk.long) * Math.PI * 2 + 0.6);
		// The shoulders turn against the hips; the sword arm goes with the opposite leg, the shield a little late.
		const RC = Q().setFromAxisAngle(V(0, 1, 0), -step * 9 * rad).multiply(corpo.turned('Spine2')); corpo.set('Spine2', RC); const C = CARREGA; corpo.arms({ ...C, rn: [C.rn[0] + step * 0.15, C.rn[1] + Math.abs(step) * 0.035, C.rn[2]], rd: [C.rd[0], C.rd[1] + step * 0.07, C.rd[2]], ln: [C.ln[0] - step * 0.05, C.ln[1] + beat * 0.045, C.ln[2] + late * 0.02], ld: [C.ld[0], C.ld[1] - late * 0.05, C.ld[2] - step * 0.12] }, RC);
		let low = 9; const v = V(), m = roupas[usa.roupa]; for (const i of soles[usa.roupa]) low = Math.min(low, m.getVertexPosition(i, v).applyMatrix4(m.matrixWorld).y); root.position.y = -low;
	} else { P = pose(name, t); if (name === 'guarda' && !still) P = breathing(P, t); root.position.set(P.go * Math.cos(a), soles.tunica.low - soles[usa.roupa].low, -P.go * Math.sin(a)); corpo.put(P); }
	cabeca.material.map = faces[walks ? 0 : P.face]; root.updateMatrixWorld(true); armour(); hang(name, t); root.updateMatrixWorld(true); boots(); return P;
}
/** The plates of the armour, after the body is posed. */
function armour() {
	if (usa.roupa !== 'cavaleiro') return; const base = root.getWorldQuaternion(Q()), back = base.clone().invert(), turn = (k) => back.clone().multiply(bones[k].getWorldQuaternion(Q())).multiply(Q().setFromRotationMatrix(placed(atRest[k])).invert());
	for (const p of plates) { const a = turn(p.from), arm = p.limb.endsWith('Arm'); let R, rise = 0; if (arm) { // a shoulder plate looks where the arm points, and doesn't turn over with it
			const at = (k) => V().setFromMatrixPosition(atRest[k]), d0 = at(p.side + 'ForeArm').sub(at(p.side + 'Arm')).normalize(), d1 = bones[p.side + 'ForeArm'].getWorldPosition(V()).sub(bones[p.limb].getWorldPosition(V())).normalize().applyQuaternion(back).applyQuaternion(a.clone().invert()), S = Q().setFromUnitVectors(d0, d1); rise = Math.min(1, d0.angleTo(d1) / 2.2); R = a.clone().multiply(Q().slerp(S, Math.min(0.97, p.much + 0.45 * Math.max(0, rise - 0.45) / 0.55))); } else R = a.clone().slerp(turn(p.limb), p.much); const w = base.clone().multiply(R).multiply(Q().setFromRotationMatrix(p.rest)), up = p.own.parent; p.own.quaternion.copy(up.getWorldQuaternion(Q()).invert().multiply(w)); const lift = V(0, 0.05 * rise, (p.side === 'Right' ? 1 : -1) * 0.045 * rise).applyQuaternion(a).applyQuaternion(base), s = up.getWorldScale(V()).x; p.own.position.copy(p.at).add(lift.applyQuaternion(up.getWorldQuaternion(Q()).invert()).divideScalar(s)); p.own.updateWorldMatrix(false, true); }
}
/** About where his head is in a pose, without posing him. */
const headAt = (P) => { const y = (P.hr[0] + P.c[0]) * rad, p = (P.hr[1] + P.c[1]) * rad; return V(P.go + P.hp[0] + 0.6 * Math.sin(p) * Math.cos(y) - 0.1 * Math.cos(P.k[0] * rad), P.hp[1] + 0.6 * Math.cos(p), P.hp[2] - 0.6 * Math.sin(p) * Math.sin(y) + 0.1 * Math.sin(P.k[0] * rad)); };
/** The ponytail falls straight down whatever the head does, and stays behind when he moves. Only the moment decides it. */
function hang(name, t) {
	if (usa.cabelo !== 'rabo') return; const base = root.getWorldQuaternion(Q()), up = V(0, 1, 0), H = corpo.turned('Head'), level = Q().slerp(Q().setFromUnitVectors(up.clone().applyQuaternion(H), up), 0.8), open = { tunica: 5, cavaleiro: 26 }[usa.roupa];
	const speed = (at) => { if (name === 'andar') { const w = (at / walk.long) * Math.PI * 4; return V(0.35 + Math.sin(w) * 0.25, Math.cos(w) * 0.3, Math.sin(w / 2) * 0.4); } const P = (x) => { const p = pose(name, Math.max(0, x)); return headAt(name === 'guarda' ? breathing(p, x) : p); }; return P(at + 0.02).sub(P(at - 0.02)).divideScalar(0.04); };
	const back = V(-1, 0, 0).applyQuaternion(H).setY(0).normalize(), aside = up.clone().cross(back).normalize(), hw = bones.Head.getWorldQuaternion(Q()); let sum = Q();
	tail.list.forEach((b, i) => {
		// Lower down it hears of the movement later.
		const v = V(); for (let k = 0; k < 5; k++) v.addScaledVector(speed(t - 0.03 - i * 0.045 - k * 0.025), 0.2); const push = v.multiplyScalar(-0.14 - i * 0.04); const inward = push.dot(back); if (inward < 0) push.addScaledVector(back, -inward * 0.85); push.clampLength(0, 1.1);
		const R = Q().setFromUnitVectors(V(0, -1, 0), V(0, -1, 0).add(push).normalize()).multiply(Q().setFromAxisAngle(aside, (i ? open * 0.35 : -open) * rad)); if (!i) R.multiply(level);
		const w = base.clone().multiply(R).multiply(base.clone().invert()), pq = i ? tail.list[i - 1].getWorldQuaternion(Q()) : hw; const had = pq.clone().multiply(b.userData.rest); b.quaternion.copy(pq.clone().invert().multiply(i ? Q().slerp(w, 0.45) : w).multiply(had)); b.updateWorldMatrix(false, true); sum = w;
	});
}
// Where a boot touches the ground it is dark: without it he floats.
const under = ['Left', 'Right'].map(() => { const c = document.createElement('canvas'); c.width = c.height = 64; const g = c.getContext('2d'), d = g.createRadialGradient(32, 32, 4, 32, 32, 31); d.addColorStop(0, 'rgba(40,26,16,.75)'); d.addColorStop(0.55, 'rgba(40,26,16,.42)'); d.addColorStop(1, 'rgba(40,26,16,0)'); g.fillStyle = d; g.fillRect(0, 0, 64, 64); const m = new THREE.Mesh(new THREE.PlaneGeometry(0.4, 0.19), new THREE.MeshBasicMaterial({ map: new THREE.CanvasTexture(c), transparent: true, depthWrite: false })); m.rotation.order = 'YXZ'; m.rotation.x = -Math.PI / 2; scene.add(m); return m; });
function boots() { ['Left', 'Right'].forEach((s, i) => { const a = W(bones[s + 'Foot']), b = W(bones[s + 'ToeBase']), m = under[i], up = Math.max(0, Math.min(a.y - 0.108, b.y - 0.02)); m.position.set(a.x + (b.x - a.x) * 0.72, 0.003 + i * 0.0005, a.z + (b.z - a.z) * 0.72); m.rotation.y = Math.atan2(-(b.z - a.z), b.x - a.x); m.material.opacity = Math.max(0, 1 - up / 0.09); }); }
veste();
export { THREE, V, Q, rad, renderer, scene, camera, sun, shade, SHADE, INK, ground, root, body, bones, sword, shield, corpo, HR, HL, faces, GUARDA, usa, roupas, cabelos, cabeca, maos, toon, clean, ink, drawn, plain, ramp };
