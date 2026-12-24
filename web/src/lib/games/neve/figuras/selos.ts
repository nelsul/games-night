// What isn't a body: arrows, lights, chips, flakes. Small pictures made on the spot, all in one
// sheet, drawn at once over the stage, in pixels of the canvas.
import * as THREE from 'three';

export type Selo = 'flecha' | 'virote' | 'lasca' | 'luz' | 'corte' | 'onda' | 'floco' | 'raio' | 'folha' | 'estrela' | 'sol';
/** Where each one is in the sheet: x, y, width, height. */
const FOLHA: Record<Selo, [number, number, number, number]> = {
	flecha: [0, 0, 512, 32],
	virote: [512, 0, 256, 32],
	lasca: [780, 0, 32, 32],
	folha: [820, 0, 32, 32],
	floco: [860, 0, 32, 32],
	estrela: [896, 0, 64, 64],
	luz: [0, 64, 128, 128],
	corte: [128, 64, 256, 256],
	onda: [384, 64, 256, 256],
	raio: [640, 64, 128, 256],
	sol: [768, 64, 256, 256]
};
const [W, H] = [1024, 320];
const MOST = 420;

function sheet(): HTMLCanvasElement {
	const c = Object.assign(document.createElement('canvas'), { width: W, height: H });
	const g = c.getContext('2d')!;
	const at = (name: Selo, paint: (w: number, h: number) => void) => {
		const [x, y, w, h] = FOLHA[name];
		g.save();
		g.beginPath();
		g.rect(x, y, w, h);
		g.clip();
		g.translate(x, y);
		paint(w, h);
		g.restore();
	};
	const arrow = (w: number, shaft: string, head: string, feather: string) => {
		// Its tip is near the right end; behind it, the air it cuts.
		const trail = g.createLinearGradient(0, 0, w * 0.6, 0);
		trail.addColorStop(0, 'rgba(255,248,230,0)');
		trail.addColorStop(1, 'rgba(255,248,230,.55)');
		g.fillStyle = trail;
		g.fillRect(0, 13, w * 0.6, 6);
		g.fillStyle = shaft;
		g.fillRect(w * 0.53, 12.5, w * 0.42, 7);
		g.fillStyle = head;
		g.beginPath();
		for (const [x, y] of [[w - 1, 16], [w - 38, 4], [w - 30, 16], [w - 38, 28]]) g.lineTo(x, y);
		g.fill();
		g.fillStyle = feather;
		g.beginPath();
		for (const [x, y] of [[-8, 3], [42, 3], [56, 16], [42, 29], [-8, 29], [6, 16]]) g.lineTo(w * 0.53 + x * (w / 512), y);
		g.fill();
	};
	at('flecha', (w) => arrow(w, '#5d3a22', '#4d5661', '#efe6d2'));
	at('virote', (w) => arrow(w, '#4b3524', '#3f474f', '#8e3a2e'));
	at('lasca', () => {
		g.fillStyle = '#fff';
		g.beginPath();
		for (const [x, y] of [[3, 18], [12, 4], [27, 8], [30, 20], [17, 29]]) g.lineTo(x, y);
		g.fill();
	});
	at('folha', () => {
		g.fillStyle = '#fff';
		g.beginPath();
		g.moveTo(2, 16);
		g.quadraticCurveTo(14, 0, 30, 14);
		g.quadraticCurveTo(18, 32, 2, 16);
		g.fill();
	});
	at('floco', () => {
		const r = g.createRadialGradient(16, 16, 0, 16, 16, 15);
		r.addColorStop(0, 'rgba(255,255,255,1)');
		r.addColorStop(0.45, 'rgba(255,255,255,.85)');
		r.addColorStop(1, 'rgba(255,255,255,0)');
		g.fillStyle = r;
		g.fillRect(0, 0, 32, 32);
	});
	at('estrela', () => {
		g.fillStyle = '#fff';
		g.beginPath();
		for (let i = 0; i < 8; i++) {
			const [a, r] = [(i / 8) * Math.PI * 2, i % 2 ? 6 : 31];
			g.lineTo(32 + Math.cos(a) * r, 32 + Math.sin(a) * r);
		}
		g.fill();
	});
	at('luz', () => {
		const r = g.createRadialGradient(64, 64, 0, 64, 64, 62);
		r.addColorStop(0, 'rgba(255,255,255,1)');
		r.addColorStop(0.35, 'rgba(255,255,255,.55)');
		r.addColorStop(1, 'rgba(255,255,255,0)');
		g.fillStyle = r;
		g.fillRect(0, 0, 128, 128);
	});
	at('corte', () => {
		g.fillStyle = '#fff';
		g.beginPath();
		g.arc(100, 128, 118, -1.15, 1.15);
		g.arc(72, 128, 124, 0.98, -0.98, true);
		g.fill();
	});
	at('onda', () => {
		const r = g.createRadialGradient(128, 128, 84, 128, 128, 126);
		for (const [k, a] of [[0, 0], [0.55, 0.5], [0.8, 1], [0.92, 0.5], [1, 0]]) r.addColorStop(k, `rgba(255,255,255,${a})`);
		g.fillStyle = r;
		g.fillRect(0, 0, 256, 256);
	});
	at('raio', (w, h) => {
		// A shaft of light, wide below.
		const l = g.createLinearGradient(0, 0, w, 0);
		for (const [k, a] of [[0, 0], [0.3, 0.45], [0.5, 1], [0.7, 0.45], [1, 0]]) l.addColorStop(k, `rgba(255,255,255,${a})`);
		g.fillStyle = l;
		g.fillRect(0, 0, w, h);
		const f = g.createLinearGradient(0, 0, 0, h);
		for (const [k, a] of [[0, 0], [0.35, 0.7], [0.85, 1], [1, 0]]) f.addColorStop(k, `rgba(255,255,255,${a})`);
		g.globalCompositeOperation = 'destination-in';
		g.fillStyle = f;
		g.fillRect(0, 0, w, h);
	});
	at('sol', () => {
		// A rising sun, as on the shield: rays of two lengths around a disc.
		g.translate(128, 128);
		g.fillStyle = '#fff';
		for (let i = 0; i < 16; i++) {
			g.save();
			g.rotate((i / 16) * Math.PI * 2);
			g.beginPath();
			g.moveTo(-9, -58);
			g.lineTo(0, i % 2 ? -96 : -124);
			g.lineTo(9, -58);
			g.fill();
			g.restore();
		}
		g.beginPath();
		g.arc(0, 0, 50, 0, 7);
		g.fill();
	});
	return c;
}

