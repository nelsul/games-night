// The stage of a fight: one picture made of a painted place, cast on a ground and on a backdrop
// that stands where the painted ground ends, and the figures standing on it. Everything is said
// in pixels of the canvas, as the page lays it out: with the camera at rest, somebody at (x, y)
// has their feet exactly there. The camera may then turn a little, come closer and shake.
//
// The lens: a point X to the side, Y up and Z away, with the eye E over the ground, shows at
// (cx + F·X/Z, hy + F·(E − Y)/Z). hy is the horizon, which stays over the picture: the ground is
// seen from above, and the figures lean back a little so that they still show their faces.
import * as THREE from 'three';
import type { Boneco } from './boneco';
import { Selos } from './selos';
import { Luzes, type Clima } from './luz';
import type { Quadro } from './quem';

/** The stage inside the canvas. */
export interface Area {
	left: number;
	top: number;
	width: number;
	height: number;
}
/** Where the camera is, from its place. */
export interface Camera {
	/** Degrees to a side. */
	az: number;
	/** How much closer, 0 being its place, and around which point of the canvas. */
	near: number;
	fx: number;
	fy: number;
	/** Aside, in pixels. */
	x: number;
	y: number;
}
/** Somebody, in a frame. */
export interface Ator {
	boneco: Boneco;
	quadro: Quadro;
	/** The middle of their feet, in pixels of the canvas, and how far over the ground they are. */
	x: number;
	y: number;
	up: number;
	/** 1 faces right. */
	dir: number;
	/** Their size next to the others'. */
	size: number;
	/** Squash and stretch, and leaning forward. */
	tall: number;
	lean: number;
	alpha: number;
	flash: number;
	gray: number;
	/** What is drawn around their feet: 1 a ring, 2 a dashed one. */
	ring?: { kind: 1 | 2; color: string; wide: number };
}

/** The angle a figure is seen from above, whatever the ground's. */
const SEEN = 0.12;
const up = new THREE.Vector3();

export class Cena {
	readonly selos = new Selos();
	private renderer: THREE.WebGLRenderer;
	private scene = new THREE.Scene();
	private floor = new THREE.Scene();
	private lights = new Luzes(this.scene);
	private camera = new THREE.PerspectiveCamera();
	private place: THREE.ShaderMaterial;
	private wall: THREE.Mesh;
	private land: THREE.Mesh;
	private shadow: THREE.ShaderMaterial;
	private dots: { mesh: THREE.Mesh; material: THREE.MeshBasicMaterial }[] = [];
	private rings: { mesh: THREE.Mesh; material: THREE.ShaderMaterial }[] = [];
	private w = 1;
	private h = 1;
	private F = 1;
	private E = 1;
	private cx = 0;
	private hy = 0;
	private tilt = 0;
	private end = 0.6;
	private clima: Clima | null = null;
	private rest = new THREE.Matrix4();
	private free = false;

