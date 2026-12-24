// ../jogo-antes/codigo/animacao/malha.ts
var RETO = { dir: 1, flip: !1, sx: 1, sy: 1, lean: 0, breath: 0, wind: 0, tail: 0, nod: 0, wings: 0, flame: 0, ghost: 0, rot: 0, flash: 0, alpha: 1, gray: 0, tint: [1, 1, 1] }, DOBRA = `uniform vec4 cut;               // which part of the picture
uniform vec4 box;               // left, top, width, height of the picture on the canvas
uniform vec3 fig;               // feet, head's top, middle, as parts of the picture
uniform vec2 sq;
uniform vec4 body;              // lean, breath, wind, tail
uniform vec4 more;              // nod, wings, flame, ghost
uniform vec3 way;               // direction, flip, rotation
uniform float t;
vec2 dobra(vec2 q, out vec2 uv) {
	uv = cut.xy + vec2(way.y > .5 ? 1. - q.x : q.x, q.y) * cut.zw;
	float mid = way.y > .5 ? 1. - fig.z : fig.z;
	float h = (fig.x - fig.y) * box.w;
	// f: how far to its front; v: how high above its feet. Both in heights of the figure.
	float f = (q.x - mid) * box.z / h * way.x;
	float v = (fig.x - q.y) * box.w / h;
	float breath = body.y;
	f *= 1. + breath * .016 * exp(-pow((v - .62) / .2, 2.));
	v += breath * .009 * smoothstep(.15, .75, v);
	f += body.z * .006 * (sin(t * 2.1 + v * 9.) * smoothstep(.78, 1.05, v) + 1.4 * sin(t * 1.7 + v * 7.) * exp(-pow((v - .3) / .16, 2.)));
	v += body.w * sin(t * 2.6 + f * 3.) * .03 * smoothstep(.3, .9, -f);
	v += more.x * .02 * smoothstep(.2, .6, f);
	v += more.y * sin(t * 2.3) * .035 * smoothstep(.16, .6, abs(f));
	f += more.z * sin(t * 3.4 - v * 7.) * .035 * smoothstep(.45, 1., v);
	f += more.w * sin(t * 2. + v * 8.) * .04 * smoothstep(.55, 0., v);
	f += body.x * v * v;
	vec2 p = vec2(f * way.x * sq.x, -v * sq.y) * h;
	float c = cos(way.z), s = sin(way.z);
	p = vec2(p.x * c - p.y * s, p.x * s + p.y * c) + box.xy + vec2(mid * box.z, fig.x * box.w);
	return p;
}`, VERT = `#version 300 es
in vec2 q;
out vec2 uv;
uniform vec2 res;
${DOBRA}
void main() {
	vec2 p = dobra(q, uv);
	gl_Position = vec4(p.x / res.x * 2. - 1., 1. - p.y / res.y * 2., 0., 1.);
}`, FRAG = `#version 300 es
precision mediump float;
in vec2 uv;
out vec4 o;
uniform sampler2D tex;
uniform vec3 look;              // flash, alpha, gray
uniform vec3 tint;
void main() {
	vec4 c = texture(tex, uv);
	c.rgb = mix(c.rgb, vec3(dot(c.rgb, vec3(.3, .59, .11))), look.z) * tint;
	// A warm light, which shows on snow and on a dark wood alike.
	o = vec4(mix(c.rgb, vec3(1., .88, .66) * c.a, look.x), c.a) * look.y;
}`, WHOLE = [0, 0, 1, 1], COLS = 10, ROWS = 18, NAMES = ["cut", "box", "fig", "res", "sq", "body", "more", "way", "t", "look", "tint"];
function read(img2) {
  let c = document.createElement("canvas");
  c.width = 48, c.height = 72;
  let g = c.getContext("2d", { willReadFrequently: !0 });
  g.drawImage(img2, 0, 0, 48, 72);
  let d = g.getImageData(0, 0, 48, 72).data, solid = (x, y) => d[(y * 48 + x) * 4 + 3] > 110, full = [];
  for (let y = 0; y < 72; y++) for (let x = 0; x < 48; x++) solid(x, y) && full.push(y * 48 + x);
  if (!full.length) return { base: 1, top: 0, mid: 0.5, colors: [[1, 1, 1]] };
  let rows = full.map((i) => Math.floor(i / 48)), [first, last] = [rows[0], rows[rows.length - 1]], feet = full.filter((i) => Math.floor(i / 48) > last - (last - first) / 10).map((i) => i % 48), mid = (Math.min(...feet) + Math.max(...feet) + 1) / 2 / 48, colors = [];
  for (let k = 0; k < 40 && colors.length < 5; k++) {
    let i = full[Math.floor(k * 0.618 % 1 * full.length)] * 4;
    d[i] + d[i + 1] + d[i + 2] > 150 && colors.push([d[i] / 255, d[i + 1] / 255, d[i + 2] / 255]);
  }
  return { base: (last + 1) / 72, top: first / 72, mid, colors: colors.length ? colors : [[0.6, 0.6, 0.6]] };
}
var Malha = class {
  /** Throws when this device can't: whoever calls falls back to the still pictures. */
  constructor(canvas, { vert = VERT, frag = FRAG, names = NAMES, grids = [[COLS, ROWS]] } = {}) {
    this.canvas = canvas;
    let gl2 = canvas.getContext("webgl2", { premultipliedAlpha: !0, antialias: !0, powerPreference: "low-power" });
    if (!gl2) throw new Error("no WebGL2");
    this.gl = gl2;
    let p = gl2.createProgram();
    for (let [kind, src] of [
      [gl2.VERTEX_SHADER, vert],
      [gl2.FRAGMENT_SHADER, frag]
    ]) {
      let s = gl2.createShader(kind);
      if (gl2.shaderSource(s, src), gl2.compileShader(s), !gl2.getShaderParameter(s, gl2.COMPILE_STATUS)) throw new Error(gl2.getShaderInfoLog(s) ?? "shader");
      gl2.attachShader(p, s);
    }
    if (gl2.bindAttribLocation(p, 0, "q"), gl2.linkProgram(p), !gl2.getProgramParameter(p, gl2.LINK_STATUS)) throw new Error(gl2.getProgramInfoLog(p) ?? "program");
    gl2.useProgram(p), this.at = Object.fromEntries(names.map((n) => [n, gl2.getUniformLocation(p, n)]));
    let pts = [];
    for (let [cols, rows] of grids) {
      this.grids.push([pts.length / 2, cols * rows * 6]);
      for (let y = 0; y < rows; y++)
        for (let x = 0; x < cols; x++) {
          let [a, b, c, d] = [x / cols, (x + 1) / cols, y / rows, (y + 1) / rows];
          pts.push(a, c, b, c, a, d, b, c, b, d, a, d);
        }
    }
    gl2.bindBuffer(gl2.ARRAY_BUFFER, gl2.createBuffer()), gl2.bufferData(gl2.ARRAY_BUFFER, new Float32Array(pts), gl2.STATIC_DRAW), gl2.enableVertexAttribArray(0), gl2.vertexAttribPointer(0, 2, gl2.FLOAT, !1, 0, 0), gl2.enable(gl2.BLEND), gl2.blendFunc(gl2.ONE, gl2.ONE_MINUS_SRC_ALPHA), gl2.pixelStorei(gl2.UNPACK_PREMULTIPLY_ALPHA_WEBGL, !0), gl2.clearColor(0, 0, 0, 0);
  }
  canvas;
  gl;
  at;
  w = 1;
  h = 1;
  /** The sharpest it draws, in pixels of the screen for each of the page's. */
  sharp = 3;
  /** Each grid's first point and how many it has. */
  grids = [];
  /** `exact`: it is drawn about as large as it is, and needs no smaller copies of itself. */
  texture(source, exact = !1) {
    let gl2 = this.gl, tex = gl2.createTexture();
    return gl2.bindTexture(gl2.TEXTURE_2D, tex), gl2.texImage2D(gl2.TEXTURE_2D, 0, gl2.RGBA, gl2.RGBA, gl2.UNSIGNED_BYTE, source), exact || gl2.generateMipmap(gl2.TEXTURE_2D), gl2.texParameteri(gl2.TEXTURE_2D, gl2.TEXTURE_MIN_FILTER, exact ? gl2.LINEAR : gl2.LINEAR_MIPMAP_LINEAR), gl2.texParameteri(gl2.TEXTURE_2D, gl2.TEXTURE_WRAP_S, gl2.CLAMP_TO_EDGE), gl2.texParameteri(gl2.TEXTURE_2D, gl2.TEXTURE_WRAP_T, gl2.CLAMP_TO_EDGE), tex;
  }
  async load(src) {
    let img2 = new Image();
    img2.src = src, await img2.decode();
    let p = { tex: this.texture(img2), ...read(img2) };
    return this.extra(img2, p), p;
  }
  /** For whoever needs more from a picture that arrived. */
  extra(_img, _p) {
  }
  /** A small picture made here (an arrow, a chip): its middle is what it is placed by. */
  make(w, h, paint) {
    let c = document.createElement("canvas");
    return c.width = w, c.height = h, paint(c.getContext("2d")), { tex: this.texture(c), base: 0.5, top: -0.5, mid: 0.5, colors: [] };
  }
  /** Ready for a new frame of a canvas this large, in CSS pixels. */
  begin(w, h) {
    let d = Math.min(window.devicePixelRatio || 1, this.sharp, 2400 / Math.max(w, 1)), [cw, ch] = [Math.round(w * d), Math.round(h * d)];
    (this.canvas.width !== cw || this.canvas.height !== ch) && (this.canvas.width = cw, this.canvas.height = ch), this.w = w, this.h = h, this.gl.viewport(0, 0, cw, ch), this.gl.clear(this.gl.COLOR_BUFFER_BIT);
  }
  /** `_foot`, where it touches the ground, only matters to the scene in 3D. */
  draw(p, x, y, w, h, b, t, piece, _foot) {
    this.bend(p, x, y, w, h, b, t, piece), this.grid();
  }
  /** Draws one of the grids with what is set now. */
  grid(i = 0) {
    this.gl.drawArrays(this.gl.TRIANGLES, ...this.grids[i]);
  }
  bend(p, x, y, w, h, b, t, piece) {
    let { gl: gl2, at } = this;
    gl2.bindTexture(gl2.TEXTURE_2D, p.tex);
    let f = piece ?? p;
    gl2.uniform4f(at.cut, ...piece?.uv ?? WHOLE), gl2.uniform4f(at.box, x, y, w, h), gl2.uniform3f(at.fig, f.base, f.top, f.mid), gl2.uniform2f(at.res, this.w, this.h), gl2.uniform2f(at.sq, b.sx, b.sy), gl2.uniform4f(at.body, b.lean, b.breath, b.wind, b.tail), gl2.uniform4f(at.more, b.nod, b.wings, b.flame, b.ghost), gl2.uniform3f(at.way, b.dir, b.flip ? 1 : 0, b.rot), gl2.uniform1f(at.t, t), gl2.uniform3f(at.look, b.flash, b.alpha, b.gray), gl2.uniform3f(at.tint, ...b.tint);
  }
  /** Phones keep few of these at once: it is given back when the fight leaves the screen. */
  free() {
    this.gl.getExtension("WEBGL_lose_context")?.loseContext();
  }
};