export class Selos {
	private scene = new THREE.Scene();
	private camera = new THREE.Camera();
	private geometry = new THREE.InstancedBufferGeometry();
	private a = new Float32Array(MOST * 4);
	private b = new Float32Array(MOST * 4);
	private c = new Float32Array(MOST * 4);
	private d = new Float32Array(MOST * 2);
	private n = 0;
	private material: THREE.ShaderMaterial;

	constructor() {
		const quad = new THREE.PlaneGeometry(1, 1);
		this.geometry.index = quad.index;
		this.geometry.setAttribute('position', quad.attributes.position);
		for (const [name, list, size] of [['aCaixa', this.a, 4], ['aFolha', this.b, 4], ['aCor', this.c, 4], ['aJeito', this.d, 2]] as const) {
			this.geometry.setAttribute(name, new THREE.InstancedBufferAttribute(list, size).setUsage(THREE.DynamicDrawUsage));
		}
		const map = new THREE.CanvasTexture(sheet());
		map.generateMipmaps = false;
		map.minFilter = THREE.LinearFilter;
		this.material = new THREE.ShaderMaterial({
			transparent: true,
			depthTest: false,
			depthWrite: false,
			toneMapped: false,
			blending: THREE.CustomBlending,
			blendSrc: THREE.OneFactor,
			blendDst: THREE.OneMinusSrcAlphaFactor,
			uniforms: { uFolha: { value: map }, uTela: { value: new THREE.Vector2(1, 1) } },
			vertexShader: `
				attribute vec4 aCaixa, aFolha, aCor;
				attribute vec2 aJeito;
				uniform vec2 uTela;
				varying vec2 vUv;
				varying vec4 vCor;
				varying float vSoma;
				void main() {
					vec2 p = position.xy * aCaixa.zw;
					p.y = -p.y;
					float c = cos(aJeito.x), s = sin(aJeito.x);
					p = aCaixa.xy + vec2(p.x * c - p.y * s, p.x * s + p.y * c);
					vUv = aFolha.xy + (vec2(position.x, -position.y) + .5) * aFolha.zw;
					vUv.y = 1. - vUv.y;
					vCor = aCor;
					vSoma = aJeito.y;
					gl_Position = vec4(p.x / uTela.x * 2. - 1., 1. - p.y / uTela.y * 2., 0., 1.);
				}`,
			// Light adds to what is under it; the rest covers it.
			fragmentShader: `
				uniform sampler2D uFolha;
				varying vec2 vUv;
				varying vec4 vCor;
				varying float vSoma;
				void main() {
					vec4 t = texture2D(uFolha, vUv);
					float a = t.a * vCor.a;
					gl_FragColor = vec4(t.rgb * vCor.rgb * a, a * (1. - vSoma));
				}`
		});
		const mesh = new THREE.Mesh(this.geometry, this.material);
		mesh.frustumCulled = false;
		this.scene.add(mesh);
	}

	/** One of them, by its middle. `add` makes it light: 1 only adds to what is under it. */
	poe(name: Selo, x: number, y: number, w: number, h: number, rot: number, alpha: number, color: readonly number[] = [1, 1, 1], add = 0) {
		if (this.n >= MOST || alpha <= 0.004) return;
		const i = this.n++;
		const [u, v, tw, th] = FOLHA[name];
		this.a.set([x, y, w, h], i * 4);
		this.b.set([(u + 0.5) / W, (v + 0.5) / H, (tw - 1) / W, (th - 1) / H], i * 4);
		this.c.set([color[0], color[1], color[2], alpha], i * 4);
		this.d.set([rot, add], i * 2);
	}
	draw(renderer: THREE.WebGLRenderer, w: number, h: number) {
		this.geometry.instanceCount = this.n;
		if (!this.n) return;
		this.n = 0;
		for (const k of ['aCaixa', 'aFolha', 'aCor', 'aJeito']) this.geometry.attributes[k].needsUpdate = true;
		this.material.uniforms.uTela.value.set(w, h);
		renderer.render(this.scene, this.camera);
	}
	larga() {
		(this.material.uniforms.uFolha.value as THREE.Texture).dispose();
		this.material.dispose();
		this.geometry.dispose();
	}
}
