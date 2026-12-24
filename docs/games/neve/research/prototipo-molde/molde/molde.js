// Photographs the 3D hero in the key poses, from the camera of the game: whole, and piece by piece with how far each
// point is. That is the mould the paintings are made over (ferramentas/fotografar.py opens this page by itself).
const send = (n, b) => fetch('/_/' + n, { method: 'POST', body: b }), ask = new URLSearchParams(location.search);
// quem: one of the characters painted whole (fixos.js), with a body and a weapon of their own.
const QUEM = ask.get('quem'), STAFF = QUEM === 'feiticeira';
window.onerror = (e) => send('erro.txt', String(e)); window.onunhandledrejection = (e) => send('erro.txt', String(e.reason?.stack ?? e.reason));
const P = await import('/prototipo3d/pagina/personagem.js'), { CHAVES: ESPADA, CAJADO, DESENHO, DE_CIMA } = await import('./poses.js'), { CORPOS, molda } = await import('./corpos.js'), { THREE, V, Q, rad, renderer, scene, camera, INK, sun, root, corpo, bones, sword, shield, cabeca, maos, roupas, cabelos, faces } = P;

// The sword was built from a painting, row by row, and its edges came out uneven: they are ironed here.
sword.traverse((o) => { const g = o.geometry; if (!g || g.userData.ironed || g.attributes.position.count !== 121 * 16) return; g.userData.ironed = true; const p = g.attributes.position, mid = [], half = []; for (let r = 0; r < 121; r++) { let a = 9, b = -9; for (let i = 0; i < 16; i++) { const x = p.getX(r * 16 + i); a = Math.min(a, x); b = Math.max(b, x); } mid.push((a + b) / 2); half.push((b - a) / 2); }
	const calm = (l, r) => { const w = l.slice(Math.max(0, r - 4), r + 5).sort((x, y) => x - y); return w[w.length >> 1]; }, blade = (r) => r > 10 && r < 78; for (let r = 0; r < 121; r++) if (blade(r)) { const c = calm(mid, r), h = calm(half, r), was = half[r] || 1; for (let i = 0; i < 16; i++) p.setX(r * 16 + i, c + ((p.getX(r * 16 + i) - mid[r]) * h) / was); } p.needsUpdate = true; g.computeVertexNormals(); });

/** What of the world a picture shows, in meters, and how many pixels a meter has. The same for every pose and every piece. */
export const VISTA = { x: [-1.35, 1.75], y: [-0.16, 2.54], ppm: Number(ask.get('ppm') ?? 700) };
const W = Math.round((VISTA.x[1] - VISTA.x[0]) * VISTA.ppm), H = Math.round((VISTA.y[1] - VISTA.y[0]) * VISTA.ppm), cx = (VISTA.x[0] + VISTA.x[1]) / 2, cy = (VISTA.y[0] + VISTA.y[1]) / 2, FAR = (VISTA.y[1] - VISTA.y[0]) / 2 / Math.tan((camera.fov * rad) / 2);
renderer.setPixelRatio(1); renderer.setSize(W, H, false); renderer.setClearColor(0, 0); camera.aspect = W / H; camera.position.set(cx, cy + Math.sin(DE_CIMA * rad) * FAR, Math.cos(DE_CIMA * rad) * FAR); camera.lookAt(cx, cy, 0); camera.updateProjectionMatrix(); camera.updateMatrixWorld(); INK.width.value = 0.013 / (VISTA.y[1] - VISTA.y[0]);
sun.position.set(-0.6, 3.6, 3.7); sun.target.position.set(0, 0.9, 0); sun.target.updateMatrixWorld();
const loose = []; scene.traverse((o) => { if (o.isMesh && o.geometry.type === 'PlaneGeometry') loose.push(o); });