// ../jogo-antes/codigo/animacao/movimentos.ts
var EASE = {
  out: (k) => 1 - (1 - k) ** 3,
  in: (k) => k ** 3,
  io: (k) => k * k * (3 - 2 * k),
  back: (k) => 1 + 2.7 * (k - 1) ** 3 + 1.7 * (k - 1) ** 2,
  line: (k) => k
};
function valor(track, t, rest = 0) {
  if (!track?.length) return rest;
  if (t <= track[0][0]) return track[0][1];
  for (let i = 1; i < track.length; i++) {
    let [end, to, how = "out"] = track[i];
    if (t < end) {
      let [start, from] = track[i - 1];
      return from + (to - from) * EASE[how]((t - start) / (end - start));
    }
  }
  return track[track.length - 1][1];
}
var CHEGA = { golpe: 250, tiro: 340, bote: 150, desfere: 170, solta: 175 };
var investida = (lead, wound) => {
  let leap = lead - 110;
  return {
    ms: lead + 620,
    pose: [[0, wound ? "mira" : "arma"], [lead - 45, "golpe"], [lead + 170, "fim"], [lead + 300, "pronto"]],
    go: [[0, 0], [wound ? 0 : leap, 0], [lead, 1, "in"], [lead + 230, 1], [lead + 500, 0, "io"]],
    x: wound ? [[0, -0.05], [lead, 0]] : [[0, 0], [leap, -0.07], [lead, 0, "in"]],
    up: [[0, 0], [lead + 230, 0], [lead + 365, 0.09], [lead + 500, 0, "in"]],
    sy: [[0, wound ? 0.93 : 1], [Math.max(1, leap), 0.94, "io"], [lead - 20, 1.05], [lead + 20, 0.94], [lead + 200, 1, "back"], [lead + 500, 1], [lead + 515, 0.96], [lead + 620, 1, "back"]],
    lean: [[0, wound ? -0.07 : 0], [Math.max(1, leap), -0.09], [lead, 0.2, "in"], [lead + 230, 0.05], [lead + 300, -0.06], [lead + 500, 0]],
    wind: [[0, 1], [lead, 5], [lead + 500, 1]]
  };
}, MOVIMENTOS = {
  /** A hero's blow, up close. */
  golpe: investida(CHEGA.golpe, !1),
  /** A creature's, already wound up by `prepara`. */
  bote: investida(CHEGA.bote, !0),
  /** The same, from the wound up pose the roll left them in. */
  desfere: investida(CHEGA.desfere, !0),
  /** The bow half drawn, the arm back: while a roll begins. */
  empunha: { ms: 9e5, stay: !0, pose: [[0, "arma"]], sy: [[0, 0.96], [150, 1.01], [260, 1]], lean: [[0, 0.02], [200, -0.015]] },
  /** At full stretch, and held: while the slots settle. */
  tensiona: { ms: 9e5, stay: !0, pose: [[0, "mira"]], sy: [[0, 0.97], [120, 1.012], [240, 1]], lean: [[0, -0.01], [1400, -0.045, "line"]], shake: [[0, 0], [300, 0], [1500, 0.8]] },
  /** Lets go of what was held. */
  solta: {
    ms: 640,
    pose: [[0, "golpe"], [330, "fim"], [500, "pronto"]],
    sy: [[0, 0.97], [30, 1.03], [180, 1, "back"], [320, 1], [335, 0.98], [500, 0.985], [620, 1, "back"]],
    lean: [[0, -0.03], [35, 0.06], [260, 0, "back"]],
    x: [[0, 0], [30, 0.02], [300, 0, "io"]],
    wind: [[0, 5], [600, 1]]
  },
  /** From where it stands: a bow, a staff, a bell. */
  tiro: {
    ms: 700,
    pose: [[0, "arma"], [80, "mira"], [180, "golpe"], [470, "fim"], [600, "pronto"]],
    x: [[0, 0], [160, -0.03], [185, 0.02], [420, 0, "io"]],
    sy: [[0, 1], [60, 0.97], [165, 1.025], [185, 0.98], [400, 1, "back"]],
    lean: [[0, 0], [165, -0.08], [190, 0.07], [420, 0, "back"]],
    wind: [[0, 1], [180, 1], [190, 5], [600, 1]]
  },
  /** Something out of the bag, thrown. */
  arremessa: { ms: 620, pose: [[0, "gesto"], [420, "pronto"]], x: [[0, 0], [160, -0.03], [185, 0.03], [420, 0, "io"]], sy: [[0, 1], [160, 1.03], [185, 0.97], [400, 1, "back"]], lean: [[0, 0], [165, -0.09], [190, 0.1], [420, 0, "back"]] },
  prepara: { ms: 6e3, pose: [[0, "arma"]], sy: [[0, 1], [160, 0.94], [240, 0.95]], x: [[0, 0], [200, -0.045]], lean: [[0, 0], [200, -0.06]], shake: [[0, 0], [250, 0], [900, 0.6]] },
  dano: { ms: 520, pose: [[0, "apanha"], [360, "pronto"]], x: [[0, 0], [70, -0.07], [260, -0.045], [500, 0, "io"]], sy: [[0, 1], [25, 0.94], [220, 1, "back"]], lean: [[0, 0], [25, -0.14], [330, -0.02, "io"], [500, 0]], flash: [[0, 0.5], [110, 0]], wind: [[0, 5], [500, 1]] },
  /** The same, from a blow with every slot. */
  perfeito: { ms: 720, pose: [[0, "apanha"], [540, "pronto"]], x: [[0, 0], [80, -0.15], [400, -0.1], [700, 0, "io"]], sy: [[0, 1], [25, 0.88], [260, 1.02, "back"], [420, 1]], lean: [[0, 0], [25, -0.26], [450, -0.04, "io"], [700, 0]], flash: [[0, 0.62], [150, 0]], shake: [[0, 1], [300, 0]], wind: [[0, 7], [700, 1]] },
  /** Nothing got through. */
  segura: { ms: 320, pose: [[0, "defende"], [260, "pronto"]], x: [[0, 0], [50, -0.03], [300, 0, "io"]], sy: [[0, 1], [40, 0.96], [300, 1, "back"]], lean: [[0, 0], [50, 0.03], [300, 0]] },
  erra: { ms: 700, pose: [[0, "arma"], [190, "golpe"], [400, "fim"], [560, "pronto"]], go: [[0, 0], [110, 0], [230, 0.3, "in"], [420, 0.34], [660, 0, "io"]], sy: [[0, 1], [100, 0.95], [220, 1.03], [300, 0.96], [460, 1, "back"]], lean: [[0, 0], [100, -0.06], [230, 0.2, "in"], [420, 0.14], [660, 0, "io"]] },
  desiste: { ms: 460, sy: [[0, 1], [160, 0.96, "io"], [440, 1, "io"]], lean: [[0, 0], [160, 0.03, "io"], [440, 0, "io"]] },
  guarda: { ms: 700, pose: [[0, "defende"]], sy: [[0, 1], [110, 0.93], [420, 0.955], [680, 1, "io"]], x: [[0, 0], [110, 0.03], [680, 0, "io"]] },
  /** A skill, an item, a creature's howl. */
  gesto: { ms: 760, pose: [[0, "pronto"], [110, "gesto"], [640, "pronto"]], up: [[0, 0], [120, 0], [260, 0.05], [400, 0, "in"]], sy: [[0, 1], [110, 0.95], [240, 1.06], [400, 0.97], [560, 1, "back"]], wind: [[0, 1], [240, 4], [600, 1]] },
  /** A blow on everybody, from where it stands: spores, a gust, the ground stamped. */
  espalha: { ms: 760, pose: [[0, "arma"], [80, "gesto"], [560, "pronto"]], up: [[0, 0], [90, 0.05], [150, 0, "in"]], sy: [[0, 0.95], [90, 1.07], [155, 0.9], [420, 1, "back"]], lean: [[0, -0.05], [150, 0.05, "in"], [560, 0, "io"]], wind: [[0, 2], [150, 6], [700, 1]] },
  cura: { ms: 700, sy: [[0, 1], [260, 1.03, "io"], [660, 1, "io"]], flash: [[0, 0], [160, 0.22], [600, 0]], wind: [[0, 1], [250, 3], [680, 1]] },
  tonto: { ms: 900, lean: [[0, 0], [200, 0.07, "io"], [450, -0.06, "io"], [700, 0.04, "io"], [880, 0, "io"]], sy: [[0, 1], [200, 0.97], [880, 1]] },
  /** Falls: the picture changes to the fallen one, which lands. */
  cai: { ms: 460, up: [[0, 0.12], [150, 0, "in"]], sy: [[0, 1.08], [150, 1.04], [180, 0.86], [420, 1, "back"]], flash: [[0, 0.5], [140, 0]] },
  levanta: { ms: 560, sy: [[0, 0.8], [240, 1.06], [520, 1, "io"]], flash: [[0, 0.6], [320, 0]] },
  /** A creature is beaten and is gone. */
  some: { ms: 820, stay: !0, pose: [[0, "apanha"], [110, "cai"]], x: [[0, -0.05], [300, -0.12]], up: [[0, 0.04], [150, 0, "in"]], sy: [[0, 1], [110, 1.03], [150, 0.88], [360, 1, "back"]], flash: [[0, 0.3], [110, 0], [420, 0], [820, 0.7]], alpha: [[0, 1], [430, 1], [820, 0, "io"]], wind: [[0, 4], [500, 0]] },
  foge: { ms: 460, stay: !0, x: [[0, 0], [90, 0.04], [460, -1.3, "in"]], up: [[0, 0], [150, 0.05], [260, 0, "in"], [360, 0.05], [460, 0, "in"]], lean: [[0, 0], [150, -0.16]], alpha: [[0, 1], [250, 1], [460, 0]] },
  surge: { ms: 520, up: [[0, 0.2], [240, 0, "in"]], alpha: [[0, 0], [160, 1]], sy: [[0, 1.1], [240, 1.05], [270, 0.86], [500, 1, "back"]] },
  vence: { ms: 900, stay: !0, pose: [[0, "pronto"], [90, "vence"]], up: [[0, 0], [90, 0], [230, 0.11], [370, 0, "in"], [460, 0], [580, 0.07], [700, 0, "in"]], sy: [[0, 1], [80, 0.92], [200, 1.06], [370, 1], [395, 0.93], [470, 0.96], [560, 1.03], [700, 1], [720, 0.95], [880, 1, "back"]] }
};

