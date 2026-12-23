// The two grounds of the game's interface, drawn by code: run in any page's console (or a
// headless Chrome), it returns the two pictures as WebP data URLs. They repeat without a seam.
(() => {
	const N = 384;
	const hash = (x, y, k) => {
		const s = Math.sin(x * 127.1 + y * 311.7 + k * 74.7) * 43758.5453;
		return s - Math.floor(s);
	};
	/** Smooth noise that repeats every `px` by `py` cells. */
	const noise = (x, y, px, py, k) => {
		const [i, j] = [Math.floor(x), Math.floor(y)];
		const f = (t) => t * t * (3 - 2 * t);
		const [u, v] = [f(x - i), f(y - j)];
		const at = (a, b) => hash(((a % px) + px) % px, ((b % py) + py) % py, k);
		return (at(i, j) * (1 - u) + at(i + 1, j) * u) * (1 - v) + (at(i, j + 1) * (1 - u) + at(i + 1, j + 1) * u) * v;
	};
	const draw = (paint) => {
		const c = document.createElement('canvas');
		c.width = c.height = N;
		const g = c.getContext('2d');
		const d = g.createImageData(N, N);
		for (let y = 0; y < N; y++)
			for (let x = 0; x < N; x++) d.data.set([...paint(x / N, y / N, x, y), 255], (y * N + x) * 4);
		g.putImageData(d, 0, 0);
		return c.toDataURL('image/webp', 0.82);
	};
	const mix = (a, b, t) => a.map((n, i) => n + (b[i] - n) * t);
	const madeira = draw((u, v, x, y) => {
		// Four boards, each with its own tone; the grain runs along them and wavers.
		const b = Math.floor(v * 4);
		const edge = Math.min((v * 4) % 1, 1 - ((v * 4) % 1));
		const w = noise(u * 3, v * 8, 3, 8, b) * 0.09;
		const grain = noise(u * 4, (v + w) * 96, 4, 96, 1) * 0.6 + noise(u * 9, (v + w) * 200, 9, 200, 2) * 0.4;
		const tone = 0.34 + (hash(b, 3, 5) - 0.5) * 0.16 + (grain - 0.5) * 0.5 + (hash(x, y, 7) - 0.5) * 0.05;
		const c = mix([33, 23, 19], [78, 54, 40], Math.max(0, Math.min(1, tone)));
		return edge < 0.018 ? mix(c, [18, 12, 10], 0.75) : edge < 0.036 ? mix(c, [110, 80, 58], 0.22) : c;
	});
	const pergaminho = draw((u, v, x, y) => {
		const blot = noise(u * 4, v * 4, 4, 4, 1) * 0.55 + noise(u * 11, v * 11, 11, 11, 2) * 0.3 + noise(u * 40, v * 40, 40, 40, 3) * 0.15;
		const fibre = noise(u * 60, v * 14, 60, 14, 4);
		return mix([233, 219, 190], [247, 239, 221], Math.max(0, Math.min(1, 0.5 + (blot - 0.5) * 1.1 + (fibre - 0.5) * 0.18 + (hash(x, y, 5) - 0.5) * 0.07)));
	});
	return { madeira, pergaminho };
})();