const CHAVES = STAFF ? CAJADO : ESPADA, who = ask.get('corpo') ?? { feiticeira: 'f', cavaleiro: 'p' }[QUEM] ?? 'm', BODY = CORPOS[who], rest = BODY && molda(THREE, roupas.tunica, BODY), ombros = BODY?.ombros ?? DESENHO.ombros; if (BODY) molda(THREE, maos, BODY);
bones.Head.scale.setScalar(DESENHO.cabeca); corpo.local.Head[0].multiplyScalar(DESENHO.pescoco); for (const s of ['Left', 'Right']) { corpo.local[s + 'Shoulder'][0].multiplyScalar(1 + (ombros - 1) / 2); corpo.local[s + 'Arm'][0].multiplyScalar(ombros); } shield.scale.multiply(V(DESENHO.escudo, DESENHO.escudo, DESENHO.escudo * DESENHO.fino));
if (BODY?.pes) for (const p of Object.values(CHAVES)) for (const f of ['lf', 'rf']) p[f] = [p[f][0] * BODY.pes + p.hp[0] * (1 - BODY.pes), p[f][1], p[f][2]];
for (const p of Object.values(CHAVES)) { Object.assign(p, { lu: 0, ru: 0, lh: 0, rh: 0, re: 0, le: 0, go: 0, trail: 0, ...p }); if (STAFF) { empunha(p); continue; } corpo.settle(p); const D = V(...p.rd).normalize(), e = V(0, 0, 1).cross(D).normalize(); if (e.dot(V(...p.ed)) < 0) e.negate(); p.ed = Object.assign(e.toArray(), { said: true }); corpo.settle(p); }
/** Both fists on one staff: the left one is moved until what it closes on is the line of the staff. */
function empunha(p) {
	const D = V(...p.rd).normalize(), fist = (H) => root.worldToLocal(H.h.localToWorld(H.along.clone().multiplyScalar(H.size * 0.93).addScaledVector(H.palm, 0.027).multiplyScalar(1 / H.h.getWorldScale(V()).x))); p.ln ??= p.rn;
	if (p.ls === undefined) return corpo.settle(p);
	p.lb = D.toArray(); const L = V(...p.ld); p.ld = L.addScaledVector(D, -L.dot(D)).normalize().toArray();
	for (let i = 0; i < 6; i++) { corpo.settle(p); root.updateMatrixWorld(true); const want = fist(P.HR).addScaledVector(D, p.ls); p.ln = V(...p.ln).add(want.sub(fist(P.HL))).toArray(); }
	corpo.settle(p);
}
let now = null; const put = corpo.put.bind(corpo); corpo.put = (p) => put({ ...p, lu: now?.lu ?? 0, ru: now?.ru ?? 0 }); // the movements never lift a foot by themselves
function stand(name, wear) {
	P.veste(wear); const p = (now = CHAVES[name]), was = { ...P.GUARDA }; Object.assign(P.GUARDA, p); try { P.ponha('guarda', 0, 0, true); } finally { for (const k in P.GUARDA) delete P.GUARDA[k]; Object.assign(P.GUARDA, was); }
	for (const o of loose) o.visible = false; root.updateMatrixWorld(true); swing(name); strapped(); handled(); for (const c of bars) c.visible = !DENTRO.includes(name);
}
// Seen from the front a ponytail hides behind the head, and looks cut off: in these poses it swings to the side.
const SOLTO = { gesto: [20, 7, 4], vence: [25, 8, 5] }, swing = (n) => { if (!SOLTO[n]) return; const list = []; bones.Head.traverse((b) => { if (/^rabo\d/.test(b.name)) list.push(b); }); list.forEach((b, i) => { const up = b.parent.getWorldQuaternion(Q()), turn = Q().setFromAxisAngle(V(0, 0, 1), -SOLTO[n][i] * rad); b.quaternion.premultiply(up.clone().invert().multiply(turn).multiply(up)); b.updateWorldMatrix(false, true); }); };
/** The strap of the shield goes over the forearm: where it is, its depth says so. */
const strap = new THREE.Mesh(new THREE.BufferGeometry(), new THREE.MeshToonMaterial({ color: '#5d3c26', gradientMap: P.ramp, side: THREE.DoubleSide })); strap.frustumCulled = false; scene.add(strap);
function strapped() {
	const E = bones.LeftForeArm.getWorldPosition(V()), W0 = bones.LeftHand.getWorldPosition(V()), S = shield.getWorldPosition(V()), u = E.clone().sub(W0).normalize(), C = W0.clone().lerp(E, 0.33); let out = V(0, 0, 1).applyQuaternion(shield.getWorldQuaternion(Q())); const inn = E.clone().sub(S); if (inn.dot(out) > 0) out.negate(); // out: away from him
	const a = out.clone().negate().addScaledVector(u, out.dot(u)).normalize(), b = u.clone().cross(a), r = 0.06, half = 0.02, pos = [], idx = [], ring = [], deep = Math.max(0.02, S.clone().sub(C).dot(out)); const end = (s) => C.clone().addScaledVector(b, s * r * 0.45).addScaledVector(out, deep);
	ring.push(end(-1)); for (let k = 0; k <= 16; k++) { const t = (-125 + k * 15.625) * rad; ring.push(C.clone().addScaledVector(a, r * Math.cos(t)).addScaledVector(b, r * Math.sin(t))); } ring.push(end(1));
	ring.forEach((p, i) => { for (const s of [-1, 1]) pos.push(...p.clone().addScaledVector(u, s * half).toArray()); if (i) { const q = i * 2; idx.push(q - 2, q - 1, q, q - 1, q + 1, q); } });
	strap.geometry.dispose(); strap.geometry = new THREE.BufferGeometry(); strap.geometry.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3)); strap.geometry.setAttribute('uv', new THREE.Float32BufferAttribute(new Array(pos.length / 3 * 2).fill(0.5), 2)); strap.geometry.setIndex(idx); strap.geometry.computeVertexNormals();
}
/** The handle: an arch from the board, up through the fist and back. */
const handle = new THREE.Mesh(new THREE.BufferGeometry(), new THREE.MeshToonMaterial({ color: '#4a2f20', gradientMap: P.ramp })); handle.frustumCulled = false; scene.add(handle);
function handled() {
	const q = shield.getWorldQuaternion(Q()), S = shield.getWorldPosition(V()), up = V(0, 1, 0).applyQuaternion(q); let inn = V(0, 0, 1).applyQuaternion(q); if (bones.LeftForeArm.getWorldPosition(V()).sub(S).dot(inn) < 0) inn.negate();
	const grip = S.clone().addScaledVector(inn, 0.012), board = -0.03, at = (y, z) => grip.clone().addScaledVector(up, y).addScaledVector(inn, z);
	const curve = new THREE.CatmullRomCurve3([at(0.135, board), at(0.125, board + 0.012), at(0.085, 0.002), at(0.04, 0.008), at(-0.04, 0.008), at(-0.085, 0.002), at(-0.125, board + 0.012), at(-0.135, board)]); handle.geometry.dispose(); handle.geometry = new THREE.TubeGeometry(curve, 40, 0.0115, 10);
}
const bars = shield.children.slice(-2); // the plain bars the 3D shield had
// Its painted wood came back copied, grain and all: seen from inside, the board goes to the artist as plain patches of color.
const painted = [], dull = (on) => { if (!painted.length) for (const g of shield.children.slice(1, -2)) g.traverse((o) => { const map = o.material?.map; if (!map?.image) return; const c = document.createElement('canvas'), k = 5; c.width = c.height = k; c.getContext('2d').drawImage(map.image, 0, 0, k, k); const soft = new THREE.CanvasTexture(c); soft.colorSpace = map.colorSpace; soft.flipY = map.flipY; painted.push([o.material, map, soft]); }); for (const [m, a, b] of painted) { m.map = on ? b : a; m.needsUpdate = true; } };
const DENTRO = ['golpe', 'gesto']; // where the inside of the shield is seen
const ALL = () => [...Object.values(roupas), maos, cabeca, ...Object.values(cabelos), sword, shield, strap, handle].filter(Boolean), line = (m) => m.userData.line;
/** Shows only these pieces. */
function only(list, ink = true) { for (const m of ALL()) { m.visible = list.includes(m); if (line(m)) line(m).visible = m.visible && ink; else m.children.forEach((c) => { if (c.material?.side === THREE.BackSide) c.visible = ink; }); } }
/** How far each point is: near is white. Alpha says where the piece is. */
const NEAR = FAR - 1.2, DEEP = 2.4, far = (skin, map, cut) => new THREE.ShaderMaterial({ side: THREE.DoubleSide, uniforms: { map: { value: map }, cut: { value: cut } }, vertexShader: `varying float d; varying vec2 u;\n#include <common>\n#include <skinning_pars_vertex>\nvoid main() { u = uv; vec3 transformed = position;\n#include <skinbase_vertex>\n#include <skinning_vertex>\nvec4 m = modelViewMatrix * vec4(transformed, 1.); d = -m.z; gl_Position = projectionMatrix * m; }`, fragmentShader: `varying float d; varying vec2 u; uniform sampler2D map; uniform float cut; void main() { if (cut > 0. && texture2D(map, u).a < cut) discard; float v = clamp(1. - (d - ${NEAR.toFixed(3)}) / ${DEEP.toFixed(3)}, 0., 1.) * 255.; gl_FragColor = vec4(floor(v) / 255., fract(v), 0., 1.); }` });
const cache = new Map(), PINK = new THREE.MeshBasicMaterial({ color: '#ff00ff', toneMapped: false, side: THREE.DoubleSide });
async function shot(name) { const b = await new Promise((k) => renderer.domElement.toBlob(k, 'image/png')); await send(name, b); }
async function depth(name, list) {
	only(list, false); const back = []; for (const m of list) m.traverse((o) => { if (o.isMesh && o.visible && o !== line(m)) { back.push([o, o.material]); if (!cache.has(o)) cache.set(o, far(o.isSkinnedMesh, o.material.map, o.material.alphaTest)); o.material = cache.get(o); } });
	const space = renderer.outputColorSpace; renderer.outputColorSpace = THREE.LinearSRGBColorSpace; renderer.render(scene, camera); renderer.outputColorSpace = space; for (const [o, m] of back) o.material = m; await shot(name);
}
/** Closer, around the head: heads are painted larger than the body. */
const PERTO = { w: 680, h: 765, ppm: 1440 }, near = (n) => { const [x, y] = heads[n], k = PERTO.ppm / VISTA.ppm; renderer.setSize(PERTO.w, PERTO.h, false); INK.width.value = 0.013 / (VISTA.y[1] - VISTA.y[0]) / 1.4 * (H * k / PERTO.h) / k; camera.setViewOffset(W * k, H * k, x * k - PERTO.w * 0.56, y * k - PERTO.h / 2, PERTO.w, PERTO.h); }, whole = () => { renderer.setSize(W, H, false); INK.width.value = 0.013 / (VISTA.y[1] - VISTA.y[0]); camera.clearViewOffset(); }, heads = {};
/** The same piece with others in front or behind painted flat pink: what is not to be painted. */
async function masked(name, list, pink) { only([...list, ...pink]); const was = pink.map((m) => m.material); for (const m of pink) { m.material = list.includes(maos) ? CHIN : PINK; if (line(m)) line(m).visible = false; } renderer.render(scene, camera); pink.forEach((m, i) => (m.material = was[i])); await shot(name); }
/** A piece without its paint, so that the artist decides what is drawn on it: cloth in clay, hair in one flat color. */
const CLAY = new THREE.MeshToonMaterial({ vertexColors: true, gradientMap: P.ramp, side: THREE.DoubleSide }), FLAT = (c) => new THREE.MeshBasicMaterial({ color: c, side: THREE.DoubleSide }), HAIR = { curto: FLAT('#d9b872'), rabo: FLAT('#6b4a38') };
// Where one arm crosses the other, plain clay doesn't say whose fist is whose: the arm nearest to us is blue, the far one orange.
{ const g = roupas.tunica.geometry, n = g.attributes.position.count, c = new Float32Array(n * 3), si = g.attributes.skinIndex, sw = g.attributes.skinWeight, names = roupas.tunica.skeleton.bones.map((b) => b.name), base = new THREE.Color('#c9c5bc'), near = new THREE.Color('#7fb2e0'), away = new THREE.Color('#eba35e'), k = new THREE.Color();
	for (let i = 0; i < n; i++) { let r = 0, l = 0; for (let j = 0; j < 4; j++) { const b = names[si.getComponent(i, j)] ?? '', w = sw.getComponent(i, j); if (/Right(Arm|ForeArm|Hand)/.test(b)) r += w; else if (/Left(Arm|ForeArm|Hand)/.test(b)) l += w; } k.copy(base).lerp(near, r).lerp(away, l).toArray(c, i * 3); } g.setAttribute('color', new THREE.BufferAttribute(c, 3)); }