// ../jogo-antes/codigo/animacao/animador.ts
var PARADO = { dx: 0, dy: 0, up: 0, sy: 1, lean: 0, flash: 0, alpha: 1, wind: 1, shake: 0, away: !1 }, NOVOS = ["cai", "levanta", "surge"], BLEND = 90, LUZ = { arcano: [0.62, 0.72, 1], devocao: [1, 0.86, 0.5], rojao: [1, 0.6, 0.26] }, FAISCAS = [[1, 0.72, 0.3], [1, 0.5, 0.24], [1, 0.92, 0.66]], CURA = [[0.56, 0.78, 0.6], [1, 0.9, 0.6], [0.8, 0.93, 0.75]], Animador = class {
  /** A stage is drawing. Without one (less motion asked for, light graphics, no WebGL) nobody
   *  waits for a blow to land. */
  on = !1;
  /** In milliseconds, and it stands still for an instant when a blow lands. */
  clock = 0;
  places = /* @__PURE__ */ new Map();
  acts = /* @__PURE__ */ new Map();
  last = /* @__PURE__ */ new Map();
  stop = 0;
  flying = [];
  chips = [];
  marks = [];
  /** A blow the camera hasn't answered yet. */
  jolt = null;
  /** Something is happening: worth every frame. Otherwise half of them will do. */
  get busy() {
    return this.acts.size > 0 || this.flying.length > 0 || this.chips.length > 0 || this.marks.length > 0;
  }
  play(key, nome, to, plain = !1) {
    if (!this.on) return;
    let from = NOVOS.includes(nome) ? void 0 : this.last.get(key);
    this.acts.set(key, { nome, move: MOVIMENTOS[nome], at: this.clock, to, from: from ?? PARADO, plain });
  }
  /** Whether somebody is in the middle of this. */
  doing(key, ...nomes) {
    return nomes.includes(this.acts.get(key)?.nome);
  }
  shoot(tipo, from, to, after, ms) {
    this.on && this.flying.push({ tipo, from, to, at: this.clock + after, ms });
  }
  /** A blow lands: everything stops for an instant, chips fly, the picture shakes a little. */
  land(key, weight, perfect, how) {
    let p = this.places.get(key);
    if (!this.on || !p) return;
    this.stop = perfect ? 130 : 75, this.jolt = { zoom: perfect ? 0.075 : 0.03, shake: perfect ? 6 : 2 + 3 * Math.min(1, weight), at: p };
    let light = LUZ[how];
    (how === "corte" || light) && this.marks.push({ key, tipo: light ? "clarao" : "corte", at: this.clock, color: light ?? [1, 0.99, 0.94], dir: p.dir });
    for (let i = 0, n = perfect ? 20 : 11; i < n; i++) {
      let color = light && i % 2 ? light : p.colors[i % p.colors.length];
      this.chips.push({ x: p.x + p.dir * p.w * 0.1, y: p.y - p.h * 0.58, vx: -p.dir * p.h * (0.2 + Math.random() * 0.95), vy: -p.h * (0.15 + Math.random() * 0.95), fall: p.h * 3.4, rot: Math.random() * 6, size: 3 + p.h * (0.025 + Math.random() * 0.04), at: this.clock, ms: 420 + Math.random() * 420, color, soft: !1, foot: p });
    }
    if (how === "rojao")
      for (let i = 0; i < 26; i++) {
        let [turn, speed] = [i / 26 * 6.28 + Math.random() * 0.2, p.h * (0.7 + Math.random() * 0.8)];
        this.chips.push({ x: p.x, y: p.y - p.h * 0.55, vx: Math.cos(turn) * speed, vy: Math.sin(turn) * speed - p.h * 0.2, fall: p.h * 1.3, rot: 0, size: p.h * (0.05 + Math.random() * 0.05), at: this.clock, ms: 480 + Math.random() * 360, color: FAISCAS[i % 3], soft: !0, foot: p });
      }
  }
  /** Motes that rise around somebody. */
  rise(key) {
    let p = this.places.get(key);
    if (!(!this.on || !p))
      for (let i = 0; i < 10; i++) this.chips.push({ x: p.x + (Math.random() - 0.5) * p.w * 0.9, y: p.y - p.h * Math.random() * 0.5, vx: 0, vy: -p.h * (0.35 + Math.random() * 0.35), fall: 0, rot: 0, size: p.h * (0.035 + Math.random() * 0.03), at: this.clock + i * 35, ms: 620 + Math.random() * 300, color: CURA[i % 3], soft: !0, foot: p });
  }
  /** Everybody back in place, at once: it was skipped, or another fight begins. */
  clear() {
    this.acts.clear(), this.last.clear(), this.flying = [], this.chips = [], this.marks = [], this.stop = 0, this.jolt = null;
  }
  /** Those who stayed as a move left them (beaten, gone) are the server's to tell from here on. */
  settle() {
    for (let [key, a] of this.acts) a.move.stay && this.acts.delete(key);
  }
  tick(ms) {
    if (this.stop > 0) {
      this.stop -= ms;
      return;
    }
    this.clock += ms;
  }
  pose(key) {
    let a = this.acts.get(key);
    if (!a) return PARADO;
    let t = this.clock - a.at, m2 = a.move;
    if (t >= m2.ms && !m2.stay) {
      let end = this.last.get(key);
      return this.acts.delete(key), this.last.delete(key), end && a.nome !== "volta" && (Math.abs(end.sy - 1) > 0.02 || Math.abs(end.dx) > 2) ? (this.acts.set(key, { nome: "volta", move: { ms: 160 }, at: this.clock, from: end }), end) : PARADO;
    }
    let me = this.places.get(key), it = a.to ? this.places.get(a.to) : void 0, h = me?.h ?? 0, dir = me?.dir ?? 1, go = valor(m2.go, t), far = me && it ? (it.x - me.x) * dir : 0, way = me && it ? Math.max(0, far - (me.reach && !a.plain ? me.reach * 0.88 : (it.w + me.w) * 0.36)) : h * 0.5, p = {
      dx: dir * (go * way + valor(m2.x, t) * h),
      dy: me && it ? go * (it.y - me.y) * 0.8 : 0,
      up: valor(m2.up, t) * h,
      sy: valor(m2.sy, t, 1),
      lean: valor(m2.lean, t),
      flash: valor(m2.flash, t),
      alpha: valor(m2.alpha, t, 1),
      wind: valor(m2.wind, t, 1),
      shake: valor(m2.shake, t),
      away: go > 0.05,
      quadro: ((q) => a.plain ? q === "golpe" || q === "fim" ? "gesto" : void 0 : q)(m2.pose?.findLast(([at]) => at <= t)?.[1])
    };
    if (t < BLEND) {
      let k = t / BLEND;
      for (let n of ["dx", "dy", "up", "sy", "lean"]) p[n] = a.from[n] + (p[n] - a.from[n]) * k;
    }
    return this.last.set(key, p), p;
  }
  /** The ground shakes, with nobody hit. */
  quake() {
    let p = [...this.places.values()].at(-1);
    this.on && p && (this.jolt = { zoom: 0.03, shake: 9, at: p });
  }
  /** The blow that landed since this was last asked. */
  jolted() {
    let j = this.jolt;
    return this.jolt = null, j;
  }
  /** A light has just burst over them: with it, they flash less, or they would be gone for an instant. */
  lit(key) {
    return this.marks.some((m2) => m2.tipo === "clarao" && m2.key === key);
  }
  /** The brightest light in the air or just landed, for a scene that is lit by it. */
  glow() {
    for (let f of this.flying) {
      let [a, b] = [this.places.get(f.from), this.places.get(f.to)];
      if (!(f.tipo in LUZ) || !a || !b || this.clock < f.at) continue;
      let k = Math.min(1, (this.clock - f.at) / f.ms), y = a.y + (b.y - a.y) * k;
      return { x: a.x + (b.x - a.x) * k, y: y - a.h * 0.7, foot: { x: a.x + (b.x - a.x) * k, y }, color: LUZ[f.tipo], k: 0.8 };
    }
    let c = this.marks.find((m2) => m2.tipo === "clarao"), p = c && this.places.get(c.key);
    return c && p ? { x: p.x, y: p.y - p.h * 0.55, foot: p, color: c.color, k: 1.5 * (1 - (this.clock - c.at) / 210) } : null;
  }
  // ---- What isn't a body: arrows, lights, chips ----
  /** `kit` are the small pictures these are drawn with (see `utensilios`). */
  drawRest(m2, kit2) {
    let now = this.clock, small = (p, x, y, w, h, rot, alpha, foot, tint = [1, 1, 1]) => {
      let b = { ...RETO, rot, alpha, tint };
      m2.draw(p, x - w / 2, y - h / 2, w, h, b, 0, void 0, foot);
    };
    this.flying = this.flying.filter((f) => now < f.at + f.ms + (f.tipo === "flecha" ? 240 : 0));
    for (let f of this.flying) {
      let [a, b] = [this.places.get(f.from), this.places.get(f.to)];
      if (now < f.at || !a || !b) continue;
      let k = Math.min(1, (now - f.at) / f.ms), [x0, y0] = [a.x + a.dir * a.h * (f.tipo === "flecha" ? 0.4 : 0.36), a.y - a.h * (f.tipo === "flecha" ? 0.78 : 0.74)], [x1, y1] = [b.x + b.dir * b.w * 0.1, b.y - b.h * 0.58], arc = f.tipo === "pedra" || f.tipo === "rojao" ? a.h * 0.5 : a.h * 0.04, x = x0 + (x1 - x0) * k, y = y0 + (y1 - y0) * k - Math.sin(Math.PI * k) * arc, slope = Math.atan2(y1 - y0 - Math.cos(Math.PI * k) * Math.PI * arc, x1 - x0), foot = { x, y: a.y + (b.y - a.y) * k };
      if (f.tipo === "flecha") small(kit2.flecha, x - Math.cos(slope) * a.h * 0.3, y - Math.sin(slope) * a.h * 0.3, a.h * 1.05, a.h * 0.075, slope, k < 1 ? 1 : Math.max(0, 1 - (now - f.at - f.ms) / 240), foot);
      else if (f.tipo === "pedra") small(kit2.lasca, x, y, a.h * 0.075, a.h * 0.075, now / 40, 1, foot, [0.42, 0.4, 0.42]);
      else {
        let tint = LUZ[f.tipo];
        small(kit2.luz, x, y, a.h * 0.42, a.h * 0.42, 0, 0.85, foot, tint), small(kit2.luz, x - (x1 - x0) * 0.05, y, a.h * 0.6, a.h * 0.2, slope, 0.5, foot, tint), small(kit2.luz, x, y, a.h * 0.16, a.h * 0.16, 0, 1, foot);
      }
    }
    this.marks = this.marks.filter((c) => now < c.at + 210);
    for (let c of this.marks) {
      let p = this.places.get(c.key);
      if (!p) continue;
      let k = (now - c.at) / 210, s = Math.min(p.h, p.w * 1.6) * (0.85 + k * 0.35);
      c.tipo === "corte" ? small(kit2.corte, p.x, p.y - p.h * 0.55, s, s, c.dir * -0.5, (1 - k) * 0.85, p, c.color) : small(kit2.luz, p.x, p.y - p.h * 0.55, s * 1.3, s * 1.3, 0, (1 - k) * 0.5, p, c.color);
    }
    this.chips = this.chips.filter((c) => now < c.at + c.ms);
    for (let c of this.chips) {
      let t = (now - c.at) / 1e3;
      if (t < 0) continue;
      let k = t * 1e3 / c.ms, [x, y] = [c.x + c.vx * t, c.y + c.vy * t + c.fall * t * t / 2];
      c.soft ? small(kit2.luz, x + Math.sin(t * 5 + c.x) * 3, y, c.size * 1.6, c.size * 1.6, 0, Math.sin(Math.PI * k), c.foot, c.color) : small(kit2.lasca, x, y, c.size, c.size * 0.5, c.rot + t * 9, 1 - k * k, c.foot, c.color);
    }
  }
}, utensilios = (m2) => ({
  flecha: m2.make(512, 32, (g) => {
    let trail = g.createLinearGradient(0, 0, 300, 0);
    trail.addColorStop(0, "rgba(96,74,58,0)"), trail.addColorStop(1, "rgba(96,74,58,.6)"), g.fillStyle = trail, g.fillRect(0, 13, 320, 6), g.fillStyle = "#5d3a22", g.fillRect(270, 13, 210, 6), g.fillStyle = "#4d5661", g.beginPath(), g.moveTo(511, 16), g.lineTo(474, 5), g.lineTo(482, 16), g.lineTo(474, 27), g.fill(), g.fillStyle = "#efe6d2", g.beginPath(), g.moveTo(262, 4), g.lineTo(312, 4), g.lineTo(326, 16), g.lineTo(312, 28), g.lineTo(262, 28), g.lineTo(276, 16), g.fill();
  }),
  lasca: m2.make(32, 32, (g) => {
    g.fillStyle = "#fff", g.beginPath(), g.ellipse(16, 16, 14, 14, 0, 0, 7), g.fill();
  }),
  luz: m2.make(128, 128, (g) => {
    let r = g.createRadialGradient(64, 64, 0, 64, 64, 62);
    r.addColorStop(0, "rgba(255,255,255,1)"), r.addColorStop(0.35, "rgba(255,255,255,.55)"), r.addColorStop(1, "rgba(255,255,255,0)"), g.fillStyle = r, g.fillRect(0, 0, 128, 128);
  }),
  corte: m2.make(256, 256, (g) => {
    g.fillStyle = "#fff", g.beginPath(), g.arc(100, 128, 118, -1.15, 1.15), g.arc(72, 128, 124, 0.98, -0.98, !0), g.fill();
  })
});