	constructor(
		private canvas: HTMLCanvasElement,
		readonly leve: boolean
	) {
		this.renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: false, stencil: true, powerPreference: 'low-power' });
		this.renderer.autoClear = false;
		this.renderer.toneMapping = THREE.CustomToneMapping;
		this.renderer.setClearColor('#cfc3ad', 1);
		this.camera.matrixAutoUpdate = false;
		this.place = new THREE.ShaderMaterial({
			depthWrite: false,
			depthTest: false,
			toneMapped: false,
			side: THREE.DoubleSide,
			uniforms: { uFoto: { value: null }, uPic: { value: new THREE.Vector4(0, 0, 1, 1) }, uRes: { value: new THREE.Vector2(1, 1) }, uAntes: { value: this.rest }, uTom: { value: new THREE.Vector3(1, 1, 1) } },
			vertexShader: `
				uniform mat4 uAntes;
				varying vec4 vAntes;
				void main() {
					vec4 w = modelMatrix * vec4(position, 1.);
					vAntes = uAntes * w;
					gl_Position = projectionMatrix * viewMatrix * w;
				}`,
			fragmentShader: `
				uniform sampler2D uFoto;
				uniform vec4 uPic;
				uniform vec2 uRes;
				uniform vec3 uTom;
				varying vec4 vAntes;
				void main() {
					// Where the camera at rest saw this, and what is painted there. Past its edges the picture goes back.
					vec2 at = (vAntes.xy / vAntes.w * vec2(.5, -.5) + .5) * uRes;
					vec2 u = (at - uPic.xy) / uPic.zw;
					u = 1. - abs(mod(u, 2.) - 1.);
					gl_FragColor = vec4(texture2D(uFoto, vec2(u.x, 1. - u.y)).rgb * uTom, 1.);
				}`
		});
		const quad = new THREE.PlaneGeometry(1, 1);
		this.wall = new THREE.Mesh(quad, this.place);
		this.land = new THREE.Mesh(quad.clone().rotateX(-Math.PI / 2), this.place);
		this.wall.renderOrder = 0;
		this.land.renderOrder = 1;
		for (const m of [this.wall, this.land]) (m.frustumCulled = false), this.floor.add(m);
		this.shadow = new THREE.ShaderMaterial({
			transparent: true,
			depthWrite: false,
			depthTest: false,
			toneMapped: false,
			side: THREE.DoubleSide,
			// Each dot of the ground gets dark once, however many limbs are over it.
			stencilWrite: true,
			stencilFunc: THREE.EqualStencilFunc,
			stencilRef: 0,
			stencilZPass: THREE.IncrementStencilOp,
			uniforms: { uSol: { value: new THREE.Vector3(0, 1, 0) }, uCor: { value: new THREE.Color() }, uForca: { value: 0.3 } },
			vertexShader: `
				#include <common>
				#include <skinning_pars_vertex>
				uniform vec3 uSol;
				void main() {
					#include <begin_vertex>
					#include <skinbase_vertex>
					#include <skinning_vertex>
					vec4 w = modelMatrix * vec4(transformed, 1.);
					w.xz -= uSol.xz / uSol.y * max(w.y, 0.);
					w.y = 0.;
					gl_Position = projectionMatrix * viewMatrix * w;
				}`,
			fragmentShader: 'uniform vec3 uCor; uniform float uForca; void main() { gl_FragColor = vec4(uCor, uForca); }'
		});
	}

	/** How many pixels a hero of `meters` has at a height of the stage, where the stage is, and where the
	 *  painted place goes. Says whether the canvas was emptied by it. */
	mede(w: number, h: number, a: Area, ppm: number, ref: number, place: { left: number; top: number; side: number }): boolean {
		const dpr = Math.min(window.devicePixelRatio || 1, this.leve ? 1.5 : w < 700 ? 3 : 2);
		const again = w !== this.w || h !== this.h || this.renderer.getPixelRatio() !== dpr;
		if (again) {
			this.renderer.setPixelRatio(dpr);
			this.renderer.setSize(w, h, false);
		}
		[this.w, this.h] = [w, h];
		this.F = Math.max(a.height * 2.8, a.width * 2.2);
		this.cx = a.left + a.width / 2;
		this.hy = a.top - a.height * 0.35;
		this.E = (ref - this.hy) / ppm;
		this.tilt = Math.max(0, Math.atan((ref - this.hy) / this.F) - SEEN);
		this.aim({ az: 0, near: 0, fx: 0, fy: 0, x: 0, y: 0 }, ref);
		this.rest.multiplyMatrices(this.camera.projectionMatrix, this.camera.matrixWorldInverse);
		const u = this.place.uniforms;
		u.uPic.value.set(place.left, place.top, place.side, place.side);
		u.uRes.value.set(w, h);
		// The ground up to where the painted one ends, and what is painted beyond it, standing there.
		const line = Math.max(this.hy + 20, place.top + place.side * this.end);
		const far = this.depth(line);
		const near = this.depth(h * 1.6);
		this.land.scale.set(far * 6, 1, far - near);
		this.land.position.set(0, 0, -(far + near) / 2);
		const high = this.E * 8;
		this.wall.scale.set(far * 6, high, 1);
		this.wall.position.set(0, high / 2, -far);
		return again;
	}
	private depth(y: number) {
		return (this.E * this.F) / Math.max(1, y - this.hy);
	}
	/** Pixels of a meter for whoever has their feet at this height. */
	escala(y: number) {
		return Math.max(1, y - this.hy) / this.E;
	}
	/** The camera of a frame. `ref` is the height of the ground it turns around. */
	aim(c: Camera, ref: number) {
		const k = 1 + c.near;
		const F = this.F * k;
		const cx = c.fx + (this.cx - c.fx) * k - c.x;
		const hy = c.fy + (this.hy - c.fy) * k - c.y;
		const [n, f] = [this.E * 0.3, this.E * 40];
		const p = this.camera.projectionMatrix;
		p.makePerspective((-cx / F) * n, ((this.w - cx) / F) * n, (hy / F) * n, ((hy - this.h) / F) * n, n, f);
		this.camera.projectionMatrixInverse.copy(p).invert();
		const pivot = up.set(0, 0, -this.depth(ref));
		const turn = new THREE.Quaternion().setFromAxisAngle(new THREE.Vector3(0, 1, 0), (c.az * Math.PI) / 180);
		const at = new THREE.Vector3(0, this.E, 0).sub(pivot).applyQuaternion(turn).add(pivot);
		this.camera.matrix.compose(at, turn, new THREE.Vector3(1, 1, 1));
		this.camera.matrixWorld.copy(this.camera.matrix);
		this.camera.matrixWorldInverse.copy(this.camera.matrix).invert();
	}
	private world(x: number, y: number, to: THREE.Vector3) {
		const Z = this.depth(y);
		return to.set(((x - this.cx) * Z) / this.F, 0, -Z);
	}
	/** Where something over the ground shows with the camera as it is: `lift` pixels over the feet at (x, y). */
	seen(x: number, y: number, lift = 0): { x: number; y: number; k: number } {
		const p = this.world(x, y, new THREE.Vector3());
		p.y = lift / this.escala(y);
		const near = p.clone().applyMatrix4(this.camera.matrixWorldInverse).z;
		p.project(this.camera);
		return { x: ((p.x + 1) / 2) * this.w, y: ((1 - p.y) / 2) * this.h, k: (this.depth(y) / -near) * this.zoom };
	}
	/** Where the point of somebody's weapon shows, as if the camera were at rest. */
	ponta(b: Boneco): { x: number; y: number } | null {
		if (!b.ponta(up)) return null;
		up.applyMatrix4(this.rest);
		return { x: ((up.x + 1) / 2) * this.w, y: ((1 - up.y) / 2) * this.h };
	}
	private get zoom() {
		return (this.camera.projectionMatrix.elements[0] * this.w) / 2 / this.F;
	}

	/** The painted place: its picture, and where its ground ends, as a part of its height. */
	async lugar(src: string, end: number): Promise<void> {
		const img = new Image();
		img.src = src;
		await img.decode();
		if (this.free) return;
		const t = new THREE.Texture(img);
		t.generateMipmaps = true;
		t.minFilter = THREE.LinearMipmapLinearFilter;
		t.needsUpdate = true;
		this.renderer.initTexture(t);
		(this.place.uniforms.uFoto.value as THREE.Texture | null)?.dispose();
		this.place.uniforms.uFoto.value = t;
		this.end = end;
	}
	get pronto() {
		return !!this.place.uniforms.uFoto.value;
	}
	veste(c: Clima) {
		this.clima = c;
		this.lights.veste(c);
		this.place.uniforms.uTom.value.set(...c.tint);
		this.shadow.uniforms.uSol.value.set(...c.from).normalize();
		this.shadow.uniforms.uCor.value.set(c.shade).convertLinearToSRGB();
		this.shadow.uniforms.uForca.value = c.dark;
	}

	/** Sends to the graphics card what somebody needs before they show, so that the picture doesn't stop. */
	async entra(b: Boneco) {
		b.root.visible = false;
		this.scene.add(b.root);
		b.root.traverse((o) => {
			const m = (o as THREE.Mesh).material as THREE.MeshLambertMaterial | undefined;
			if (m?.map) this.renderer.initTexture(m.map);
		});
		b.root.visible = true;
		await this.renderer.compileAsync(this.scene, this.camera).catch(() => {});
		b.root.visible = false;
	}

	/** One frame: everybody as they are, on the ground, with what is in the air. */
	draw(all: Ator[], clock: number, still: boolean, spark: { x: number; y: number; foot: { x: number; y: number }; color: readonly number[]; k: number } | null) {
		const { renderer, scene, camera } = this;
		const shown = new Set(all.map((a) => a.boneco.root));
		for (const o of scene.children) if (o instanceof THREE.Group) o.visible = shown.has(o);
		const at = new THREE.Vector3();
		let feet = 0;
		let rings = 0;
		const stand = (a: Ator, tilt: number) => {
			const r = a.boneco.root;
			this.world(a.x, a.y, r.position);
			r.position.y = a.up / this.escala(a.y);
			r.rotation.set(tilt, a.dir < 0 ? Math.PI : 0, 0, 'XYZ');
			// Leaning goes with where they face.
			r.rotateZ(-a.lean * 0.8);
			// A person was made to be seen from a hero's side: whoever faces them is their mirror.
			r.scale.set(a.size * (2 - a.tall), a.size * a.tall, a.size * (2 - a.tall) * (a.boneco.vestido.gelo ? -1 : 1));
		};
		for (const a of all) {
			a.boneco.poe(a.quadro, clock, still);
			a.boneco.luz(a.flash, a.gray);
			a.boneco.some(a.alpha);
			stand(a, 0);
			a.boneco.root.updateMatrixWorld(true);
			const wide = Math.min(0.62, (a.boneco.fundo[1] - a.boneco.fundo[0]) * 0.42) * a.size;
			this.world(a.x, a.y, at);
			const lifted = Math.max(0.35, 1 - a.up / this.escala(a.y) / 1.4);
			this.dot(feet++, at.x + ((a.boneco.fundo[0] + a.boneco.fundo[1]) / 2) * a.dir * a.size * 0.6, at.z, wide * 2.2 * lifted, 0.5 * a.alpha * lifted);
			if (a.quadro !== 'cai')
				for (const p of a.boneco.pes) {
					p.getWorldPosition(at);
					const high = Math.max(0, at.y / a.size - 0.07);
					if (high < 0.2) this.dot(feet++, at.x, at.z, 0.42 * a.size, 0.62 * a.alpha * (1 - high / 0.2));
				}
			if (a.ring && a.alpha > 0.5) this.world(a.x, a.y, at), this.ring(rings++, at, a.ring);
		}
		for (let i = feet; i < this.dots.length; i++) this.dots[i].mesh.visible = false;
		for (let i = rings; i < this.rings.length; i++) this.rings[i].mesh.visible = false;
		renderer.clear();
		renderer.render(this.floor, camera);
		if (!this.leve && this.clima) {
			// The shapes themselves, laid on the ground by the sun, before they lean back to be seen.
			scene.overrideMaterial = this.shadow;
			for (const a of all) if (a.alpha < 0.6) a.boneco.root.visible = false;
			renderer.render(scene, camera);
			scene.overrideMaterial = null;
			for (const a of all) a.boneco.root.visible = a.alpha > 0.01;
		}
		for (const a of all) stand(a, -this.tilt);
		const lamp = this.lights.spark;
		lamp.intensity = 0;
		if (spark && spark.k > 0) {
			this.world(spark.foot.x, spark.foot.y, lamp.position);
			lamp.position.y = (spark.foot.y - spark.y) / this.escala(spark.foot.y);
			lamp.position.z += 0.5;
			lamp.color.setRGB(spark.color[0], spark.color[1], spark.color[2]);
			lamp.intensity = spark.k * 5;
		}
		renderer.clearDepth();
		renderer.render(scene, camera);
		this.selos.draw(renderer, this.w, this.h);
	}
	/** The dark right under somebody. */
	private dot(i: number, x: number, z: number, size: number, alpha: number) {
		let d = this.dots[i];
		if (!d) {
			const material = new THREE.MeshBasicMaterial({ map: smudge(), transparent: true, depthWrite: false, depthTest: false, toneMapped: false });
			d = { material, mesh: new THREE.Mesh(this.land.geometry, material) };
			d.mesh.renderOrder = 3;
			d.mesh.frustumCulled = false;
			this.dots.push(d);
			this.floor.add(d.mesh);
		}
		d.mesh.visible = alpha > 0.02;
		d.mesh.position.set(x, 0, z);
		d.mesh.scale.set(size, 1, size * 1.5);
		d.material.color.set(this.clima?.shade ?? '#2b2130');
		d.material.opacity = alpha;
	}
	private ring(i: number, at: THREE.Vector3, about: NonNullable<Ator['ring']>) {
		let r = this.rings[i];
		if (!r) {
			const material = new THREE.ShaderMaterial({
				transparent: true,
				depthWrite: false,
				depthTest: false,
				toneMapped: false,
				uniforms: { uCor: { value: new THREE.Color() }, uTipo: { value: 1 } },
				vertexShader: 'varying vec2 vUv; void main() { vUv = uv * 2. - 1.; gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.); }',
				fragmentShader: `
					uniform vec3 uCor;
					uniform float uTipo;
					varying vec2 vUv;
					void main() {
						float r = length(vUv), w = fwidth(r);
						float line = smoothstep(.76 - w, .76, r) * smoothstep(.93 + w, .93, r);
						// A pale casing, so that it reads on any ground.
						float pale = smoothstep(.7 - w, .7, r) * smoothstep(1., 1. - w, r);
						if (uTipo > 1.5) line *= smoothstep(-.15, .15, sin(atan(vUv.y, vUv.x) * 9.));
						float a = max(max(line, pale * .8), .26 * smoothstep(1., 1. - w, r));
						gl_FragColor = vec4(mix(mix(uCor, vec3(1.), .55), mix(vec3(1., .97, .88), uCor, line), max(line, pale)), a);
					}`
			});
			r = { material, mesh: new THREE.Mesh(this.land.geometry, material) };
			r.mesh.renderOrder = 2;
			r.mesh.frustumCulled = false;
			this.rings.push(r);
			this.floor.add(r.mesh);
		}
		r.mesh.visible = true;
		r.mesh.position.copy(at);
		// The ground is seen from above by less than it seems: a circle would look like a line.
		r.mesh.scale.set(about.wide, 1, about.wide * 1.35);
		r.material.uniforms.uCor.value.set(about.color).convertLinearToSRGB();
		r.material.uniforms.uTipo.value = about.kind;
	}

	/** Triangles and pictures sent to the card in the last frame. */
	get conta() {
		return { ...this.renderer.info.render, texturas: this.renderer.info.memory.textures };
	}
	larga() {
		this.free = true;
		(this.place.uniforms.uFoto.value as THREE.Texture | null)?.dispose();
		for (const m of [this.wall, this.land]) m.geometry.dispose();
		for (const d of this.dots) d.material.dispose();
		for (const r of this.rings) r.material.dispose();
		this.place.dispose();
		this.shadow.dispose();
		this.selos.larga();
		this.renderer.dispose();
	}
}

let blot: THREE.Texture | null = null;
function smudge() {
	if (blot) return blot;
	const c = Object.assign(document.createElement('canvas'), { width: 64, height: 64 });
	const g = c.getContext('2d')!;
	const r = g.createRadialGradient(32, 32, 4, 32, 32, 31);
	for (const [k, a] of [[0, 0.9], [0.5, 0.6], [1, 0]]) r.addColorStop(k, `rgba(255,255,255,${a})`);
	g.fillStyle = r;
	g.fillRect(0, 0, 64, 64);
	return (blot = new THREE.CanvasTexture(c));
}