async function bare(name, m, mat, list, pink) { sun.castShadow = false; /* a cast shadow came back painted as a stain */ const was = m.material, l = line(m), lw = l.material; m.material = mat; l.material = new THREE.MeshBasicMaterial({ visible: false }); await masked(name, list, pink); m.material = was; l.material = lw; sun.castShadow = true; }
// The chin covers the far side of the collar, whatever the measured body says: painted the other way, it became a goatee.
const CHIN = new THREE.MeshBasicMaterial({ color: '#ff00ff', toneMapped: false, side: THREE.DoubleSide }); CHIN.customProgramCacheKey = () => 'chin'; CHIN.onBeforeCompile = (s) => { s.vertexShader = s.vertexShader.replace('#include <common>', '#include <common>\nattribute float face;').replace('#include <project_vertex>', '#include <project_vertex>\n{ vec4 near4 = projectionMatrix * vec4(mvPosition.xy, mvPosition.z + .16 * step(.5, face), 1.); gl_Position.z = near4.z / near4.w * gl_Position.w; }'); };
const bends = {}, bend = (s, H) => { const f = bones[s + 'Hand'].getWorldPosition(V()).sub(bones[s + 'ForeArm'].getWorldPosition(V())).normalize(), a = H.along.clone().applyQuaternion(bones[s + 'Hand'].getWorldQuaternion(Q())).normalize(); return Math.round(a.angleTo(f) / rad); };
const paint = (list, how) => { only(list); renderer.render(scene, camera); return shot(how); };