// ../jogo-antes/codigo/animacao/corpos.ts
var gente = { pace: 3.5, breath: 1, sway: 1, wind: 1 }, manto = { pace: 4.6, breath: 0.7, sway: 1.2, wind: 2.2 }, fera = { pace: 2.8, breath: 1.1, sway: 0.4, tail: 1, nod: 1 }, palha = { pace: 5, sway: 2.4, wind: 1.6 }, mole = { pace: 3, breath: 0.8, sway: 0.6, soft: 1 }, CORPOS = {
  espantalho_torto: palha,
  ceifador_de_palha: { ...palha, breath: 0.6, sway: 1.3 },
  corvo_do_restolho: { pace: 2.2, breath: 1, sway: 0.5, nod: 1.6, tail: 0.7 },
  garca_cinzenta: { pace: 3.4, breath: 0.6, sway: 0.7, wings: 0.8, nod: 0.8 },
  coruja_palida: { pace: 3.2, breath: 1, sway: 0.4, wings: 1 },
  raposa_gatuna: { ...fera, pace: 2.3, tail: 1.5 },
  javali_ruivo: { ...fera, pace: 2.6, tail: 0.6 },
  lobo_de_cobre: fera,
  lobo_claro: fera,
  lobo_magro: { ...fera, pace: 2.4 },
  uivante: { ...fera, wind: 2, tail: 1.6, nod: 0.4 },
  lince_das_neves: { ...fera, pace: 2.4, tail: 0.8 },
  velha_galhada: { ...fera, pace: 4.2, tail: 0.3, nod: 0.6 },
  urso_sonolento: { pace: 4.8, breath: 2, sway: 0.4, nod: 0.5 },
  tecela_de_folhas: { pace: 2, breath: 1.2, sway: 0.5, soft: 0.6 },
  cogumelo_andante: mole,
  rola_neve: { ...mole, pace: 3.8 },
  sapo_boi: { pace: 2.4, breath: 1.6, soft: 0.8 },
  eco_da_bruma: { pace: 4, sway: 1.4, ghost: 1, wind: 1 },
  fogo_fatuo: { pace: 2.2, breath: 0.6, sway: 0.6, flame: 1, soft: 0.5 },
  barqueiro: manto,
  monge_oco: manto,
  ceifeira_de_geada: manto,
  dama_do_silencio: manto,
  invernia: { ...manto, pace: 5.2 },
  gelido: { pace: 4.4, breath: 0.7, sway: 0.7 },
  gargula_de_gelo: { pace: 3.8, breath: 0.8, sway: 0.3, wings: 0.7 },
  coracao_da_invernia: { pace: 1.5, beat: 1 }
}, corpo = (tipo, id) => tipo === "heroi" ? gente : CORPOS[id] ?? gente;

// pagina/fixo.ts
var FIXOS = {
  feiticeira: { nome: "Feiticeira", trajes: { a: "Casaco de viagem", b: "Manto do Bosque" }, elmo: "Chap\xE9u", armas: { cajado: "Cajado" }, altura: 0.97 },
  cavaleiro: { nome: "Cavaleiro", trajes: { a: "Malha e tabardo", b: "Armadura de placas" }, elmo: "Elmo", armas: { espada: "Espada", escudo: "Escudo" }, altura: 0.95 }
}, LADO = ["luvas", "botas", "elmo"], folhas = /* @__PURE__ */ new Map(), imagens = /* @__PURE__ */ new Map(), mapa = (q) => (folhas.has(q) || folhas.set(q, fetch(`fixos/${q}/folha.json`).then((r) => r.json())), folhas.get(q)), pixels = (q, n, f) => {
  let src = `fixos/${q}/${n}.webp`;
  return imagens.has(src) || imagens.set(src, (async () => {
    let i = Object.assign(new Image(), { src });
    await i.decode();
    let g = Object.assign(document.createElement("canvas"), { width: f.w, height: f.h }).getContext("2d", { willReadFrequently: !0 });
    return g.drawImage(i, 0, 0), g.getImageData(0, 0, f.w, f.h).data;
  })()), imagens.get(src);
};
async function montaFixo(v) {
  let f = await mapa(v.quem), usa2 = LADO.filter((k) => v[k]), armas = Object.keys(FIXOS[v.quem].armas).filter((a) => v.armas.includes(a)), [base, tira, cobre, remendo, longe, mao, pecas, objetos] = await Promise.all([
    pixels(v.quem, v.traje, f),
    pixels(v.quem, `${v.traje}-tira`, f),
    pixels(v.quem, `${v.traje}-cobre`, f),
    pixels(v.quem, `${v.traje}-remendo`, f),
    pixels(v.quem, "longe", f),
    pixels(v.quem, "mao", f),
    Promise.all(["botas", "elmo", "luvas"].filter((k) => v[k]).map((k) => pixels(v.quem, k, f))),
    Promise.all(armas.map((a) => pixels(v.quem, a, f)))
  ]), canais = usa2.map((k) => LADO.indexOf(k)), ordem = ["botas", "elmo", "luvas"].filter((k) => v[k]).map((k) => LADO.indexOf(k)), fundo = armas.map((a) => a === "espada" ? 2 : 1), from = performance.now(), canvas = Object.assign(document.createElement("canvas"), { width: f.w, height: f.h }), g = canvas.getContext("2d"), out = g.createImageData(f.w, f.h), o = out.data, punho = v.traje === "b" ? 1 : 0;
  for (let [bx, by, bw, bh] of Object.values(f.poses))
    for (let y = by; y < by + bh; y++)
      for (let i = (y * f.w + bx) * 4, end = i + bw * 4; i < end; i += 4) {
        let fora = 0;
        for (let c of canais) tira[i + c] > fora && (fora = tira[i + c]);
        let de = fora === 128 ? remendo : base, a = fora > 128 ? 0 : de[i + 3] / 255, [r, gr, b] = [de[i] * a, de[i + 1] * a, de[i + 2] * a];
        for (let k = 0; k < pecas.length; k++) {
          let p = pecas[k];
          if (!p[i + 3]) continue;
          let A = p[i + 3] / 255 * (1 - cobre[i + ordem[k]] / 255);
          r = p[i] * A + r * (1 - A), gr = p[i + 1] * A + gr * (1 - A), b = p[i + 2] * A + b * (1 - A), a = A + a * (1 - A);
        }
        let tem = !1;
        for (let p of objetos) p[i + 3] && (tem = !0);
        if (tem) {
          let fecha = mao[i + (v.luvas ? 2 : punho)] > 127, z = objetos.map((_, k) => fecha && a > 0.3 ? longe[i] - 1 : v.quem === "feiticeira" ? 256 : longe[i + fundo[k]]), fila2 = objetos.map((_, k) => k).sort((p, q) => z[p] - z[q]), [R, G, B, T] = [0, 0, 0, 0], poe2 = (cr, cg, cb, A) => (R = cr + R * (1 - A), G = cg + G * (1 - A), B = cb + B * (1 - A), T = A + T * (1 - A)), corpo2 = !1;
          for (let k of fila2) {
            !corpo2 && z[k] >= longe[i] && (poe2(r, gr, b, a), corpo2 = !0);
            let A = objetos[k][i + 3] / 255;
            A && poe2(objetos[k][i] * A, objetos[k][i + 1] * A, objetos[k][i + 2] * A, A);
          }
          corpo2 || poe2(r, gr, b, a), [r, gr, b, a] = [R, G, B, T];
        }
        a && (o[i] = r / a, o[i + 1] = gr / a, o[i + 2] = b / a, o[i + 3] = a * 255);
      }
  return g.putImageData(out, 0, 0), { folha: f, canvas, ms: performance.now() - from };
}