const tunica = { roupa: 'tunica', cabelo: 'curto', cor: 'palha' }, knight = { roupa: 'cavaleiro', cabelo: 'rabo', cor: 'castanho' }, names = ask.get('so')?.split(',') ?? Object.keys(CHAVES), draft = ask.has('rascunho'), points = {};
if (QUEM) await (await import('./fixos.js')).fotografa({ P, far, CHAVES, STAFF, QUEM, who, names, draft, stand, only, paint, bare, depth, shot, masked, CLAY, PINK, ALL, line, W, H, send, bends, bend, VISTA, NEAR, DEEP, DENTRO, strap, handle, tunica });
else for (const n of names) {
	stand(n, tunica); points[n] = Object.fromEntries(['Head', 'LeftFoot', 'RightFoot', 'LeftToeBase', 'RightToeBase', 'LeftHand', 'RightHand'].map((k) => { const p = bones[k].getWorldPosition(V()), s = p.clone().project(camera); return [k, [Math.round((s.x + 1) / 2 * W), Math.round((1 - s.y) / 2 * H), +p.y.toFixed(3)]]; }));
	{ const h = bones.RightHand.getWorldPosition(V()).add(V(...CHAVES[n].rd).normalize().multiplyScalar(0.7)).project(camera); points[n].Tip = [Math.round(((h.x + 1) / 2) * W), Math.round(((1 - h.y) / 2) * H)]; }
	bends[n] = [bend('Right', P.HR), bend('Left', P.HL)]; await paint([roupas.tunica, maos, cabeca, cabelos.curto, sword, shield, ...(DENTRO.includes(n) ? [strap, handle] : [])], `inteiro-${n}.png`); if (draft) continue;
	if (BODY) { await bare(`argila-${who}-${n}.png`, roupas.tunica, CLAY, [roupas.tunica, maos], [cabeca]); await depth(`tunica-${who}-${n}-longe.png`, [roupas.tunica, maos]); continue; }
	await masked(`tunica-${n}.png`, [roupas.tunica, maos], [cabeca]);
	{ const s = bones.Head.getWorldPosition(V()).add(V(0.02, 0.1, 0)).project(camera); heads[n] = [Math.round((s.x + 1) / 2 * W), Math.round((1 - s.y) / 2 * H)]; } near(n); await paint([cabeca], `cabeca-${n}-perto.png`); await masked(`vazia-${n}-perto.png`, [], [cabeca]); await bare(`curto-${n}-perto.png`, cabelos.curto, HAIR.curto, [cabelos.curto], [cabeca]); whole(); await bare(`argila-${n}.png`, roupas.tunica, CLAY, [roupas.tunica, maos], [cabeca]); await depth(`tunica-${n}-longe.png`, [roupas.tunica, maos]); await depth(`maos-${n}-longe.png`, [maos]);
	await paint([cabeca], `cabeca-${n}.png`); await depth(`cabeca-${n}-longe.png`, [cabeca]); await paint([cabelos.curto], `curto-${n}.png`); await depth(`curto-${n}-longe.png`, [cabelos.curto]);
	await paint([sword], `espada-${n}.png`); await depth(`espada-${n}-longe.png`, [sword]); const board = DENTRO.includes(n) ? [shield, strap, handle] : [shield]; if (board[1]) dull(true); await paint(board, `escudo-${n}.png`); dull(false); await depth(`escudo-${n}-longe.png`, board); if (board[1]) await depth(`correia-${n}-longe.png`, [strap]);
	stand(n, knight); await masked(`cavaleiro-${n}.png`, [roupas.cavaleiro, maos], [cabeca]); near(n); await bare(`rabo-${n}-perto.png`, cabelos.rabo, HAIR.rabo, [cabelos.rabo], [cabeca]); whole(); await depth(`cavaleiro-${n}-longe.png`, [roupas.cavaleiro, maos]); await paint([cabelos.rabo], `rabo-${n}.png`); await depth(`rabo-${n}-longe.png`, [cabelos.rabo]);
}
if (!QUEM) await send(BODY && !draft ? `molde-${who}.json` : 'molde.json', JSON.stringify({ W, H, ...VISTA, chao: ((1 - V(0, 0, 0).project(camera).y) / 2) * H, near: NEAR, deep: DEEP, rest, points, bends, heads, perto: PERTO, poses: names })); await send('_fim', '');