// pagina/monta.ts
var CORES = { palha: "#d9ba78", castanho: "#704634", preto: "#3b3843", ruivo: "#bd5c33", grisalho: "#b3ada6" }, PELES = { clara: "#fed8b3", dourada: "#eabb95", morena: "#cf9468", escura: "#93624a", brumeira: "#b6bdc2" }, NATURAL = { curto: "palha", rabo: "castanho" }, LONGE = { cavaleiro: "tunica", manto: "tunica", "cavaleiro-f": "tunica-f", "manto-f": "tunica-f", moca: "cabeca", velho: "cabeca", cacheado: "cabeca", solto: "cabeca" }, cache = /* @__PURE__ */ new Map(), folha, marcas = /* @__PURE__ */ new Map(), mapa2 = () => folha ??= fetch("pecas/folha.json").then((r) => r.json());
async function pixels2(src, w, h) {
  let i = new Image();
  i.src = src, await i.decode();
  let c = document.createElement("canvas");
  [c.width, c.height] = [w, h];
  let g = c.getContext("2d", { willReadFrequently: !0 });
  return g.imageSmoothingQuality = "high", g.drawImage(i, 0, 0, w, h), g.getImageData(0, 0, w, h).data;
}
var camada = (n, f) => (cache.has(n) || cache.set(n, Promise.all([pixels2(`pecas/${n}.webp`, f.w, f.h), pixels2(`pecas/${LONGE[n] ?? n}-longe.webp`, f.w, f.h)]).then(([cor, longe]) => ({ cor, longe }))), cache.get(n)), marca = (n, f) => (marcas.has(n) || marcas.set(n, pixels2(`pecas/${n}.webp`, f.w, f.h)), marcas.get(n)), rgb = (hex) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
async function monta(t) {
  let f = await mapa2(), falls = LONGE[t.cabelo] === "cabeca", roupa = t.corpo === "f" ? `${t.roupa}-f` : t.roupa, nomes = [roupa, t.rosto, ...t.cabelo === "careca" ? [] : [t.cabelo], ...t.escudo ? ["escudo"] : [], ...t.espada ? ["espada"] : []], [all, brows, mao, ...skins] = await Promise.all([Promise.all(nomes.map((n2) => camada(n2, f))), marca(`${t.rosto}-sobrancelha`, f), marca(`${roupa}-mao`, f), marca(`${roupa}-pele`, f), marca(`${t.rosto}-pele`, f)]), tom = [roupa, t.rosto].map((n2) => rgb(PELES[t.pele]).map((v, i) => v / f.tons[n2][i])), apaga = falls ? await marca(`${t.cabelo}-apaga`, f) : null, from = performance.now(), canvas = document.createElement("canvas");
  [canvas.width, canvas.height] = [f.w, f.h];
  let g = canvas.getContext("2d"), out = g.createImageData(f.w, f.h), o = out.data, n = all.length, hair = nomes.indexOf(t.cabelo), held = n - Number(t.escudo) - Number(t.espada), [hr, hg, hb] = f.tons[t.cabelo] ?? [255, 255, 255], light = (hr * 0.3 + hg * 0.6 + hb * 0.1) / 255, dye = NATURAL[t.cabelo] !== t.cor, tinge = rgb(CORES[t.cor]), near = new Float32Array(n), who = new Int8Array(n);
  for (let [bx, by, bw, bh] of Object.values(f.poses))
    for (let y = by; y < by + bh; y++)
      for (let i = (y * f.w + bx) * 4, end = i + bw * 4; i < end; i += 4) {
        let c = 0, head = 0;
        for (let k = 0; k < n; k++) {
          if (!all[k].cor[i + 3] || k === 1 && apaga && apaga[i] > 127) continue;
          let z = all[k].longe[i];
          k === hair ? z = Math.max(z + 6, head + 1, falls && all[0].cor[i + 3] ? all[0].longe[i] + 1 : 0) : k === 1 && all[0].cor[i + 3] > 40 && (z = Math.min(z, all[0].longe[i] - 1)), k === 1 && (head = z), k >= held && mao[i] > 127 && (z = Math.min(z, all[0].longe[i] - 1));
          let j = c++;
          for (; j && near[j - 1] > z; j--) near[j] = near[j - 1], who[j] = who[j - 1];
          near[j] = z, who[j] = k;
        }
        if (!c) continue;
        let [r, gr, b, a] = [0, 0, 0, 0];
        for (let j = 0; j < c; j++) {
          let k = who[j], p = all[k].cor, [R, G, B] = [p[i], p[i + 1], p[i + 2]], A = p[i + 3] / 255;
          if (k === hair && dye) {
            let l = (R * 0.3 + G * 0.6 + B * 0.1) / 255 / light, shine = Math.max(0, l - 1.12) * 90;
            [R, G, B] = tinge.map((v) => Math.min(255, v * Math.min(l, 1.35) + shine));
          } else if (k === 1 && brows[i]) {
            let l = Math.min(1.3, (R * 0.3 + G * 0.6 + B * 0.1) / 255 / 0.57) * 0.78, w = brows[i] / 255;
            [R, G, B] = [R, G, B].map((v, q) => v + (Math.min(255, tinge[q] * l) - v) * w);
          }
          if (k < 2 && skins[k][i]) {
            let w = skins[k][i] / 255, q = tom[k];
            R *= 1 + (q[0] - 1) * w, G *= 1 + (q[1] - 1) * w, B *= 1 + (q[2] - 1) * w;
          }
          r = R * A + r * (1 - A), gr = G * A + gr * (1 - A), b = B * A + b * (1 - A), a = A + a * (1 - A);
        }
        o[i] = r / a, o[i + 1] = gr / a, o[i + 2] = b / a, o[i + 3] = a * 255;
      }
  return g.putImageData(out, 0, 0), { folha: f, canvas, ms: performance.now() - from };
}
var QUADROS = [["pronto", "Em guarda"], ["arma", "Arma o golpe"], ["golpe", "Golpe"], ["fim", "Fim do golpe"], ["defende", "Defesa"], ["gesto", "Chamado"], ["apanha", "Apanha"], ["vence", "Vit\xF3ria"]];

// pagina/oficina.ts
var $ = (id) => document.getElementById(id), usa = { corpo: "f", roupa: "manto", rosto: "moca", pele: "clara", cabelo: "rabo", cor: "ruivo", espada: !0, escudo: !0 }, altura = 1, palco = $("palco");
$("luta").getContext("webgl2", { premultipliedAlpha: !0, antialias: !0, powerPreference: "low-power", preserveDrawingBuffer: !0 });
var m = new Malha($("luta")), kit = utensilios(m), anim = new Animador();
anim.on = !0;
var quieto = matchMedia("(prefers-reduced-motion: reduce)").matches, sombra = () => palco.insertBefore(Object.assign(document.createElement("div"), { className: "sombra" }), $("luta")), antigas = await (await fetch("cena/poses.json")).json(), [bento, lobo] = await Promise.all([m.load("cena/heroi-bento.webp"), m.load("cena/inimigo-lobo_claro.webp")]), quem = { lobo: { key: "lobo", id: "lobo_claro", folha: antigas.lobo, tex: lobo, sombra: sombra() } }, novo = {}, modo = "fixos", eu = "feiticeira", vestem = {
  feiticeira: { quem: "feiticeira", traje: "b", elmo: !0, luvas: !0, botas: !0, armas: ["cajado"] },
  cavaleiro: { quem: "cavaleiro", traje: "a", elmo: !1, luvas: !0, botas: !0, armas: ["espada", "escudo"] }
}, atua = () => modo === "fixos" ? eu : "heroi", hoje = !1, poses = !1, gl = m, vez = {}, feitos = 0;
async function pinta(key, faz) {
  let minha = vez[key] = (vez[key] ?? 0) + 1, { folha: folha2, canvas, ms } = await faz();
  if (minha !== vez[key]) return;
  let velha = novo[key]?.tex;
  novo[key] = { folha: folha2, canvas, tex: { tex: gl.texture(canvas), ...read(canvas) } }, poe(), velha && gl.gl.deleteTexture(velha.tex), mostra(), Object.assign(window, { oficina: { usa, vestem, veste, visual, troca, faz: faz_, luta, novo, ms, anim, congela, solta: () => preso = null } }), document.documentElement.dataset.pronto = String(++feitos);
}
async function veste(o = {}) {
  Object.assign(usa, o), barra(), await pinta("heroi", () => monta(usa));
}
async function visual(q, o = {}) {
  Object.assign(vestem[q], o), barra(), await pinta(q, () => montaFixo(vestem[q]));
}
async function troca(para) {
  modo = para, fila = [], anim.clear(), hoje = !1, poe(), barra(), $("aviso").hidden = modo === "fixos" ? !!novo.feiticeira && !!novo.cavaleiro : !!novo.heroi, modo === "criador" && !novo.heroi && await veste(), modo === "fixos" && await Promise.all(["cavaleiro", "feiticeira"].filter((q) => !novo[q]).map((q) => visual(q))), $("aviso").hidden = !0, mostra();
}
function poe() {
  for (let key of ["feiticeira", "cavaleiro", "heroi"]) {
    let n = novo[key];
    if (!n || key === "heroi" != (modo === "criador")) {
      quem[key]?.sombra.remove(), delete quem[key];
      continue;
    }
    let s = quem[key]?.sombra ?? sombra();
    quem[key] = hoje && key === atua() ? { key, id: "bento", folha: antigas.bento, tex: bento, sombra: s, tempo: "hoje" } : { key, id: "bento", folha: n.folha, tex: n.tex, sombra: s };
  }
}
var fila = [], relogio = 0, passo = 1, depois = (ms, f) => fila.push([relogio + ms, f]), bate = (a, b, at, nome, como, forte = !1) => {
  depois(at, () => anim.play(a, nome, b)), depois(at + CHEGA[nome], () => (anim.play(b, como), anim.land(b, forte ? 1 : 0.5, forte, como === "segura" ? "" : "corte")));
}, lanca = (a, at, como = "dano", forte = !1) => {
  depois(at, () => (anim.play(a, "tiro", "lobo"), anim.shoot("arcano", a, "lobo", 190, CHEGA.tiro - 190))), depois(at + CHEGA.tiro, () => (anim.play("lobo", como), anim.land("lobo", forte ? 1 : 0.5, forte, "arcano")));
}, ataca = (a, at, como = "dano", forte = !1) => a === "feiticeira" && !hoje ? lanca(a, at, como, forte) : bate(a, "lobo", at, "golpe", como, forte), CENAS = {
  atacar: ["Atacar", () => ataca(atua(), 0)],
  defender: ["Defender", () => {
    anim.play("lobo", "prepara"), depois(250, () => anim.play(atua(), "guarda")), bate("lobo", atua(), 750, "bote", "segura");
  }],
  apanhar: ["Apanhar", () => {
    anim.play("lobo", "prepara"), bate("lobo", atua(), 700, "bote", "perfeito", !0);
  }],
  chamar: ["Chamar", () => anim.play(atua(), "gesto")],
  vencer: ["Vencer", () => {
    let todos = modo === "fixos" ? ["cavaleiro", "feiticeira"] : [atua()];
    for (let q of todos) anim.play(q, "vence");
    depois(2600, () => {
      for (let q of todos) anim.play(q, "desiste");
    });
  }]
}, faz_ = (k) => {
  fila = [], anim.clear(), CENAS[k][1]();
};
function luta() {
  fila = [], anim.clear();
  let [a, b] = modo === "fixos" ? ["cavaleiro", "feiticeira"] : ["heroi", "heroi"];
  ataca(a, 200), depois(1500, () => anim.play("lobo", "prepara")), depois(1900, () => anim.play(a, "guarda")), bate("lobo", a, 2350, "bote", "segura"), ataca(b, 3700), depois(5e3, () => anim.play("lobo", "prepara")), bate("lobo", b, 5900, "bote", "perfeito", !0), depois(7300, () => anim.play(a, "gesto")), ataca(b, 8400, "some", !0), depois(9700, () => {
    for (let q of /* @__PURE__ */ new Set([a, b])) anim.play(q, "vence");
  }), depois(12400, () => {
    for (let q of /* @__PURE__ */ new Set([a, b])) anim.play(q, "desiste");
    anim.play("lobo", "surge");
  });
}
var onda = (t, pace, phase = 0) => Math.sin(t * 2 * Math.PI / pace + phase), ultimo = 0, tranco = null, preso = null, congela = (q, l) => {
  fila = [], anim.clear(), preso = typeof q == "string" ? { quadro: q, lobo: l } : { quadros: q, lobo: l };
};
function desenha(agora) {
  requestAnimationFrame(desenha);
  let dt = Math.min(agora - ultimo, 50) * passo;
  ultimo = agora, relogio += dt;
  let prontos = fila.filter(([at]) => at <= relogio);
  fila = fila.filter(([at]) => at > relogio);
  for (let [, f] of prontos) f();
  if (anim.tick(dt), poses) return;
  let [W, H, t] = [palco.clientWidth, palco.clientHeight, quieto || preso ? 0 : agora / 1e3];
  m.begin(W, H);
  let dois = modo === "fixos", tall = Math.min(H * 0.63, W * (dois ? 0.385 : 0.45)), y = H * 0.5 + tall * 0.62, LUGAR = { lobo: [dois ? 0.93 : 0.68, 0.02], heroi: [-0.66, 0], cavaleiro: [0.03, 0.05], feiticeira: [-0.84, -0.05] }, gente2 = [quem.lobo, quem.feiticeira, quem.cavaleiro, quem.heroi].filter((b) => !!b);
  for (let b of gente2) {
    let fera2 = b.key === "lobo", h = fera2 ? tall * 0.72 : b.tempo ? tall : b.key === "heroi" ? tall * altura : tall * FIXOS[b.key].altura, q = b.folha.poses.golpe, [x, z] = LUGAR[b.key];
    anim.places.set(b.key, { x: W / 2 + x * tall, y: y + z * tall, w: h * (fera2 ? 1.2 : 0.62), h, dir: fera2 ? -1 : 1, reach: (fera2 ? q[4] : q[2] - q[4]) * h / b.folha.tall + tall * (fera2 ? 0.1 : 0.24), colors: b.tex.colors });
  }
  let linha = [];
  for (let b of gente2) {
    let at = anim.places.get(b.key), p = anim.pose(b.key), c = corpo(b.key === "lobo" ? "inimigo" : "heroi", b.id), fase = b.key === "lobo" ? 2.1 : 0, breath = onda(t, c.pace, fase), slow = onda(t, c.pace * 2.3, fase), want = (b.key === "lobo" ? preso?.lobo : preso && "quadros" in preso ? preso.quadros[b.key] : preso?.quadro) ?? p.quadro ?? "pronto";
    !b.folha.poses[want] && want === "mira" && (want = "arma");
    let [px, py, pw, ph, ax, above] = b.folha.poses[want] ?? b.folha.poses.pronto, k = at.h / b.folha.tall, base = (ph + above) / ph, piece = { uv: [px / b.folha.w, py / b.folha.h, pw / b.folha.w, ph / b.folha.h], base, top: base - b.folha.tall / ph, mid: ax / pw }, dobra = { ...RETO, dir: at.dir, sx: 2 - p.sy, sy: p.sy, lean: p.lean + slow * 7e-3 * (c.sway ?? 0) * (p.away ? 0.3 : 1), breath: breath * (c.breath ?? 0), wind: (c.wind ?? 0.4) * p.wind, tail: c.tail ?? 0, nod: slow * (c.nod ?? 0), flash: p.flash, alpha: p.alpha }, [x, yy] = [at.x - ax * k + p.dx + Math.sin(t * 95) * p.shake * 1.6, at.y - (ph + above) * k + p.dy - p.up];
    linha.push({ z: p.away ? 9 : at.y / 1e4, f: () => m.draw(b.tex, x, yy, pw * k, ph * k, dobra, t, piece) });
    let larga = at.h * (b.key === "lobo" ? 0.98 : 0.62);
    Object.assign(b.sombra.style, { width: `${larga}px`, height: `${larga * 0.16}px`, translate: `${at.x + p.dx - larga / 2}px ${at.y + p.dy - larga * 0.075}px`, scale: `${Math.max(0.5, 1 - p.up / (at.h * 0.5))}`, opacity: `${p.alpha}` });
  }
  for (let l of linha.sort((a, b) => a.z - b.z)) l.f();
  anim.drawRest(m, kit);
  let j = anim.jolted();
  j && (tranco = { at: agora, k: j.shake });
  let s = tranco ? (agora - tranco.at) / 380 : 1;
  palco.style.translate = s < 1 && !quieto ? `${Math.sin(s * 34) * tranco.k * (1 - s) ** 2}px ${Math.cos(s * 27) * tranco.k * 0.6 * (1 - s) ** 2}px` : "";
}
var fotos = [], img = (src) => Object.assign(new Image(), { src }), bentoImg = img("cena/heroi-bento.webp");
await bentoImg.decode();
fotos.push(["Feiticeira", () => modo === "fixos" ? novo.feiticeira && [novo.feiticeira.canvas, novo.feiticeira.folha] : void 0], ["Cavaleiro", () => modo === "fixos" ? novo.cavaleiro && [novo.cavaleiro.canvas, novo.cavaleiro.folha] : void 0], ["Montado por pe\xE7as", () => modo === "criador" ? novo.heroi && [novo.heroi.canvas, novo.heroi.folha] : void 0], ["Bento pintado inteiro, como \xE9 no jogo hoje", () => [bentoImg, antigas.bento]]);
function mostra() {
  if ($("folha").hidden = !poses, $("luta").style.visibility = poses ? "hidden" : "", !poses) return;
  let parts = [];
  for (let [titulo, f] of fotos) {
    let got = f();
    if (got) {
      parts.push(Object.assign(document.createElement("h2"), { textContent: titulo }));
      for (let [q, nome] of QUADROS) {
        let [pic, folha2] = got, [x, y, w, h, ax, above] = folha2.poses[q], c = Object.assign(document.createElement("canvas"), { width: 500, height: 560 }), k = 370 / folha2.tall, g = c.getContext("2d");
        g.imageSmoothingQuality = "high", g.drawImage(pic, x, y, w, h, 236 - (ax + w / 2) / 2 * k, 526 - (h + above) * k, w * k, h * k);
        let fig = document.createElement("figure");
        fig.append(c, Object.assign(document.createElement("figcaption"), { textContent: nome })), parts.push(fig);
      }
    }
  }
  $("folha").replaceChildren(...parts);
}
var OPCOES = {
  corpo: ["Corpo", { m: "Homem", f: "Mulher" }],
  rosto: ["Rosto", { cabeca: "Rapaz", moca: "Mo\xE7a", velho: "Veterano" }],
  pele: ["Pele", PELES],
  cabelo: ["Cabelo", { curto: "Curto", cacheado: "Cacheado", solto: "Solto", rabo: "Rabo de cavalo", careca: "Careca" }],
  cor: ["Cor do cabelo", CORES],
  roupa: ["Roupa", { tunica: "T\xFAnica", cavaleiro: "Armadura", manto: "Casaco de mago" }]
}, NOMES = { brumeira: "dos Brumeiros" };
function sorteia() {
  let o = {};
  for (let [k, [, lista]] of Object.entries(OPCOES)) {
    let todos = Object.keys(lista);
    o[k] = todos[Math.floor(Math.random() * todos.length)];
  }
  altura = 0.93 + Math.random() * 0.13, veste(o);
}
var botao = (t, f, on, c = "", label = "") => {
  let e = document.createElement("button");
  return e.append(t), e.onclick = f, e.className = c, on !== void 0 && (e.ariaPressed = String(on)), label && (e.ariaLabel = e.title = label), e;
};
function barra() {
  let trava = (e, off) => (e.disabled = off, e), linha = (titulo, ...x) => {
    let f = document.createElement("fieldset");
    return f.disabled = hoje, titulo && f.append(Object.assign(document.createElement("legend"), { textContent: titulo })), f.append(...x), f;
  }, [foco, rolado, descido] = [document.activeElement?.id, $("acoes").scrollLeft, $("painel").scrollTop], aba = linha("", ...[["fixos", "Prontos"], ["criador", "Por pe\xE7as"]].map(([k, nome]) => Object.assign(botao(nome, () => troca(k), modo === k), { id: `modo-${k}` })));
  aba.disabled = !1, aba.className = "abas";
  let outros = modo === "fixos" ? prontos() : pecas();
  $("painel").replaceChildren(aba, ...outros);
  function prontos() {
    let [F, v] = [FIXOS[eu], vestem[eu]], com = (id, e) => Object.assign(e, { id }), peca = (k, nome) => com(k, botao(nome, () => visual(eu, { [k]: !v[k] }), v[k])), quemE = linha("Personagem", ...Object.keys(FIXOS).map((q) => com(`quem-${q}`, botao(FIXOS[q].nome, () => (eu = q, poe(), barra()), eu === q))));
    return quemE.disabled = !1, [
      quemE,
      linha("Traje", ...["a", "b"].map((k) => com(`traje-${k}`, botao(F.trajes[k], () => visual(eu, { traje: k }), v.traje === k)))),
      linha("Pe\xE7as", peca("elmo", F.elmo), peca("luvas", eu === "cavaleiro" ? "Manoplas" : "Luvas"), peca("botas", eu === "cavaleiro" ? "Grevas" : "Botas")),
      linha("Na m\xE3o", ...Object.entries(F.armas).map(([k, nome]) => com(`arma-${k}`, botao(nome, () => visual(eu, { armas: v.armas.includes(k) ? v.armas.filter((a) => a !== k) : [...v.armas, k] }), v.armas.includes(k)))))
    ];
  }
  function pecas() {
    let campos = Object.entries(OPCOES).map(
      ([k, [titulo, lista]]) => linha(titulo, ...Object.entries(lista).map(([v, nome]) => {
        let cor = nome.startsWith("#") && document.createElement("i");
        cor && (cor.style.background = nome);
        let e = botao(cor || nome, () => veste({ [k]: v }), usa[k] === v, cor ? "cor" : "", cor ? `${titulo}: ${NOMES[v] ?? v}` : "");
        return e.id = `${k}-${v}`, e;
      }))
    ), regua = Object.assign(document.createElement("input"), { type: "range", id: "altura", min: "0.9", max: "1.08", step: "0.01", value: String(altura), ariaLabel: "Altura" });
    return regua.oninput = () => altura = Number(regua.value), [trava(Object.assign(botao("Sortear", sorteia, void 0, "forte"), { id: "sortear" }), hoje), ...campos, linha("Na m\xE3o", botao("Espada", () => veste({ espada: !usa.espada }), usa.espada), botao("Escudo", () => veste({ escudo: !usa.escudo }), usa.escudo)), linha("Altura", regua)];
  }
  $("acoes").replaceChildren(
    trava(botao("Luta", luta, void 0, "forte"), poses),
    ...Object.entries(CENAS).map(([k, [n]]) => trava(botao(n, () => faz_(k)), poses)),
    trava(botao("Bento de hoje", () => {
      hoje = !hoje, poe(), barra();
    }, hoje), poses),
    botao("As 8 poses", () => {
      poses = !poses, hoje = !1, poe(), mostra(), barra();
    }, poses),
    botao(passo === 1 ? "1\xD7" : passo === 0.5 ? "\xBD\xD7" : "\u2155\xD7", () => {
      passo = passo === 1 ? 0.5 : passo === 0.5 ? 0.2 : 1, barra();
    }, void 0, "", "Velocidade")
  ), $("acoes").scrollLeft = rolado, $("painel").scrollTop = descido, foco && document.getElementById(foco)?.focus();
}
await troca("fixos");
requestAnimationFrame(desenha);
