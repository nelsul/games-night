var __defProp = Object.defineProperty;
var __export = (target, all) => {
  for (var name in all)
    __defProp(target, name, { get: all[name], enumerable: !0 });
};

// pagina/oficina.ts
import * as THREE11 from "three";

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
function read(img) {
  let c = document.createElement("canvas");
  c.width = 48, c.height = 72;
  let g = c.getContext("2d", { willReadFrequently: !0 });
  g.drawImage(img, 0, 0, 48, 72);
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
    let gl = canvas.getContext("webgl2", { premultipliedAlpha: !0, antialias: !0, powerPreference: "low-power" });
    if (!gl) throw new Error("no WebGL2");
    this.gl = gl;
    let p = gl.createProgram();
    for (let [kind, src] of [
      [gl.VERTEX_SHADER, vert],
      [gl.FRAGMENT_SHADER, frag]
    ]) {
      let s = gl.createShader(kind);
      if (gl.shaderSource(s, src), gl.compileShader(s), !gl.getShaderParameter(s, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(s) ?? "shader");
      gl.attachShader(p, s);
    }
    if (gl.bindAttribLocation(p, 0, "q"), gl.linkProgram(p), !gl.getProgramParameter(p, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(p) ?? "program");
    gl.useProgram(p), this.at = Object.fromEntries(names.map((n) => [n, gl.getUniformLocation(p, n)]));
    let pts = [];
    for (let [cols, rows] of grids) {
      this.grids.push([pts.length / 2, cols * rows * 6]);
      for (let y = 0; y < rows; y++)
        for (let x = 0; x < cols; x++) {
          let [a, b, c, d] = [x / cols, (x + 1) / cols, y / rows, (y + 1) / rows];
          pts.push(a, c, b, c, a, d, b, c, b, d, a, d);
        }
    }
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer()), gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(pts), gl.STATIC_DRAW), gl.enableVertexAttribArray(0), gl.vertexAttribPointer(0, 2, gl.FLOAT, !1, 0, 0), gl.enable(gl.BLEND), gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA), gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, !0), gl.clearColor(0, 0, 0, 0);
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
    let gl = this.gl, tex = gl.createTexture();
    return gl.bindTexture(gl.TEXTURE_2D, tex), gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, source), exact || gl.generateMipmap(gl.TEXTURE_2D), gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, exact ? gl.LINEAR : gl.LINEAR_MIPMAP_LINEAR), gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE), gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE), tex;
  }
  async load(src) {
    let img = new Image();
    img.src = src, await img.decode();
    let p = { tex: this.texture(img), ...read(img) };
    return this.extra(img, p), p;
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
    let { gl, at } = this;
    gl.bindTexture(gl.TEXTURE_2D, p.tex);
    let f = piece ?? p;
    gl.uniform4f(at.cut, ...piece?.uv ?? WHOLE), gl.uniform4f(at.box, x, y, w, h), gl.uniform3f(at.fig, f.base, f.top, f.mid), gl.uniform2f(at.res, this.w, this.h), gl.uniform2f(at.sq, b.sx, b.sy), gl.uniform4f(at.body, b.lean, b.breath, b.wind, b.tail), gl.uniform4f(at.more, b.nod, b.wings, b.flame, b.ghost), gl.uniform3f(at.way, b.dir, b.flip ? 1 : 0, b.rot), gl.uniform1f(at.t, t), gl.uniform3f(at.look, b.flash, b.alpha, b.gray), gl.uniform3f(at.tint, ...b.tint);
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
    let t = this.clock - a.at, m = a.move;
    if (t >= m.ms && !m.stay) {
      let end = this.last.get(key);
      return this.acts.delete(key), this.last.delete(key), end && a.nome !== "volta" && (Math.abs(end.sy - 1) > 0.02 || Math.abs(end.dx) > 2) ? (this.acts.set(key, { nome: "volta", move: { ms: 160 }, at: this.clock, from: end }), end) : PARADO;
    }
    let me = this.places.get(key), it = a.to ? this.places.get(a.to) : void 0, h = me?.h ?? 0, dir = me?.dir ?? 1, go = valor(m.go, t), far = me && it ? (it.x - me.x) * dir : 0, way = me && it ? Math.max(0, far - (me.reach && !a.plain ? me.reach * 0.88 : (it.w + me.w) * 0.36)) : h * 0.5, p = {
      dx: dir * (go * way + valor(m.x, t) * h),
      dy: me && it ? go * (it.y - me.y) * 0.8 : 0,
      up: valor(m.up, t) * h,
      sy: valor(m.sy, t, 1),
      lean: valor(m.lean, t),
      flash: valor(m.flash, t),
      alpha: valor(m.alpha, t, 1),
      wind: valor(m.wind, t, 1),
      shake: valor(m.shake, t),
      away: go > 0.05,
      quadro: ((q) => a.plain ? q === "golpe" || q === "fim" ? "gesto" : void 0 : q)(m.pose?.findLast(([at]) => at <= t)?.[1])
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
    return this.marks.some((m) => m.tipo === "clarao" && m.key === key);
  }
  /** The brightest light in the air or just landed, for a scene that is lit by it. */
  glow() {
    for (let f of this.flying) {
      let [a, b] = [this.places.get(f.from), this.places.get(f.to)];
      if (!(f.tipo in LUZ) || !a || !b || this.clock < f.at) continue;
      let k = Math.min(1, (this.clock - f.at) / f.ms), y = a.y + (b.y - a.y) * k;
      return { x: a.x + (b.x - a.x) * k, y: y - a.h * 0.7, foot: { x: a.x + (b.x - a.x) * k, y }, color: LUZ[f.tipo], k: 0.8 };
    }
    let c = this.marks.find((m) => m.tipo === "clarao"), p = c && this.places.get(c.key);
    return c && p ? { x: p.x, y: p.y - p.h * 0.55, foot: p, color: c.color, k: 1.5 * (1 - (this.clock - c.at) / 210) } : null;
  }
  // ---- What isn't a body: arrows, lights, chips ----
  /** `kit` are the small pictures these are drawn with (see `utensilios`). */
  drawRest(m, kit2) {
    let now = this.clock, small = (p, x, y, w, h, rot, alpha, foot, tint = [1, 1, 1]) => {
      let b = { ...RETO, rot, alpha, tint };
      m.draw(p, x - w / 2, y - h / 2, w, h, b, 0, void 0, foot);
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
}, utensilios = (m) => ({
  flecha: m.make(512, 32, (g) => {
    let trail = g.createLinearGradient(0, 0, 300, 0);
    trail.addColorStop(0, "rgba(96,74,58,0)"), trail.addColorStop(1, "rgba(96,74,58,.6)"), g.fillStyle = trail, g.fillRect(0, 13, 320, 6), g.fillStyle = "#5d3a22", g.fillRect(270, 13, 210, 6), g.fillStyle = "#4d5661", g.beginPath(), g.moveTo(511, 16), g.lineTo(474, 5), g.lineTo(482, 16), g.lineTo(474, 27), g.fill(), g.fillStyle = "#efe6d2", g.beginPath(), g.moveTo(262, 4), g.lineTo(312, 4), g.lineTo(326, 16), g.lineTo(312, 28), g.lineTo(262, 28), g.lineTo(276, 16), g.fill();
  }),
  lasca: m.make(32, 32, (g) => {
    g.fillStyle = "#fff", g.beginPath(), g.ellipse(16, 16, 14, 14, 0, 0, 7), g.fill();
  }),
  luz: m.make(128, 128, (g) => {
    let r = g.createRadialGradient(64, 64, 0, 64, 64, 62);
    r.addColorStop(0, "rgba(255,255,255,1)"), r.addColorStop(0.35, "rgba(255,255,255,.55)"), r.addColorStop(1, "rgba(255,255,255,0)"), g.fillStyle = r, g.fillRect(0, 0, 128, 128);
  }),
  corte: m.make(256, 256, (g) => {
    g.fillStyle = "#fff", g.beginPath(), g.arc(100, 128, 118, -1.15, 1.15), g.arc(72, 128, 124, 0.98, -0.98, !0), g.fill();
  })
});

// pagina/bonecos.js
import * as THREE5 from "three";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";

// pagina/corpo.js
import * as THREE from "three";
var V = (a) => new THREE.Vector3(...a), Q = () => new THREE.Quaternion(), rad = Math.PI / 180, clamp = THREE.MathUtils.clamp, Corpo = class {
  constructor(root, bones, HR, HL) {
    root.rotation.set(0, 0, 0), root.position.set(0, 0, 0), root.updateMatrixWorld(!0), Object.assign(this, { root, b: bones, rest: {}, at: {}, grip: { R: HR, L: HL } });
    for (let k in bones)
      this.rest[k] = bones[k].getWorldQuaternion(Q()), this.at[k] = bones[k].getWorldPosition(new THREE.Vector3());
    this.local = Object.fromEntries(Object.entries(bones).map(([k, o]) => [k, [o.position.clone(), o.quaternion.clone()]]));
  }
  rested() {
    for (let k in this.local)
      this.b[k].position.copy(this.local[k][0]), this.b[k].quaternion.copy(this.local[k][1]);
  }
  /** Turns a bone by R from its rest, whatever its parents did. */
  set(k, R) {
    let o = this.b[k];
    o.parent.updateWorldMatrix(!0, !1), o.quaternion.copy(o.parent.getWorldQuaternion(Q()).invert().multiply(this.base).multiply(R).multiply(this.rest[k])), o.updateWorldMatrix(!1, !1);
  }
  turned(k) {
    return this.base.clone().invert().multiply(this.b[k].getWorldQuaternion(Q())).multiply(this.rest[k].clone().invert());
  }
  where(k) {
    return this.b[k].updateWorldMatrix(!0, !1), this.root.worldToLocal(this.b[k].getWorldPosition(new THREE.Vector3()));
  }
  put(P) {
    this.rested(), this.base = this.root.getWorldQuaternion(Q());
    let eul2 = (y, p, r = 0) => Q().setFromEuler(new THREE.Euler(r * rad, y * rad, -p * rad, "YZX")), H = this.b.Hips;
    H.position.copy(H.parent.worldToLocal(this.root.localToWorld(V(P.hp).add(this.at.Hips))));
    let RH = eul2(...P.hr), RC = eul2(P.hr[0] + P.c[0], P.hr[1] + P.c[1], P.hr[2] + P.c[2]), RK = eul2(...P.k);
    if (this.set("Hips", RH), this.set("Spine", RH.clone().slerp(RC, 0.3)), this.set("Spine1", RH.clone().slerp(RC, 0.65)), this.set("Spine2", RC), this.set("Neck", RC.clone().slerp(RK, 0.5)), this.set("Head", RK), this.arms(P, RC), P.duro) return void (this.short = { Left: 0, Right: 0 });
    this.leg("Left", P.lf, P.lu, P.lh, P.go), this.leg("Right", P.rf, P.ru, P.rh, P.go);
  }
  arms(P, RC) {
    this.base = this.root.getWorldQuaternion(Q()), this.arm("Right", V(P.rn), V(P.rd).normalize(), RC, P, "re"), this.arm("Left", V(P.ln), V(P.ld).normalize(), RC, P, "le");
  }
  /** Finds the easiest elbows for a pose and keeps them in it. Between two poses they go from one to the other. */
  settle(P, put = () => this.put(P)) {
    this.finding = P, put(), this.finding = null;
  }
  frame(a, p) {
    let x = a.clone().normalize(), y = p.clone().addScaledVector(x, -p.dot(x)).normalize();
    return Q().setFromRotationMatrix(new THREE.Matrix4().makeBasis(x, y, x.clone().cross(y)));
  }
  /** From one direction and side in the rest pose to another. */
  turn(a0, p0, a1, p1) {
    return this.frame(a1, p1).multiply(this.frame(a0, p0).invert());
  }
  /** Two bones that reach for a place; where the joint between them can go is a circle. */
  circle(A2, T, l1, l2, pole) {
    let d = T.clone().sub(A2), L = clamp(d.length(), Math.abs(l1 - l2) + 0.01, (l1 + l2) * 0.997), n = d.normalize(), c = clamp((l1 * l1 + L * L - l2 * l2) / (2 * l1 * L), -1, 1), side = pole.clone().addScaledVector(n, -pole.dot(n)).normalize();
    return { n, side, end: A2.clone().addScaledVector(n, L), at: (s) => A2.clone().addScaledVector(n, l1 * c).addScaledVector(s, l1 * Math.sqrt(1 - c * c)) };
  }
  arm(s, T, D, RC, P, key) {
    let at = this.at, right = s === "Right", sh = s + "Shoulder", up = s + "Arm", fo = s + "ForeArm", ha = s + "Hand", G = this.grip[s[0]], c0 = at[up].clone().sub(at[sh]).normalize().applyQuaternion(RC), want = T.clone().sub(this.where(sh)).normalize();
    this.set(sh, Q().setFromUnitVectors(c0, c0.clone().lerp(want, 0.2).normalize()).multiply(RC));
    let A2 = this.where(up), l1 = at[fo].distanceTo(at[up]), l2 = at[ha].distanceTo(at[fo]), a0 = at[fo].clone().sub(at[up]), f0 = at[ha].clone().sub(at[fo]), p0 = V([-1, 0, 0]), spine = this.where("Spine1"), pole = V(right ? [-0.6, -0.8, 0.5] : [-0.35, -1, -0.45]).applyQuaternion(Q().setFromAxisAngle(V([0, 1, 0]), Math.atan2(-V([1, 0, 0]).applyQuaternion(RC).z, V([1, 0, 0]).applyQuaternion(RC).x))), k = this.circle(A2, T, l1, l2, pole), rest = (v) => v.clone().applyQuaternion(this.rest[ha]), al = rest(G.along), ac = rest(G.across), hold = right ? rest(G.blade) : null, UP = V(P.lb ?? [0, 1, 0]), with_ = (side) => {
      let mid = k.at(side), f1 = k.end.clone().sub(mid).normalize(), RF = this.turn(f0, p0, f1, side), RN = right ? this.turn(hold, al, D, this.edge(D, f1, P)) : this.turn(al, ac, D, UP), tw = RF.clone().invert().multiply(RN), ax = f0.clone().normalize(), th = 2 * Math.atan2(ax.x * tw.x + ax.y * tw.y + ax.z * tw.z, tw.w);
      return th > Math.PI && (th -= 2 * Math.PI), th < -Math.PI && (th += 2 * Math.PI), { mid, f1, side, RF, RN, th, bend: al.clone().applyQuaternion(RN).angleTo(f1) / rad };
    }, T0 = T.y > A2.y - 0.12 ? null : this.tronco, volta = RC.clone().invert(), eixo = this.where("Spine2"), fura = (p) => {
      let v = p.clone().sub(eixo).applyQuaternion(volta);
      if (!T0 || v.y > T0.alto || v.y < -T0.baixo) return 0;
      let r = Math.hypot((v.x - T0.x) / T0.rx, v.z / T0.rz);
      return r < 1 ? (1 - r) * Math.min(T0.rx, T0.rz) : 0;
    }, dentro = (o) => Math.max(fura(o.mid), fura(A2.clone().lerp(o.mid, 0.62)), fura(o.mid.clone().lerp(k.end, 0.4)) * 0.8), swung = (a) => with_(k.side.clone().applyAxisAngle(k.n, a * rad));
    if (this.finding) {
      let low = 1e9, tenta = (a) => {
        let o = swung(a), near = Math.hypot(o.mid.x - spine.x, o.mid.z - spine.z), over = (v, l, w) => (Math.max(0, v - l) / w) ** 2, cost = (a / 60) ** 2 + over(o.bend, 30, 18) + over(Math.abs(o.th) / rad, 50, 30) + over(0.21, near, 0.05) + over(dentro(o), 4e-3, 0.018) + over(o.mid.y - Math.max(A2.y, T.y), 0.01, 0.025);
        cost < low && (low = cost, this.finding[key] = a);
      };
      for (let a = T0 ? -84 : -63; a <= (T0 ? 84 : 63); a += 7) tenta(a);
      let c = this.finding[key];
      for (let a = c - 6; a <= c + 6; a++) a !== c && tenta(a);
    }
    let best = swung(this.finding ? this.finding[key] : P[key]);
    this.finding && ((this.preso ??= {})[s] = dentro(best)), this.finding && right && !P.ed?.said && (this.finding.ed = this.edge(D, best.f1, P).toArray()), this.set(up, this.turn(a0, p0, best.mid.clone().sub(A2), best.side)), this.set(fo, best.RF.multiply(Q().setFromAxisAngle(f0.clone().normalize(), best.th * 0.5))), this.set(ha, best.RN);
  }
  /** Opens a hand that was modeled as a fist. aberta: from 0 to 1 for all the fingers, or [index, the others, thumb]. leque: how far apart
   *  the fingers stand, in degrees. palma: how much they still bend toward the palm. */
  abre(s, aberta, { leque = 9, palma = 10 } = {}) {
    let G = this.grip[s[0]], ha = s + "Hand", rest = (v) => v.clone().applyQuaternion(this.rest[ha]), RN = this.turned(ha), al = rest(G.along), ac = rest(G.across), pa = al.clone().cross(ac).multiplyScalar(s === "Right" ? -1 : 1), [i_, o_, t_] = Array.isArray(aberta) ? aberta : [aberta, aberta, aberta];
    for (let [n, k, lado] of [["Index", i_, 1.5], ["Middle", o_, 0.5], ["Ring", o_, -0.5], ["Pinky", o_, -1.5], ["Thumb", t_, 0]]) {
      if (!k || !this.b[ha + n + 1]) continue;
      let reto = n === "Thumb" ? al.clone().multiplyScalar(0.62).addScaledVector(ac, 0.75).addScaledVector(pa, 0.2).normalize() : al.clone().applyAxisAngle(pa, 0).addScaledVector(ac, Math.tan(lado * leque * rad)).normalize();
      for (let j = 1; j < 4; j++) {
        let [a, b] = [this.at[ha + n + j], this.at[ha + n + (j + 1)]];
        if (!a || !b) break;
        let alvo = reto.clone().addScaledVector(pa, Math.tan(palma * (j - 1) * rad * (n === "Thumb" ? 0.4 : 1))).normalize();
        this.set(ha + n + j, RN.clone().multiply(Q().slerp(Q().setFromUnitVectors(b.clone().sub(a).normalize(), alvo), k)));
      }
      this.b[ha + n + 4] && this.b[ha + n + 4].quaternion.copy(this.local[ha + n + 4][1]);
    }
  }
  /** Where the edge looks: with the forearm when a mark says nothing else. Marks keep it (ed), and between two of them it goes from one to the other. */
  edge(D, f1, P) {
    let e = P.ed && (!this.finding || P.ed.said) ? V(P.ed) : f1.clone();
    return e.addScaledVector(D, -e.dot(D)).normalize();
  }
  leg(s, F, lift, heel, go) {
    let at = this.at, up = s + "UpLeg", lo = s + "Leg", fo = s + "Foot", to = s + "ToeBase", yaw = Q().setFromAxisAngle(V([0, 1, 0]), F[2] * rad), RF = yaw.clone().multiply(Q().setFromAxisAngle(V([0, 0, 1]), -heel * rad)), ball = V([at[to].x, 0.02, at[to].z]), mid = V([(at[fo].x + at[to].x) / 2, 0, (at[fo].z + at[to].z) / 2]), place = V([F[0] - go, 0, F[1]]), T = at[fo].clone().sub(ball).applyQuaternion(RF).add(ball.clone().sub(mid).applyQuaternion(yaw)).add(place);
    T.y += lift;
    let A2 = this.where(up), l1 = at[lo].distanceTo(at[up]), l2 = at[fo].distanceTo(at[lo]), pole = V([1, 0.05, 0]).applyQuaternion(yaw), k = this.circle(A2, T, l1, l2, pole), p0 = V([1, 0, 0]), knee = k.at(k.side);
    (this.short ??= {})[s] = Math.max(0, T.distanceTo(k.end)), this.set(up, this.turn(at[lo].clone().sub(at[up]), p0, knee.clone().sub(A2), k.side)), this.set(lo, this.turn(at[fo].clone().sub(at[lo]), p0, k.end.clone().sub(knee), k.side)), this.set(fo, RF), heel && this.set(to, yaw);
  }
};

// pagina/chaves.js
var CHAVES = {
  pronto: { face: 1, hp: [0, -0.075, 0], hr: [-52, 7, 0], c: [-6, 9, 0], k: [-48, 10, -3], rn: [-0.3, 0.82, 0.4], rd: [0.92, -0.1, 0.34], ln: [0.3, 1.17, 0.24], ld: [0.6, 0.04, 0.8], lf: [0.35, -0.1, -22], rf: [-0.3, 0.14, -78] },
  arma: { face: 2, hp: [-0.1, -0.12, 0.02], hr: [-60, -3, 5], c: [-12, -5, 4], k: [-58, 3, 8], rn: [-0.46, 1.56, 0.12], rd: [0.8, 0.56, 0.1], ln: [0.35, 1.13, 0.2], ld: [0.62, 0.05, 0.78], lf: [0.46, 0.12, -34], rf: [-0.34, -0.08, -74] },
  golpe: { face: 2, hp: [0.14, -0.15, 0], hr: [-38, 14, -4], c: [4, 16, -2], k: [-38, 0, -7], rn: [0.62, 0.92, 0.3], rd: [0.97, 0.1, 0.08], ln: [0.5, 1.1, -0.2], ld: [0.88, 0.04, -0.47], lf: [0.5, 0.1, -12], rf: [-0.56, -0.08, -58], rh: 30 },
  fim: { face: 1, hp: [0.03, -0.09, 0], hr: [-46, 8, -2], c: [8, 11, 2], k: [-46, 13, 3], rn: [0.33, 0.84, 0.42], rd: [0.95, -0.2, 0.18], ln: [0.36, 1.2, 0.08], ld: [0.84, 0.05, 0.54], lf: [0.36, -0.08, -18], rf: [-0.33, 0.14, -76] },
  defende: { face: 1, hp: [-0.03, -0.25, 0.02], hr: [-52, 14, 0], c: [-4, 17, 0], k: [-62, 10, 5], rn: [-0.44, 1.12, 0.2], rd: [0.02, 0.98, 0.12], ln: [0.29, 1.06, 0.42], ld: [0.4, 0.06, 0.91], lf: [0.38, -0.1, -30], rf: [-0.36, 0.14, -84] },
  gesto: { face: 2, hp: [0, -0.02, 0], hr: [-60, -3, 3], c: [-6, -6, -4], k: [-64, -10, -4], rn: [-0.28, 1.79, 0.16], rd: [0.84, 0.54, 0.02], ln: [0.42, 1.02, -0.06], ld: [0.88, -0.1, -0.46], lf: [0.2, -0.08, -30], rf: [-0.18, 0.12, -84] },
  apanha: { face: 3, hp: [-0.15, -0.08, 0.02], hr: [-54, -14, 9], c: [-6, -16, 8], k: [-58, -20, 17], rn: [-0.46, 0.96, 0.36], rd: [0.84, 0.5, 0.2], ln: [0.25, 1.32, 0.06], ld: [0.8, 0.3, 0.52], lf: [0.5, 0.1, -22], rf: [-0.3, -0.04, -76], lu: 0.24, lh: -30 },
  vence: { face: 4, hp: [0.03, -0.012, 0], hr: [-68, 0, 5], c: [-2, 0, -7], k: [-78, 3, 6], rn: [-0.33, 1.33, 0.1], rd: [0.9, 0.24, -0.34], ln: [0.31, 0.9, 0.12], ld: [0.62, 0.03, 0.78], lf: [0.15, 0.02, -40], rf: [-0.12, 0.06, -92] }
}, CAJADO = {
  pronto: { face: 1, hp: [-0.02, -0.06, 0], hr: [-50, 5, 0], c: [-8, 6, 0], k: [-48, 8, -4], rn: [-0.15, 0.96, 0.36], rd: [0.68, 0.73, 0.06], rs: 0.96, ls: 0.46, ld: [0.2, 0.1, 0.9], lf: [0.27, -0.1, -22], rf: [-0.25, 0.14, -78] },
  arma: { face: 1, hp: [-0.12, -0.12, 0.02], hr: [-62, -4, 5], c: [-10, -7, 4], k: [-56, 2, 8], rn: [-0.4, 1.27, 0.3], rd: [-0.36, 0.92, 0.08], rs: 0.86, ls: -0.34, ld: [-0.6, -0.4, 0.6], lf: [0.42, 0.12, -30], rf: [-0.34, -0.06, -74] },
  golpe: { face: 2, hp: [0.12, -0.15, 0], hr: [-40, 12, -4], c: [2, 14, -2], k: [-38, -2, -7], rn: [0.26, 1.12, 0.32], rd: [0.96, 0.24, -0.06], rs: 0.98, ls: 0.36, ld: [0.3, -0.2, 0.9], lf: [0.46, 0.1, -12], rf: [-0.52, -0.08, -58], rh: 30 },
  fim: { face: 1, hp: [0.03, -0.09, 0], hr: [-46, 7, -2], c: [6, 10, 2], k: [-46, 10, 3], rn: [0.08, 0.9, 0.4], rd: [0.9, 0.42, 0.06], rs: 0.98, ls: 0.34, ld: [0.6, -0.2, 0.75], lf: [0.32, -0.08, -18], rf: [-0.29, 0.14, -76] },
  defende: { face: 1, hp: [-0.05, -0.22, 0.02], hr: [-52, 10, 0], c: [-4, 13, 0], k: [-58, 8, 5], rn: [0.2, 0.8, 0.4], rd: [0.14, 0.98, 0.02], rs: 0.84, ls: 0.42, ld: [0.5, 0, 0.85], lf: [0.34, -0.1, -30], rf: [-0.33, 0.14, -84] },
  gesto: { face: 2, hp: [0, -0.02, 0], hr: [-60, -3, 3], c: [-6, -6, -4], k: [-60, -10, -4], rn: [-0.34, 1.5, 0.24], rd: [0.1, 0.99, 0.02], rs: 0.72, ln: [0.2, 1.2, 0.2], ld: [-0.6, 0.35, 0.5], lb: [0.3, 0.9, 0.2], lf: [0.17, -0.08, -30], rf: [-0.15, 0.12, -84] },
  apanha: { face: 3, hp: [-0.15, -0.08, 0.02], hr: [-54, -14, 9], c: [-6, -16, 8], k: [-58, -20, 17], rn: [-0.44, 1.04, 0.34], rd: [-0.52, 0.85, 0.08], rs: 0.86, ln: [0.28, 1.3, 0.1], ld: [0.8, 0.3, 0.4], lf: [0.46, 0.1, -22], rf: [-0.28, -0.04, -76], lu: 0.22, lh: -30 },
  vence: { face: 4, hp: [0.03, -0.012, 0], hr: [-68, 0, 5], c: [-2, 0, -7], k: [-76, 2, 6], rn: [-0.32, 1.12, 0.26], rd: [0.03, 1, 0], rs: 0.52, ln: [0.29, 0.97, 0], ld: [-0.75, -0.25, 0.35], lb: [0.2, 0.5, 0.8], lf: [0.13, 0.02, -40], rf: [-0.11, 0.06, -92] }
}, PESADA = {
  pronto: { face: 1, hp: [-0.02, -0.09, 0], hr: [-50, 6, 0], c: [-8, 8, 0], k: [-48, 9, -4], rn: [-0.06, 0.98, 0.4], rd: [0.7, 0.7, 0.12], ls: -0.2, ld: [0.7, -0.3, 0.5], lf: [0.32, -0.1, -22], rf: [-0.3, 0.14, -78] },
  arma: { face: 1, hp: [-0.12, -0.12, 0.02], hr: [-52, -4, 5], c: [2, -8, 5], k: [-50, 2, 8], rn: [-0.6, 1.24, 0.5], rd: [-0.7, 0.71, 0], ls: -0.24, ld: [0.4, 0.5, 0.75], lf: [0.46, 0.12, -30], rf: [-0.36, -0.06, -74] },
  golpe: { face: 2, hp: [0.15, -0.2, 0], hr: [-36, 16, -5], c: [6, 20, -3], k: [-36, 2, -7], rn: [0.62, 0.94, 0.36], rd: [0.98, -0.02, 0.1], ls: -0.2, ld: [0.7, -0.5, 0.4], lf: [0.52, 0.1, -12], rf: [-0.56, -0.08, -58], rh: 30 },
  fim: { face: 1, hp: [0.05, -0.16, 0], hr: [-42, 14, -3], c: [8, 18, 2], k: [-44, 12, 3], rn: [0.3, 0.76, 0.42], rd: [0.82, -0.52, 0.2], ls: -0.2, ld: [0.6, -0.6, 0.5], lf: [0.42, -0.02, -18], rf: [-0.4, 0.1, -72] },
  defende: { face: 1, hp: [-0.06, -0.22, 0.02], hr: [-52, 10, 0], c: [-4, 12, 0], k: [-58, 8, 5], rn: [0.2, 0.96, 0.44], rd: [0.16, 0.98, 0.1], ls: -0.2, ld: [0.8, -0.1, 0.55], lf: [0.36, -0.1, -30], rf: [-0.35, 0.14, -84] },
  gesto: { face: 2, hp: [0, -0.02, 0], hr: [-60, -3, 3], c: [-6, -6, -4], k: [-62, -10, -4], rn: [-0.34, 1.5, 0.3], rd: [0.16, 0.98, 0.06], ln: [0.32, 1, 0.18], ld: [0.4, -0.7, 0.5], lb: [0.4, 0.5, 0.7], lf: [0.2, -0.08, -30], rf: [-0.18, 0.12, -84] },
  apanha: { face: 3, hp: [-0.15, -0.08, 0.02], hr: [-54, -14, 9], c: [-6, -16, 8], k: [-58, -20, 17], rn: [-0.52, 0.98, 0.42], rd: [-0.82, 0.55, 0.14], ln: [0.28, 1.3, 0.1], ld: [0.8, 0.3, 0.4], lf: [0.5, 0.1, -22], rf: [-0.3, -0.04, -76], lu: 0.22, lh: -30 },
  vence: { face: 4, hp: [0.03, -0.012, 0], hr: [-68, 0, 5], c: [-2, 0, -7], k: [-76, 2, 6], rn: [-0.36, 1.12, 0.3], rd: [-0.62, 0.72, -0.3], ln: [0.29, 0.97, 0], ld: [-0.75, -0.25, 0.35], lb: [0.2, 0.5, 0.8], lf: [0.15, 0.02, -40], rf: [-0.12, 0.06, -92] }
}, LANCA = {
  pronto: { ...CAJADO.pronto, rn: [-0.26, 0.92, 0.36], rd: [0.94, 0.3, 0.12], rs: 0.9, ls: 0.4, ld: [0.4, 0.2, 0.85] },
  arma: { ...CAJADO.arma, hr: [-66, -2, 3], c: [-14, -2, 3], rn: [-0.52, 1.02, 0.3], rd: [0.98, 0.14, 0.12], rs: 0.9, ls: 0.4, ld: [0.4, 0.2, 0.85] },
  golpe: { ...CAJADO.golpe, hp: [0.18, -0.2, 0], hr: [-38, 14, -4], rn: [0.12, 1, 0.34], rd: [0.99, 0.06, 0.02], rs: 0.72, ls: 0.46, ld: [0.4, -0.1, 0.9], lf: [0.54, 0.1, -12], rf: [-0.58, -0.08, -58] },
  fim: { ...CAJADO.fim, rn: [-0.08, 0.9, 0.4], rd: [0.98, -0.12, 0.08], rs: 0.9, ls: 0.27 },
  defende: { ...CAJADO.defende, rn: [0.14, 0.78, 0.42], rd: [0.42, 0.9, 0.05], rs: 0.9, ls: 0.42 },
  gesto: { ...CAJADO.gesto, rs: 0.9 },
  apanha: { ...CAJADO.apanha, rs: 0.9 },
  vence: { ...CAJADO.vence, rs: 0.62 }
}, ARCO = {
  pronto: { face: 1, hp: [-0.02, -0.07, 0], hr: [-56, 5, 0], c: [-8, 6, 0], k: [-46, 9, -4], ln: [0.4, 0.98, 0.3], ld: [0.94, -0.3, 0.1], lb: [0.3, 0.95, 0.06], rn: [0.1, 0.98, 0.36], rd: [0.2, 0.95, 0.2], mede: 0.15, puxa: 0, lf: [0.3, -0.1, -22], rf: [-0.27, 0.14, -80] },
  arma: { face: 2, hp: [-0.06, -0.07, 0.02], hr: [-74, -2, 2], c: [-10, -3, 2], k: [-42, 2, 2], ln: [0.6, 1.34, 0.18], ld: [1, 0.04, 0], lb: [0.02, 1, 0.04], rn: [-0.3, 1.38, 0.44], rd: [-0.1, 0.98, 0.2], puxa: 1, lf: [0.38, 0.06, -34], rf: [-0.34, 0, -84] },
  golpe: { face: 2, hp: [-0.02, -0.07, 0.02], hr: [-76, 0, 1], c: [-10, -2, 2], k: [-40, 4, 0], ln: [0.64, 1.34, 0.16], ld: [1, -0.02, 0], lb: [0.12, 0.99, 0.04], rn: [-0.5, 1.36, 0.42], rd: [-0.4, 0.88, 0.2], puxa: 0, lf: [0.4, 0.06, -34], rf: [-0.36, 0, -84] },
  fim: { face: 1, hp: [0, -0.07, 0.01], hr: [-66, 3, 0], c: [-8, 3, 0], k: [-44, 8, -2], ln: [0.52, 1.1, 0.24], ld: [0.98, -0.18, 0.05], lb: [0.24, 0.96, 0.05], rn: [-0.24, 1, 0.42], rd: [0.1, 0.96, 0.2], puxa: 0, lf: [0.34, -0.02, -28], rf: [-0.31, 0.08, -82] },
  defende: { face: 1, hp: [-0.08, -0.25, 0.02], hr: [-54, 12, 0], c: [-6, 14, 0], k: [-60, 8, 5], ln: [0.46, 0.98, 0.36], ld: [0.9, 0.1, 0.4], lb: [-0.12, 0.98, 0.1], rn: [-0.24, 0.84, 0.44], rd: [0.4, 0.85, 0.2], puxa: 0, lf: [0.36, -0.1, -30], rf: [-0.36, 0.14, -84] },
  gesto: { face: 2, hp: [0, -0.02, 0], hr: [-62, -3, 3], c: [-6, -6, -4], k: [-62, -10, -4], ln: [0.42, 1.52, 0.16], ld: [0.8, 0.5, 0.2], lb: [-0.45, 0.88, 0.1], rn: [-0.3, 0.98, 0.3], rd: [0.3, 0.7, 0.6], puxa: 0, lf: [0.2, -0.08, -30], rf: [-0.18, 0.12, -84] },
  apanha: { face: 3, hp: [-0.15, -0.08, 0.02], hr: [-54, -14, 9], c: [-6, -16, 8], k: [-58, -20, 17], ln: [0.38, 1.16, 0.3], ld: [0.8, 0.4, 0.3], lb: [-0.4, 0.9, 0.1], rn: [-0.46, 1.06, 0.36], rd: [0.3, 0.9, 0.2], puxa: 0, lf: [0.48, 0.1, -22], rf: [-0.3, -0.04, -76], lu: 0.22, lh: -30 },
  vence: { face: 4, hp: [0.03, -0.012, 0], hr: [-68, 0, 5], c: [-2, 0, -7], k: [-76, 2, 6], ln: [0.36, 0.92, 0.2], ld: [0.9, -0.3, 0.3], lb: [0.2, 0.97, 0.1], rn: [-0.27, 0.98, 0.18], rd: [0.7, 0.3, 0.55], puxa: 0, lf: [0.14, 0.02, -40], rf: [-0.11, 0.06, -92] }
}, BESTA = {
  pronto: { ...CAJADO.pronto, hr: [-54, 5, 0], rn: [-0.1, 0.96, 0.4], rd: [0.93, 0.26, 0.1], ls: 0.24, ld: [0.3, 0.3, 0.85] },
  arma: { ...CAJADO.arma, hp: [-0.07, -0.1, 0.02], hr: [-64, 0, 2], c: [-10, 0, 2], k: [-42, 5, 2], rn: [0.06, 1.36, 0.44], rd: [1, -0.02, 0.02], ls: 0.24, ld: [0.3, 0.3, 0.85] },
  golpe: { ...CAJADO.arma, face: 2, hp: [-0.19, -0.12, 0.02], hr: [-68, -13, 5], c: [-12, -12, 5], k: [-46, -6, 8], rn: [-0.08, 1.42, 0.44], rd: [0.83, 0.55, 0.03], lf: [0.5, 0.12, -30], rf: [-0.42, -0.06, -74], ls: 0.24, ld: [0.3, 0.3, 0.85] },
  fim: { ...CAJADO.fim, hp: [-0.02, -0.09, 0], hr: [-54, 6, 0], c: [-6, 6, 1], rn: [-0.04, 1, 0.42], rd: [0.96, 0.02, 0.08], ls: 0.24, ld: [0.3, 0.3, 0.85] },
  defende: { ...CAJADO.defende, rn: [0.12, 0.9, 0.46], rd: [0.6, 0.78, 0.1], ls: 0.24, ld: [0.4, 0.1, 0.85] },
  gesto: { ...CAJADO.gesto, rn: [-0.4, 1.4, 0.28], rd: [-0.1, 0.99, 0.06] },
  apanha: { ...CAJADO.apanha, rn: [-0.54, 0.96, 0.42], rd: [-0.86, 0.48, 0.16] },
  vence: { ...CAJADO.vence, rn: [-0.34, 1.1, 0.3], rd: [-0.42, 0.88, -0.16] }
}, TOQUE = {
  pronto: { face: 1, hp: [0, -0.06, 0], hr: [-52, 5, 0], c: [-6, 6, 0], k: [-48, 9, -3], rn: [0.08, 1.02, 0.44], rd: [0.3, -0.95, 0.06], ln: [0.3, 1, 0.16], ld: [0.7, -0.4, 0.5], lb: [0.4, 0.8, 0.3], lf: [0.3, -0.1, -22], rf: [-0.27, 0.14, -78] },
  arma: { face: 2, hp: [-0.08, -0.08, 0.02], hr: [-60, -3, 4], c: [-10, -6, 4], k: [-54, 0, 6], rn: [-0.42, 1.44, 0.32], rd: [-0.42, 0.9, 0.06], ln: [0.42, 1.2, 0.1], ld: [0.9, 0.2, 0.3], lb: [0.1, 0.9, 0.3], lf: [0.38, 0.08, -30], rf: [-0.33, -0.04, -76] },
  golpe: { face: 2, hp: [0.1, -0.12, 0], hr: [-42, 10, -3], c: [2, 12, -2], k: [-40, 0, -5], rn: [0.56, 1.2, 0.3], rd: [0.94, 0.34, 0.04], ln: [-0.1, 0.96, 0.02], ld: [-0.2, -0.8, 0.4], lb: [0.6, 0.4, 0.6], lf: [0.44, 0.1, -14], rf: [-0.46, -0.06, -62], rh: 22 },
  fim: { face: 1, hp: [0.03, -0.08, 0], hr: [-46, 7, -2], c: [4, 9, 1], k: [-46, 9, 2], rn: [0.36, 0.98, 0.42], rd: [0.62, -0.78, 0.06], ln: [0.12, 0.98, 0.08], ld: [0.3, -0.6, 0.6], lb: [0.5, 0.6, 0.4], lf: [0.34, -0.06, -18], rf: [-0.31, 0.12, -76] },
  defende: { face: 1, hp: [-0.05, -0.22, 0.02], hr: [-52, 12, 0], c: [-4, 14, 0], k: [-60, 9, 5], rn: [0.2, 1.18, 0.46], rd: [0.18, 0.97, 0.06], ln: [0.42, 1.14, 0.2], ld: [0.8, 0.5, 0.2], lb: [-0.2, 0.9, 0.3], lf: [0.36, -0.1, -30], rf: [-0.35, 0.14, -84] },
  gesto: { face: 2, hp: [0, -0.02, 0], hr: [-60, -3, 3], c: [-6, -6, -4], k: [-62, -10, -4], rn: [-0.42, 1.56, 0.26], rd: [-0.14, 0.98, 0.04], ln: [0.3, 1, 0.16], ld: [0.3, -0.7, 0.5], lb: [0.4, 0.6, 0.5], lf: [0.19, -0.08, -30], rf: [-0.17, 0.12, -84] },
  apanha: { face: 3, hp: [-0.15, -0.08, 0.02], hr: [-54, -14, 9], c: [-6, -16, 8], k: [-58, -20, 17], rn: [-0.5, 1, 0.4], rd: [-0.7, -0.68, 0.1], ln: [0.28, 1.3, 0.1], ld: [0.8, 0.3, 0.4], lb: [0.2, 0.9, 0.3], lf: [0.48, 0.1, -22], rf: [-0.3, -0.04, -76], lu: 0.22, lh: -30 },
  vence: { face: 4, hp: [0.03, -0.012, 0], hr: [-68, 0, 5], c: [-2, 0, -7], k: [-76, 2, 6], rn: [-0.4, 1.3, 0.3], rd: [-0.32, 0.94, 0.06], ln: [0.29, 0.97, 0], ld: [-0.75, -0.25, 0.35], lb: [0.2, 0.5, 0.8], lf: [0.13, 0.02, -40], rf: [-0.11, 0.06, -92] }
}, LIVRO = {
  pronto: { ...TOQUE.pronto, ln: [0.36, 1.06, 0.34], ld: [0.8, 0.1, 0.5], lb: [0, 0.9, 0.4], rn: [-0.04, 1.02, 0.46], rd: [0.2, 0.96, 0.1] },
  arma: { ...TOQUE.arma, ln: [0.4, 1.14, 0.3], ld: [0.8, 0.2, 0.5], lb: [0, 0.9, 0.4], rn: [-0.4, 1.4, 0.34], rd: [-0.1, 0.99, 0.06], brilha: 1 },
  golpe: { ...TOQUE.golpe, ln: [0.16, 1.02, 0.2], ld: [0.8, 0.1, 0.5], lb: [0, 0.9, 0.4], rn: [0.62, 1.24, 0.28], rd: [0.5, 0.86, 0.04], brilha: 1 },
  fim: { ...TOQUE.fim, ln: [0.3, 1.04, 0.3], ld: [0.8, 0.1, 0.5], lb: [0, 0.9, 0.4], rn: [0.2, 1, 0.46], rd: [0.3, 0.94, 0.1] },
  defende: { ...TOQUE.defende, ln: [0.42, 1.12, 0.32], ld: [0.8, 0.2, 0.5], lb: [0, 0.9, 0.4], rn: [0.08, 1.16, 0.48], rd: [0.1, 0.98, 0.1], brilha: 1 },
  gesto: { ...TOQUE.gesto, ln: [0.38, 1.06, 0.3], ld: [0.8, 0.1, 0.5], lb: [0, 0.9, 0.4], brilha: 1 },
  apanha: { ...TOQUE.apanha, ln: [0.4, 1.2, 0.26], ld: [0.8, 0.3, 0.4], lb: [0, 0.9, 0.4], rd: [-0.3, 0.9, 0.1] },
  vence: { ...TOQUE.vence, ln: [0.33, 0.98, 0.26], ld: [0.8, 0, 0.5], lb: [0, 0.9, 0.4], brilha: 1 }
}, ALAUDE = {
  pronto: { ...CAJADO.pronto, hr: [-60, 4, 0], c: [-8, 5, 0], rn: [-0.06, 0.98, 0.44], rd: [0.84, 0.52, 0.08], ls: 0.46, ld: [0.2, 0.3, 0.9] },
  arma: { ...CAJADO.arma, hr: [-66, -4, 4], c: [-8, -5, 4], rn: [-0.18, 1.02, 0.46], rd: [0.7, 0.7, 0.08], ls: 0.46, ld: [0.2, 0.3, 0.9] },
  golpe: { ...CAJADO.golpe, hp: [0.06, -0.12, 0], hr: [-52, 8, -3], c: [-2, 10, -2], rn: [0.04, 0.98, 0.46], rd: [0.95, 0.3, 0.06], ls: 0.46, ld: [0.2, 0.3, 0.9] },
  fim: { ...CAJADO.fim, hr: [-58, 5, -1], rn: [-0.04, 0.96, 0.45], rd: [0.86, 0.5, 0.08], ls: 0.46, ld: [0.2, 0.3, 0.9] },
  defende: { ...CAJADO.defende, rn: [-0.02, 0.9, 0.46], rd: [0.6, 0.8, 0.06], ls: 0.46, ld: [0.2, 0.3, 0.9] },
  gesto: { ...CAJADO.gesto, hr: [-66, -4, 3], rn: [-0.14, 1.1, 0.46], rd: [0.66, 0.75, 0.06], ls: 0.46, ln: void 0, lb: void 0, ld: [0.2, 0.3, 0.9] },
  apanha: { ...CAJADO.apanha, rn: [-0.36, 0.98, 0.42], rd: [0.2, 0.97, 0.1] },
  vence: { ...CAJADO.vence, hr: [-70, 0, 4], rn: [-0.12, 1, 0.44], rd: [0.8, 0.58, 0.06], ls: 0.46, ln: void 0, lb: void 0, ld: [0.2, 0.3, 0.9] }
}, CAIDO = { face: 3, deita: 88, hp: [0, 0, 0], hr: [-24, -4, 0], c: [-6, -6, 3], k: [-44, -10, 4], rn: [-0.14, 1.06, 0.72], rd: [0, -0.96, 0.28], ln: [-0.08, 1.3, -0.46], ld: [0.1, 0.5, -0.85], lb: [0.2, 0.8, 0.3], lf: [0.02, -0.1, -8], rf: [0.02, 0.16, -34], lu: 0.38, lh: 74 }, PUNHOS = {
  pronto: { face: 1, hp: [0, -0.08, 0], hr: [-46, 8, 0], c: [-6, 10, 0], k: [-40, 6, -3], rn: [0.06, 0.96, 0.46], rd: [0.2, 0.95, -0.1], ln: [0.36, 1.06, 0.12], ld: [0.8, 0.3, 0.2], lb: [-0.2, 0.95, 0.1], lf: [0.3, -0.12, -22], rf: [-0.28, 0.16, -70] },
  arma: { face: 2, hp: [-0.1, -0.1, 0.02], hr: [-58, -6, 5], c: [-12, -10, 5], k: [-46, -4, 6], rn: [-0.36, 1.62, 0.36], rd: [-0.5, 0.8, -0.1], ln: [0.42, 1.26, 0.1], ld: [0.85, 0.4, 0.1], lb: [-0.3, 0.9, 0.1], lf: [0.42, 0.08, -30], rf: [-0.34, -0.06, -72] },
  golpe: { face: 2, hp: [0.16, -0.18, 0], hr: [-26, 18, -4], c: [10, 20, -2], k: [-26, 0, -6], rn: [0.72, 1.02, 0.2], rd: [0.2, 0.95, -0.2], ln: [0.1, 0.96, -0.2], ld: [0.3, -0.8, 0.3], lb: [0.8, 0.3, 0.2], lf: [0.5, 0.08, -12], rf: [-0.54, -0.04, -56], rh: 28 },
  fim: { face: 1, hp: [0.06, -0.14, 0], hr: [-40, 14, -2], c: [2, 16, 1], k: [-38, 8, 2], rn: [0.44, 0.7, 0.34], rd: [0.6, 0.7, -0.2], ln: [0.24, 0.96, 0], ld: [0.7, -0.2, 0.3], lb: [0.2, 0.9, 0.1], lf: [0.38, -0.06, -18], rf: [-0.36, 0.12, -70] },
  defende: { face: 1, hp: [-0.05, -0.2, 0.02], hr: [-44, 14, 0], c: [-2, 16, 0], k: [-46, 14, 4], rn: [0.24, 1.3, 0.32], rd: [-0.6, 0.6, -0.4], ln: [0.32, 1.24, 0.08], ld: [0.1, 0.95, 0.3], lb: [-0.9, 0.2, 0.2], lf: [0.36, -0.12, -28], rf: [-0.34, 0.16, -76] },
  gesto: { face: 2, hp: [0, -0.04, 0], hr: [-46, -6, 2], c: [-4, -10, -2], k: [-44, -14, -3], rn: [-0.2, 1.72, 0.56], rd: [-0.4, 0.7, -0.4], ln: [-0.12, 1.74, -0.46], ld: [0.1, 0.9, -0.3], lb: [-0.7, 0.1, 0.3], lf: [0.22, -0.14, -24], rf: [-0.2, 0.18, -70] },
  apanha: { face: 3, hp: [-0.15, -0.08, 0.02], hr: [-50, -14, 9], c: [-6, -16, 8], k: [-52, -18, 14], rn: [-0.4, 1.06, 0.5], rd: [0.2, 0.9, 0.2], ln: [0.3, 1.34, 0.02], ld: [0.8, 0.4, 0.2], lb: [-0.3, 0.9, 0.1], lf: [0.48, 0.08, -22], rf: [-0.3, -0.02, -74], lu: 0.22, lh: -28 },
  vence: { face: 4, hp: [0, -0.02, 0], hr: [-54, 2, 0], c: [-4, 2, 0], k: [-50, -2, 3], rn: [0.02, 0.84, 0.44], rd: [0.5, 0.8, 0], ln: [0.06, 0.84, -0.3], ld: [0.3, -0.9, 0.2], lb: [0.9, 0.2, 0.2], lf: [0.14, -0.1, -30], rf: [-0.12, 0.14, -74] }
}, GESTOS = {
  pronto: { face: 1, hp: [0, -0.03, 0], hr: [-50, 3, 0], c: [-6, 4, 0], k: [-44, 6, -3], rn: [0.1, 0.92, 0.46], rd: [0.3, 0.9, 0.2], ln: [0.22, 0.98, 0.16], ld: [0.8, -0.2, 0.4], lb: [0.2, 0.9, 0.2], lf: [0.2, -0.08, -24], rf: [-0.18, 0.12, -78] },
  arma: { face: 2, hp: [-0.06, -0.03, 0.02], hr: [-58, -5, 3], c: [-8, -8, 3], k: [-46, -4, 5], rn: [-0.44, 1.56, 0.4], rd: [-0.5, 0.8, 0], ln: [0.42, 1.44, 0], ld: [0.7, 0.7, 0.1], lb: [-0.4, 0.9, 0.1], lf: [0.28, 0.06, -30], rf: [-0.26, -0.02, -76] },
  golpe: { face: 2, hp: [0.1, -0.08, 0], hr: [-34, 10, -3], c: [4, 12, -2], k: [-32, 0, -5], rn: [0.74, 1.2, 0.26], rd: [0.1, 0.95, 0.2], ln: [0.68, 1.42, -0.12], ld: [0.95, 0.2, 0], lb: [0, 0.95, 0.2], lf: [0.38, 0.06, -14], rf: [-0.4, -0.04, -62], rh: 20 },
  fim: { face: 1, hp: [0.03, -0.05, 0], hr: [-44, 6, -2], c: [0, 8, 1], k: [-42, 6, 2], rn: [0.42, 0.96, 0.36], rd: [0.4, 0.8, 0.2], ln: [0.2, 0.96, 0.04], ld: [0.8, -0.3, 0.2], lb: [0.3, 0.9, 0.2], lf: [0.28, -0.04, -18], rf: [-0.26, 0.1, -76] },
  defende: { face: 1, hp: [-0.04, -0.1, 0.02], hr: [-48, 8, 0], c: [-2, 10, 0], k: [-50, 10, 5], rn: [0.3, 1.22, 0.36], rd: [-0.7, 0.6, 0], ln: [0.36, 1.12, 0.1], ld: [0.1, 0.95, 0.4], lb: [-0.9, 0.1, 0.3], lf: [0.26, -0.08, -28], rf: [-0.24, 0.12, -80] },
  gesto: { face: 2, hp: [0, 0, 0], hr: [-46, -5, 2], c: [-4, -8, -2], k: [-42, -14, -3], rn: [-0.4, 1.62, 0.5], rd: [-0.3, 0.8, -0.3], ln: [0.4, 1.68, -0.24], ld: [0.2, 0.9, -0.3], lb: [-0.8, 0.2, 0.2], lf: [0.14, -0.1, -28], rf: [-0.12, 0.14, -76] },
  apanha: { face: 3, hp: [-0.13, -0.05, 0.02], hr: [-52, -12, 8], c: [-6, -14, 7], k: [-54, -18, 14], rn: [-0.3, 1.1, 0.5], rd: [0.1, 0.9, 0.3], ln: [0.3, 1.36, 0.04], ld: [0.6, 0.7, 0.2], lb: [-0.6, 0.6, 0.2], lf: [0.32, 0.06, -24], rf: [-0.24, -0.02, -78] },
  vence: { face: 4, hp: [0, 0, 0], hr: [-56, 0, 2], c: [-2, 0, -3], k: [-60, 0, 4], rn: [0.16, 1, 0.34], rd: [0.2, 0.9, -0.2], ln: [0.2, 0.96, 0.14], ld: [0.4, -0.1, 0.9], lb: [0.3, 0.9, 0.1], lf: [0.12, -0.06, -34], rf: [-0.1, 0.1, -84] }
};

// pagina/armas.js
var armas_exports = {};
__export(armas_exports, {
  ACO: () => ACO,
  BRONZE: () => BRONZE,
  COURO: () => COURO,
  FERRO: () => FERRO,
  PAU: () => PAU,
  PAU_ESCURO: () => PAU_ESCURO,
  V: () => V2,
  adaga: () => adaga,
  alaude: () => alaude,
  alfanje: () => alfanje,
  anel: () => anel,
  arco: () => arco,
  besta: () => besta,
  bestaDaVigia: () => bestaDaVigia,
  bestaDeMateiro: () => bestaDeMateiro,
  bordao: () => bordao,
  broquelTabua: () => broquelTabua,
  cabo: () => cabo,
  cajado: () => cajado,
  cajadoGelo: () => cajadoGelo,
  cajadoHilda: () => cajadoHilda,
  cajadoNodoso: () => cajadoNodoso,
  cajadoVidro: () => cajadoVidro,
  carrilhao: () => carrilhao,
  cetro: () => cetro,
  corpoDeSino: () => corpoDeSino,
  desenho: () => desenho,
  empunha: () => empunha,
  escudoDaAlvorada: () => escudoDaAlvorada,
  escudoDaGuarda: () => escudoDaGuarda,
  escudoRedondo: () => escudoRedondo,
  escudoTorre: () => escudoTorre,
  espada: () => espada,
  espadaLonga: () => espadaLonga,
  espadao: () => espadao,
  fio: () => fio,
  funda: () => funda,
  galho: () => galho,
  junta: () => junta,
  lamina: () => lamina,
  lanca: () => lanca,
  lancaDaPromessa: () => lancaDaPromessa,
  lancaDeColheita: () => lancaDeColheita,
  lancaDoPasso: () => lancaDoPasso,
  livro: () => livro,
  machadao: () => machadao,
  machadinhaDeLenha: () => machadinhaDeLenha,
  machado: () => machado,
  machadoDaAlda: () => machadoDaAlda,
  malho: () => malho,
  marreta: () => marreta,
  orbe: () => orbe,
  pedra: () => pedra,
  pilha: () => pilha,
  pinta: () => pinta,
  placa: () => placa,
  poe: () => poe,
  roda: () => roda,
  sineta: () => sineta,
  sinoDeBronze: () => sinoDeBronze,
  ticao: () => ticao,
  tira: () => tira,
  turibulo: () => turibulo,
  varinha: () => varinha
});
import * as THREE2 from "three";
var V2 = (x = 0, y = 0, z = 0) => new THREE2.Vector3(x, y, z), ACO = "#98a3a9", FERRO = "#686f76", BRONZE = "#a8743a", COURO = "#5d3c28", PAU = "#7d5839", PAU_ESCURO = "#5f412c", dado = (n) => {
  let x = Math.sin(n * 127.1 + 311.7) * 43758.5453;
  return x - Math.floor(x);
}, pinceis = {};
function pincel(tipo) {
  if (pinceis[tipo]) return pinceis[tipo];
  let n = 512, c = Object.assign(document.createElement("canvas"), { width: n, height: n }), g = c.getContext("2d");
  g.fillStyle = "#dcdcdc", g.fillRect(0, 0, n, n);
  let traco = (i, comprido, largo, forte, torto) => {
    let [x, y, l, w] = [dado(i) * n, dado(i + 0.3) * n, comprido * (0.4 + dado(i + 0.5)), largo * (0.4 + dado(i + 0.7))], claro = dado(i + 0.9) > 0.5;
    g.strokeStyle = claro ? `rgba(255,252,240,${forte * 1.1})` : `rgba(52,38,44,${forte})`, g.lineWidth = w, g.lineCap = "round";
    for (let [dx, dy] of [[0, 0], [n, 0], [-n, 0], [0, n], [0, -n]])
      g.beginPath(), g.moveTo(x + dx, y + dy), g.quadraticCurveTo(x + dx + torto * (dado(i + 0.2) - 0.5) * 60, y + dy + l / 2, x + dx + torto * (dado(i + 0.4) - 0.5) * 40, y + dy + l), g.stroke();
  };
  if (tipo === "madeira") for (let i = 0; i < 230; i++) traco(i, 260, i % 5 ? 7 : 2.4, i % 5 ? 0.13 : 0.42, 0.7);
  if (tipo === "metal") {
    g.filter = "blur(20px)";
    for (let i = 0; i < 44; i++) traco(i + 500, 300, 90, 0.05, 2.4);
    g.filter = "none";
    for (let i = 0; i < 26; i++) traco(i + 900, 70, 2, 0.24, 1.2);
  }
  if (tipo === "papel") {
    g.filter = "blur(6px)";
    for (let i = 0; i < 40; i++) traco(i + 2100, 120, 40, 0.035, 3);
    g.filter = "none";
  }
  if (tipo === "couro") {
    g.filter = "blur(3px)";
    for (let i = 0; i < 240; i++) traco(i + 1300, 34, 24, 0.14, 3);
    g.filter = "none";
  }
  let map = new THREE2.CanvasTexture(c);
  return map.wrapS = map.wrapT = THREE2.RepeatWrapping, map.colorSpace = THREE2.SRGBColorSpace, map.anisotropy = 8, pinceis[tipo] = map;
}
var FEITO = { [ACO]: "metal", [FERRO]: "metal", [BRONZE]: "metal", [COURO]: "couro", "#c4ccd0": "metal", "#cfd9de": "metal", "#7fc4e6": "metal", "#f0a93a": "metal", "#2f3f63": "couro", "#b98a35": "metal", "#8f6526": "metal", "#efe6cf": "papel", "#8d969c": "metal", "#565e65": "metal" };
function pinta(g, cor, { sombra = () => 1, mancha: mancha2 = 0.05, brilho = {}, feito = FEITO[cor] ?? "madeira", passo: passo2 = 0.3 } = {}) {
  let geo = g.index ? g.toNonIndexed() : g;
  geo.deleteAttribute("uv"), geo.computeVertexNormals();
  let p = geo.attributes.position, base = new THREE2.Color(cor), c = new Float32Array(p.count * 3), v = V2(), uv = new Float32Array(p.count * 2), normal = geo.attributes.normal, lado = V2();
  for (let i = 0; i < p.count; i += 3) {
    v.fromBufferAttribute(normal, i);
    let deitada = Math.abs(v.y) > 0.8;
    deitada ? lado.set(0, 0, 1) : lado.set(v.z, 0, -v.x).normalize();
    let salto = dado(i * 0.37) * 0.8;
    for (let j = 0; j < 3; j++)
      v.fromBufferAttribute(p, i + j), uv[(i + j) * 2] = v.dot(lado) / passo2 + (feito === "couro" ? salto : 0), uv[(i + j) * 2 + 1] = (deitada ? v.x : v.y) / passo2 + (feito === "couro" ? salto : 0);
    let face = 1 + (dado(i / 3 + p.count) - 0.5) * 2 * mancha2;
    for (let j = 0; j < 3; j++) {
      let k = 1.22 * face * sombra(v.fromBufferAttribute(p, i + j));
      c.set([base.r * k * (k > 1 ? 1.03 : 1), base.g * k, base.b * k * (k < 1 ? 1.05 : 0.96)], (i + j) * 3);
    }
  }
  return geo.setAttribute("color", new THREE2.BufferAttribute(c, 3)), geo.setAttribute("uv", new THREE2.BufferAttribute(uv, 2)), new THREE2.Mesh(geo, new THREE2.MeshLambertMaterial({ map: pincel(feito), vertexColors: !0, flatShading: !0, side: THREE2.DoubleSide, ...brilho }));
}
function pilha(rings) {
  let pos = [], t = (...ps) => ps.forEach(([x, y, z]) => pos.push(x, y, z)), at = (r, i) => {
    let [y, pts] = rings[r], [x, z] = pts[i % pts.length];
    return [x, y, z];
  };
  for (let r = 1; r < rings.length; r++)
    for (let i = 0; i < rings[r][1].length; i++)
      t(at(r - 1, i), at(r - 1, i + 1), at(r, i)), t(at(r - 1, i + 1), at(r, i + 1), at(r, i));
  for (let r of [0, rings.length - 1]) for (let i = 1; i < rings[r][1].length - 1; i++) t(at(r, 0), at(r, i), at(r, i + 1));
  let g = new THREE2.BufferGeometry();
  return g.setAttribute("position", new THREE2.Float32BufferAttribute(pos, 3)), g;
}
var roda = (n, rx, rz = rx, a0 = 0) => Array.from({ length: n }, (_, i) => [Math.cos(a0 + i / n * Math.PI * 2) * rx, Math.sin(a0 + i / n * Math.PI * 2) * rz]);
function lamina(pts, meio, t) {
  let pos = [], n = pts.length;
  for (let s of [1, -1]) {
    for (let i = 0; i < n; i++) {
      let [a, b, c, d] = [pts[i], pts[(i + 1) % n], meio[i], meio[(i + 1) % n]];
      for (let [x, y, z] of [[...a, 0], [...b, 0], [...c, s * t], [...b, 0], [...d, s * t], [...c, s * t]]) pos.push(x, y, z);
    }
    let [mx, my] = [meio.reduce((k, m) => k + m[0], 0) / n, meio.reduce((k, m) => k + m[1], 0) / n];
    for (let i = 0; i < n; i++) for (let [x, y] of [meio[i], meio[(i + 1) % n], [mx, my]]) pos.push(x, y, s * t);
  }
  let g = new THREE2.BufferGeometry();
  return g.setAttribute("position", new THREE2.Float32BufferAttribute(pos, 3)), g;
}
function galho(pts, raio, cor, lados = 6) {
  let curve = new THREE2.CatmullRomCurve3(pts), n = Math.max(3, pts.length * 2), g = new THREE2.TubeGeometry(curve, n, 1, lados), p = g.attributes.position, v = V2(), at = V2();
  for (let i = 0; i <= n; i++) {
    curve.getPointAt(i / n, at);
    for (let j = 0; j <= lados; j++) {
      let q = i * (lados + 1) + j;
      v.fromBufferAttribute(p, q).sub(at).multiplyScalar(raio(i / n)).add(at), p.setXYZ(q, v.x, v.y, v.z);
    }
  }
  return pinta(g, cor, { mancha: 0.09 });
}
var cabo = (de, ate, r, cor = PAU, lados = 7) => pinta(pilha([[de, roda(lados, r * 0.9)], [(de + ate) / 2, roda(lados, r)], [ate, roda(lados, r * 0.92)]]), cor, { mancha: 0.08 });
function empunha(de, ate, r, cor = COURO) {
  let n = Math.max(2, Math.round((ate - de) / 0.028)), g = new THREE2.Group();
  for (let i = 0; i < n; i++) {
    let [a, b] = [de + (ate - de) * i / n, de + (ate - de) * (i + 1) / n];
    g.add(pinta(pilha([[a, roda(7, r)], [(a + b) / 2, roda(7, r * 1.14)], [b, roda(7, r)]]), cor, { sombra: () => i % 2 ? 0.82 : 1.08 }));
  }
  return g;
}
var anel = (y, r, h = 0.03, cor = BRONZE) => pinta(pilha([[y - h / 2, roda(8, r)], [y, roda(8, r * 1.12)], [y + h / 2, roda(8, r)]]), cor), pedra = (r, cor, luz) => {
  let m = pinta(new THREE2.IcosahedronGeometry(r, 0), cor, { mancha: 0.16, brilho: { emissive: luz, emissiveIntensity: 0.55 } });
  return m.name = "pedra", m;
}, junta = (...os) => {
  let g = new THREE2.Group();
  return g.add(...os.flat()), g;
}, poe = (o, x, y, z = 0, rz = 0) => (o.position.set(x, y, z), o.rotation.z = rz, o), fio = (y0, y1) => (v) => 0.7 + 0.26 * ((v.y - y0) / (y1 - y0)) + (Math.abs(v.z) < 2e-3 ? 0.42 : 0), tira = (l, cor) => pinta(pilha([[-l, roda(4, 0.017, 4e-3)], [-l * 0.5, roda(4, 0.013, 4e-3)], [0, roda(4, 9e-3, 4e-3)]]), cor, { feito: "couro" });
function gume(L, w, t, y0, ponta = 0.16) {
  let a = [[w, y0], [w * 0.9, y0 + L - ponta], [0, y0 + L], [-w * 0.9, y0 + L - ponta], [-w, y0]], m = [[w * 0.28, y0], [w * 0.24, y0 + L - ponta], [0, y0 + L - ponta * 0.35], [-w * 0.24, y0 + L - ponta], [-w * 0.28, y0]];
  return pinta(lamina(a, m, t), ACO, { sombra: fio(y0, y0 + L), mancha: 0.02 });
}
function espada() {
  let guarda = pinta(pilha([[-0.13, roda(6, 0.02, 0.022)], [-0.03, roda(6, 0.026, 0.03)], [0.03, roda(6, 0.026, 0.03)], [0.13, roda(6, 0.02, 0.022)]]), FERRO);
  return guarda.rotation.z = Math.PI / 2, guarda.position.y = 0.085, junta(gume(0.58, 0.056, 0.016, 0.09), guarda, cabo(-0.09, 0.075, 0.019, "#a57a4a"), poe(pinta(new THREE2.IcosahedronGeometry(0.031, 0), FERRO), 0, -0.11));
}
function machadinha(y, alto, longe, t, dentes = !1) {
  let gume2 = dentes ? [[0.9, 0.52], [0.97, 0.34], [0.89, 0.27], [1, 0.14], [1.02, -0.02], [0.92, -0.08], [1, -0.2], [0.93, -0.33], [0.9, -0.5]] : [[0.9, 0.52], [1, 0.16], [1.02, -0.12], [0.88, -0.5]], a = [[0.012, y + alto * 0.24], [longe * 0.55, y + alto * 0.3], ...gume2.map(([x, v]) => [longe * x, y + alto * v]), [longe * 0.5, y - alto * 0.26], [0.012, y - alto * 0.22]], m = a.map(([x, v], i) => i > 1 && i < 2 + gume2.length ? [longe * 0.7, y + (v - y) * 0.72] : [x, v]);
  return pinta(lamina(a, m, t), ACO, { sombra: (v) => v.x > longe * 0.74 ? 1.38 : 0.62 + v.x / longe * 0.3, mancha: 0.03 });
}
function machado({ dentes = !0 } = {}) {
  let costas = junta(pinta(pilha([[0.338, roda(6, 0.026)], [0.36000000000000004, roda(6, 0.036)], [0.44, roda(6, 0.036)], [0.462, roda(6, 0.026)]]), FERRO), poe(pinta(pilha([[-0.045, roda(5, 0.022)], [0.02, roda(5, 0.03)]]), FERRO), -0.045, 0.4, 0, Math.PI / 2), anel(0.34800000000000003, 0.0365, 0.022), anel(0.452, 0.0365, 0.022));
  return junta(cabo(-0.13, 0.4 + 0.08, 0.019), costas, machadinha(0.4, 0.26, 0.19, 0.02, dentes), empunha(-0.09, 0.08, 0.021), anel(-0.135, 0.022, 0.03, FERRO));
}
function malho() {
  let cabeca = pinta(pilha([[-0.13, roda(8, 0.058)], [-0.105, roda(8, 0.075)], [-0.05, roda(8, 0.066)], [0.05, roda(8, 0.066)], [0.105, roda(8, 0.075)], [0.13, roda(8, 0.058)]]), FERRO, { sombra: (v) => Math.abs(v.y) > 0.1 ? 1.22 : 0.92, mancha: 0.06 });
  cabeca.rotation.z = Math.PI / 2, cabeca.position.y = 0.42;
  let cintas = [-0.045, 0.045].map((x) => {
    let c = anel(0, 0.069, 0.022);
    return c.rotation.z = Math.PI / 2, c.position.set(x, 0.42, 0), c;
  });
  return junta(cabo(-0.13, 0.42, 0.021), cabeca, cintas, empunha(-0.1, 0.08, 0.023), anel(-0.135, 0.024));
}
function espadao({ gelo: gelo2 = !1 } = {}) {
  let guarda = pinta(pilha([[-0.19, roda(6, 0.014, 0.018)], [-0.15, roda(6, 0.03, 0.032)], [-0.03, roda(6, 0.026, 0.034)], [0.03, roda(6, 0.026, 0.034)], [0.15, roda(6, 0.03, 0.032)], [0.19, roda(6, 0.014, 0.018)]]), FERRO);
  guarda.rotation.z = Math.PI / 2, guarda.position.y = 0.1;
  let sulco = poe(pinta(new THREE2.BoxGeometry(0.017, 0.4, 0.043), "#77828a", { feito: "metal" }), 0, 0.33);
  if (gelo2) {
    let lado = [[0.07, 0.1], [0.062, 0.2], [0.074, 0.27], [0.06, 0.36], [0.068, 0.48], [0.055, 0.56], [0.06, 0.68], [0.044, 0.8]], a = [...lado, [4e-3, 0.98], ...[...lado].reverse().map(([x, y], i) => [-x * (i % 2 ? 0.9 : 1.08), y + (i % 2 ? 0.02 : -0.015)])], lasca2 = pinta(lamina(a, a.map(([x, y]) => [x * 0.36, y > 0.95 ? 0.9 : y]), 0.024), "#8cc6e4", { feito: "metal", mancha: 0.16, sombra: (v) => Math.abs(v.z) < 2e-3 ? 1.35 : 0.86 + v.y * 0.2, brilho: { emissive: "#1d5f94", emissiveIntensity: 0.3 } });
    return junta(lasca2, guarda, empunha(-0.3, 0.085, 0.019, "#2b2a30"), poe(pinta(new THREE2.IcosahedronGeometry(0.04, 0), FERRO), 0, -0.335));
  }
  return junta(gume(0.84, 0.068, 0.02, 0.1, 0.18), sulco, guarda, empunha(-0.3, 0.085, 0.019), poe(pinta(new THREE2.IcosahedronGeometry(0.04, 0), FERRO), 0, -0.335));
}
function machadao() {
  let outro = machadinha(0.66, 0.36, 0.25, 0.026);
  outro.rotation.y = Math.PI;
  let ponta = pinta(pilha([[0.66 + 0.09, roda(5, 0.03)], [0.66 + 0.24, roda(5, 2e-3)]]), ACO);
  return junta(cabo(-0.42, 0.66 + 0.1, 0.022, PAU_ESCURO), machadinha(0.66, 0.36, 0.25, 0.026), outro, pinta(pilha([[0.66 - 0.08, roda(6, 0.04)], [0.66 + 0.09, roda(6, 0.04)]]), BRONZE), ponta, empunha(-0.1, 0.09, 0.024), empunha(-0.38, -0.2, 0.024), anel(-0.43, 0.027));
}
function lanca() {
  let folha2 = [[0.018, 0.98], [0.058, 1.07], [0.04, 1.17], [0, 1.32], [-0.04, 1.17], [-0.058, 1.07], [-0.018, 0.98]], meio = folha2.map(([x, v]) => [x * 0.25, 0.98 + (v - 0.98) * 0.86]), fita = [[-0.6, 0.1], [0.5, 0.14]].map(([a, l]) => {
    let f = pinta(pilha([[-l, roda(4, 0.02, 4e-3)], [0, roda(4, 0.012, 4e-3)]]), "#a3392c");
    return poe(f, 0.02 * Math.sign(a), 0.98 - 0.05, 0.02, a);
  }), asas = [1, -1].map((s) => poe(pinta(pilha([[0, roda(5, 0.013)], [0.07, roda(5, 7e-3)]]), FERRO), 0.012 * s, 0.98 - 0.012, 0, -1.25 * s));
  return junta(asas, cabo(-0.72, 0.98, 0.019), pinta(lamina(folha2, meio, 0.016), ACO, { sombra: fio(0.98, 0.98 + 0.34), mancha: 0.02 }), anel(0.98 - 0.01, 0.026, 0.07), fita, empunha(-0.12, 0.1, 0.0215), empunha(0.2, 0.4, 0.0215), anel(-0.73, 0.024, 0.05, FERRO));
}
function cajado() {
  let casca2 = "#8a6a4c", g = junta(galho([V2(4e-3, -0.62), V2(-8e-3, -0.25), V2(0.01, 0.1), V2(-4e-3, 0.36), V2(0, 0.55)], (k) => 0.018 + 4e-3 * k, casca2));
  for (let s of [1, -1]) g.add(galho([V2(0, 0.55 - 0.02), V2(0, 0.55 + 0.07, 0.062 * s), V2(0, 0.55 + 0.17, 0.088 * s), V2(0, 0.55 + 0.26, 0.055 * s), V2(0, 0.55 + 0.31, 0.012 * s)], (k) => 0.018 - 0.011 * k, casca2, 5));
  return g.add(galho([V2(0, 0.55 + 0.1, 0.07), V2(0, 0.55 + 0.11, 0.095), V2(0, 0.55 + 0.125, 0.12)], (k) => 9e-3 - 5e-3 * k, casca2, 4), galho([V2(0, 0.55 + 0.05, -0.05), V2(0, 0.55 + 0.07, -0.075), V2(0, 0.55 + 0.09, -0.1)], (k) => 9e-3 - 5e-3 * k, casca2, 4)), junta(g, poe(pedra(0.052, "#f0a93a", "#a85a10"), 0, 0.55 + 0.155), empunha(-0.055, 0.095, 0.023), anel(-0.61, 0.023, 0.06, FERRO));
}
function cajadoGelo() {
  let g = junta(cabo(-0.62, 0.55, 0.019, "#56646f"));
  for (let s of [1, -1]) {
    let chifre = [[0, 0.52], [0.055 * s, 0.5800000000000001], [0.12 * s, 0.7000000000000001], [0.095 * s, 0.8400000000000001], [0.07 * s, 0.6900000000000001], [0.03 * s, 0.6200000000000001]].map(([z, y]) => [z, y]), garra = pinta(lamina(chifre, chifre.map(([z, y]) => [z * 0.92, 0.55 + 0.09 + (y - 0.55 - 0.09) * 0.82]), 0.016), "#cfd9de", { mancha: 0.05 });
    garra.rotation.y = -Math.PI / 2, g.add(garra);
  }
  let cristal = pinta(pilha([[-0.1, roda(6, 4e-3)], [0.03, roda(6, 0.05)], [0.17, roda(6, 3e-3)]]), "#7fc4e6", { mancha: 0.2, brilho: { emissive: "#1c6ea8", emissiveIntensity: 0.55 } });
  return cristal.name = "pedra", junta(g, poe(cristal, 0, 0.55 + 0.16), anel(0.55 - 0.02, 0.028, 0.06, "#cfd9de"), empunha(-0.055, 0.095, 0.022, "#2f3f63"), anel(-0.61, 0.023, 0.06, "#cfd9de"));
}
function arco({ cor = "#8a5434", pontas = "#e6d9b8", volta = 0, faixas = [], fita } = {}) {
  let pts = [V2(-0.13 + volta, -0.5), V2(-0.03 - volta * 0.25, -0.37), V2(0.03, -0.17), V2(0, 0), V2(0.03, 0.17), V2(-0.03 - volta * 0.25, 0.37), V2(-0.13 + volta, 0.5)], pau = galho(pts, (k) => 0.021 - 0.012 * Math.abs(k - 0.5) * 2, cor, 6), chifres = [1, -1].map((s) => poe(pinta(pilha([[-0.04, roda(5, 0.013)], [0.04, roda(5, 4e-3)]]), pontas), -0.137 + volta, 0.5 * s, 0, s > 0 ? 0.5 - volta * 9 : Math.PI - 0.5 + volta * 9)), fioDe = () => {
    let m = new THREE2.Mesh(new THREE2.CylinderGeometry(42e-4, 42e-4, 1, 4), new THREE2.MeshLambertMaterial({ color: "#b9a37c" }));
    return m.frustumCulled = !1, m;
  }, linha = junta(fioDe(), fioDe()), flecha = junta(cabo(-0.02, 0.62, 75e-4, "#6a4a33", 5), pinta(pilha([[0.6, roda(4, 0.018)], [0.69, roda(4, 1e-3)]]), ACO), [0, 1, 2].map((i) => {
    let pena = pinta(lamina([[6e-3, 0], [0.032, 0.015], [0.032, 0.085], [6e-3, 0.12]], [[8e-3, 0.01], [0.028, 0.02], [0.028, 0.08], [8e-3, 0.11]], 2e-3), "#e9e2d0", { feito: "couro" });
    return pena.rotation.y = i * Math.PI * 2 / 3, pena;
  })), g = junta(pau, chifres, empunha(-0.06, 0.06, 0.025), linha, flecha, faixas.flatMap((y) => [1, -1].map((s) => poe(empunha(-0.028, 0.028, 0.0235, "#8e3a2e"), 0.026 - Math.abs(y - 0.17) * 0.24, y * s, 0, (y - 0.17) * 1.1 * s))), fita ? [0.5, -0.1].map((a, i) => poe(tira(0.13 + i * 0.03, fita), 0, -0.065, 0.024, a)) : []), eixo = V2(0, 1, 0);
  return g.userData.corda = (p) => {
    let q = p ?? V2(-0.13, 0, 0);
    linha.children.forEach((m, i) => {
      let t = V2(-0.13 + volta, i ? -0.5 : 0.5);
      m.position.copy(t).lerp(q, 0.5), m.scale.y = t.distanceTo(q), m.quaternion.setFromUnitVectors(V2(0, 1, 0), t.sub(q).normalize());
    }), flecha.visible = !!p, flecha.position.copy(q), flecha.quaternion.setFromUnitVectors(eixo, V2(0.02, 0.03, 0).sub(q).normalize());
  }, g.userData.corda(null), g;
}
function besta() {
  let coronha = pinta(pilha([[-0.3, roda(4, 0.03, 0.05, Math.PI / 4)], [-0.16, roda(4, 0.028, 0.036, Math.PI / 4)], [0.02, roda(4, 0.03, 0.032, Math.PI / 4)], [0.42, roda(4, 0.027, 0.03, Math.PI / 4)]]), PAU, { mancha: 0.08 }), arcos = pinta(lamina([[-0.29, 0.27], [-0.16, 0.365], [0, 0.4], [0.16, 0.365], [0.29, 0.27], [0.16, 0.335], [0, 0.365], [-0.16, 0.335]], [[-0.28, 0.274], [-0.16, 0.358], [0, 0.392], [0.16, 0.358], [0.28, 0.274], [0.16, 0.342], [0, 0.373], [-0.16, 0.342]], 0.018), FERRO, { sombra: () => 1.08 }), estribo = poe(pinta(new THREE2.TorusGeometry(0.036, 8e-3, 4, 6), FERRO), 0, 0.455), linha = new THREE2.Line(new THREE2.BufferGeometry().setFromPoints([V2(-0.287, 0.271, 4e-3), V2(0, 0.13, 0.034), V2(0.287, 0.271, 4e-3)]), new THREE2.LineBasicMaterial({ color: "#cdb98f" }));
  linha.frustumCulled = !1;
  let arma2 = junta(coronha, arcos, estribo, linha, junta(cabo(0.1, 0.42, 8e-3, "#c9b088", 5), pinta(pilha([[0.41, roda(4, 0.018)], [0.49, roda(4, 1e-3)]]), ACO)), anel(0.3, 0.034, 0.03), anel(-0.1, 0.034, 0.025));
  arma2.children.at(-3).position.z = 0.034;
  let gatilho = poe(pinta(pilha([[-0.05, roda(4, 8e-3)], [0.03, roda(4, 8e-3)]]), FERRO), 0, 0, -0.045), manivela = junta(poe(cabo(0, 0.09, 8e-3, FERRO, 5), 0.03, -0.17, 0, -1.2), poe(cabo(0, 0.05, 0.013, PAU_ESCURO, 5), 0.115, -0.14, 0, 0));
  return junta(arma2, gatilho, manivela);
}
var baixa = (g) => {
  let pega = g.children.at(-1);
  for (let o of g.children) o !== pega && (o.position.y -= 0.1);
  return g;
};
function aroDe(pts, r, cor) {
  let n = pts.length, secao = Array.from({ length: 6 }, (_, k) => [Math.cos(k * Math.PI / 3), Math.sin(k * Math.PI / 3)]), voltas = pts.map(([x, y, z], i) => {
    let [a, b] = [pts[(i + n - 1) % n], pts[(i + 1) % n]], [ay, az, by, bz] = [y - a[1], z - a[2], b[1] - y, b[2] - z], [la, lb] = [Math.hypot(ay, az), Math.hypot(by, bz)], [ny, nz] = [az / la + bz / lb, -(ay / la + by / lb)], l = Math.hypot(ny, nz);
    [ny, nz] = [ny / l, nz / l], ny * y + nz * z < 0 && ([ny, nz] = [-ny, -nz]);
    let quina = 1 / Math.max(0.6, l / 2);
    return secao.map(([c, s]) => [x + c * r, y + ny * s * r * quina, z + nz * s * r * quina]);
  }), pos = [];
  for (let i = 0; i < n; i++)
    for (let k = 0; k < 6; k++) {
      let [a, b, c, d] = [voltas[i][k], voltas[i][(k + 1) % 6], voltas[(i + 1) % n][k], voltas[(i + 1) % n][(k + 1) % 6]];
      pos.push(...a, ...b, ...c, ...b, ...d, ...c);
    }
  let g = new THREE2.BufferGeometry();
  return g.setAttribute("position", new THREE2.Float32BufferAttribute(pos, 3)), pinta(g, cor, { mancha: 0.06 });
}
function placa(borda, { cores: cores2, emblema, aro = FERRO, grosso = 0.022, curva = 0 }) {
  let n = borda.length, fundo2 = (y, z) => 0.05 - curva * (z * z) * 6, face = (x0, cor, k) => {
    let pos = [];
    for (let i = 0; i < n; i++) for (let [y, z] of [borda[i], borda[(i + 1) % n], [0, 0]]) pos.push(fundo2(y * k, z * k) + x0 + (y === 0 && z === 0 ? 0.012 : 0), y * k, z * k);
    let g = new THREE2.BufferGeometry();
    return g.setAttribute("position", new THREE2.Float32BufferAttribute(pos, 3)), pinta(g, cor, { mancha: 0.07, sombra: (v) => (0.8 + 0.34 * (v.y + 0.35)) * (Math.hypot(v.y, v.z) > 0.1 ? 0.82 : 1.06), passo: 0.42 });
  }, partes = [face(grosso, cores2[0], 1), face(-4e-3, cores2[1], 1), aroDe(borda.map(([y, z]) => [fundo2(y, z) + grosso / 2, y, z]), 0.023, aro)];
  for (let i = 0; i < n; i++) {
    let a = V2(fundo2(...borda[i]) + grosso / 2, ...borda[i]);
    i % Math.max(1, Math.round(n / 6)) === 0 && partes.push(poe(pinta(new THREE2.IcosahedronGeometry(0.019, 0), "#9aa3a8", { feito: "metal" }), a.x + 0.018, a.y * 0.99, a.z * 0.99));
  }
  let pega = junta(cabo(-0.09, 0.09, 0.017, COURO));
  for (let s of [1, -1]) pega.add(poe(pinta(new THREE2.BoxGeometry(0.06, 0.026, 0.034), COURO), 0.02, 0.088 * s));
  return junta(partes, emblema(fundo2(0, 0) + grosso + 0.016), pega);
}
var desenho = (x, pts, cor) => {
  let forma = new THREE2.Shape(pts.map(([z, y]) => new THREE2.Vector2(-z, y))), m = pinta(new THREE2.ExtrudeGeometry(forma, { depth: 8e-3, bevelEnabled: !1 }), cor, { mancha: 0.03 });
  return m.rotation.y = Math.PI / 2, m.position.x = x, m;
}, SINO = [[0, 0.13], [0.03, 0.12], [0.052, 0.06], [0.064, -0.03], [0.095, -0.07], [-0.095, -0.07], [-0.064, -0.03], [-0.052, 0.06], [-0.03, 0.12]], BADALO = [[0.024, -0.08], [0.016, -0.115], [-0.016, -0.115], [-0.024, -0.08]], escudoRedondo = () => placa(roda(12, 0.27, 0.27, Math.PI / 12), {
  cores: ["#8d5f38", "#5f3f28"],
  emblema: (x) => junta(desenho(x, SINO, "#e2d3ae"), desenho(x, BADALO, "#e2d3ae"), [-0.135, -0.045, 0.045, 0.135].map((z) => {
    let h = Math.sqrt(0.0676 - z * z);
    return desenho(x - 0.014, [[z - 3e-3, h], [z + 3e-3, h], [z + 3e-3, -h], [z - 3e-3, -h]], "#5a3a24");
  }))
}), escudoTorre = () => baixa(placa([[0.33, -0.16], [0.365, 0], [0.33, 0.16], [0.09, 0.22], [-0.15, 0.185], [-0.37, 0], [-0.15, -0.185], [0.09, -0.22]], {
  cores: ["#8f3a2d", "#5a4030"],
  aro: BRONZE,
  curva: 0.12,
  // The three peaks of the mountain people, over a bronze bar.
  emblema: (x) => junta(desenho(x, [[0, 0.21], [0.045, 0.125], [0.075, 0.155], [0.155, 0], [-0.155, 0], [-0.075, 0.155], [-0.045, 0.125]], "#d9c9a2"), desenho(x + 2e-3, [[0, 0.21], [0.03, 0.15], [8e-3, 0.165], [-8e-3, 0.14], [-0.03, 0.15]], "#f2ead2"), desenho(x, [[0.165, -0.03], [0.16, -0.06], [-0.16, -0.06], [-0.165, -0.03]], BRONZE), desenho(x, [[0, -0.11], [0.045, -0.17], [0, -0.26], [-0.045, -0.17]], BRONZE))
})), broquelTabua = () => placa(roda(14, 0.25, 0.25, Math.PI / 14), {
  cores: ["#7d6550", "#5f3f28"],
  emblema: (x) => {
    let bossa = pinta(pilha([[0, roda(10, 0.092)], [0.012, roda(10, 0.09)], [0.016, roda(10, 0.062)], [0.045, roda(10, 0.05)], [0.062, roda(10, 0.022)], [0.066, roda(10, 3e-3)]]), "#7d868d", { feito: "metal" });
    return bossa.rotation.z = -Math.PI / 2, bossa.position.x = x - 0.012, junta(bossa, [-0.15, -0.075, 0, 0.075, 0.15].map((z) => {
      let h = Math.sqrt(0.058 - z * z);
      return desenho(x - 0.014, [[z - 3e-3, h], [z + 3e-3, h], [z + 3e-3, -h], [z - 3e-3, -h]], "#463528");
    }));
  }
});
function alfanje() {
  let fora = [[0.034, 0.09], [0.046, 0.24], [0.034, 0.4], [-4e-3, 0.55], [-0.075, 0.68]], dentro = [[-0.075, 0.68], [-0.09, 0.55], [-0.05, 0.4], [-0.026, 0.24], [-0.03, 0.09]], a = [...fora, ...dentro.slice(1)], m = a.map(([x, y], i) => i < 5 ? [x - 0.03, y - (i === 4 ? 0.05 : 0)] : [x + 0.012, y]);
  return junta(pinta(lamina(a, m, 0.013), ACO, { sombra: fio(0.09, 0.68), mancha: 0.05 }), poe(pinta(pilha([[-0.055, roda(6, 0.014, 0.03)], [0.055, roda(6, 0.014, 0.03)]]), FERRO), 0, 0.082, 0, Math.PI / 2), galho([V2(0.05, 0.08), V2(0.085, 0.02), V2(0.075, -0.06), V2(0.012, -0.095)], () => 85e-4, FERRO, 5), empunha(-0.08, 0.075, 0.018, "#4a2f22"));
}
function espadaLonga() {
  let guarda = poe(pinta(pilha([[-0.14, roda(6, 0.018, 0.018)], [-0.11, roda(6, 0.012, 0.014)], [0, roda(6, 0.022, 0.026)], [0.11, roda(6, 0.012, 0.014)], [0.14, roda(6, 0.018, 0.018)]]), FERRO), 0, 0.09, 0, Math.PI / 2), pomo = pinta(pilha([[-0.012, roda(9, 0.034)], [0.012, roda(9, 0.034)]]), FERRO);
  return pomo.rotation.x = Math.PI / 2, pomo.position.y = -0.125, junta(gume(0.78, 0.038, 0.014, 0.095, 0.15), guarda, empunha(-0.095, 0.08, 0.0165, "#34506f"), pomo);
}
function adaga() {
  let guarda = poe(pinta(pilha([[-0.065, roda(5, 0.013, 0.016)], [0.065, roda(5, 0.013, 0.016)]]), FERRO), 0, 0.07, 0, Math.PI / 2);
  return junta(gume(0.32, 0.037, 0.012, 0.075, 0.13), guarda, empunha(-0.075, 0.062, 0.0165, "#7a4b2c"), anel(-0.085, 0.017, 0.022, FERRO));
}
function ticao() {
  let brasa2 = pinta(pilha([[0.4, roda(7, 0.041)], [0.47, roda(7, 0.044)], [0.53, roda(7, 0.034)], [0.555, roda(7, 0.012)]]), "#e2571c", { mancha: 0.5, brilho: { emissive: "#d8400a", emissiveIntensity: 0.9 } });
  brasa2.name = "pedra";
  let chama = (x, y, z, l, g, cor, tomba) => poe(pinta(pilha([[0, roda(5, g * 0.7)], [l * 0.28, roda(5, g)], [l * 0.62, roda(5, g * 0.55)], [l, roda(5, 2e-3)]]), cor, { mancha: 0.4, brilho: { emissive: cor, emissiveIntensity: 0.75 } }), x, y, z, tomba), fogo = junta(chama(0, 0.43, 0, 0.24, 0.05, "#f0701c", 0.1), chama(0.026, 0.44, 0.016, 0.16, 0.034, "#ffa02e", -0.28), chama(-0.026, 0.43, -0.012, 0.17, 0.032, "#e2571c", 0.42), chama(4e-3, 0.46, 0.03, 0.12, 0.026, "#ffcf5a", 0.05));
  return junta(galho([V2(0, -0.12), V2(6e-3, 0.05), V2(-6e-3, 0.25), V2(4e-3, 0.44)], (k) => 0.021 + 0.02 * k, "#2c2523", 7), brasa2, fogo, [[0.36, 0.036, 0.4], [0.31, -0.033, 2.4], [0.26, 0.03, 4]].map(([y, x, a]) => {
    let veio = pinta(new THREE2.TetrahedronGeometry(0.014, 0).scale(0.5, 2, 0.6), "#ff8a2a", { brilho: { emissive: "#e0560e", emissiveIntensity: 1 } });
    return poe(veio, Math.cos(a) * Math.abs(x), y, Math.sin(a) * Math.abs(x));
  }), empunha(-0.09, 0.09, 0.025), poe(tira(0.08, COURO), 0.02, -0.08, 0.016, 0.4));
}
function cetro() {
  let ouro = "#b98a35", guizo = junta(poe(pinta(new THREE2.IcosahedronGeometry(0.066, 1), ouro), 0, 0.5), poe(pinta(new THREE2.TorusGeometry(0.066, 7e-3, 4, 10).rotateX(Math.PI / 2), "#8f6526"), 0, 0.5), poe(pinta(new THREE2.TorusGeometry(0.018, 6e-3, 4, 7), ouro), 0, 0.582));
  return junta(cabo(-0.13, 0.42, 0.018, ouro, 8), guizo, [-0.13, 0.12, 0.3, 0.415].map((y) => anel(y, 0.024, 0.036, ouro)), empunha(-0.08, 0.08, 0.021), [["#b2453a", 0.5, 0.2], ["#5f8fb0", 0.15, 0.24], ["#e8dfc8", -0.25, 0.18]].map(([c, a, l], i) => poe(tira(l, c), 0.012, 0.4, 0.016 * (i - 1), a)));
}
function varinha() {
  let folha2 = (x, y, rz) => poe(pinta(new THREE2.ConeGeometry(0.018, 0.06, 4).scale(1, 1, 0.3).translate(0, 0.03, 0), "#7fa24a", { feito: "couro" }), x, y, 0, rz), ponta = pedra(0.017, "#cfe08a", "#6f9a2a");
  return junta(galho([V2(0, -0.1), V2(8e-3, 0.05), V2(-4e-3, 0.2), V2(0.01, 0.33), V2(0, 0.43)], (k) => 0.018 - 9e-3 * k, "#8a6644", 6), galho([V2(4e-3, 0.27), V2(0.035, 0.32), V2(0.052, 0.38)], (k) => 9e-3 - 4e-3 * k, "#8a6644", 5), folha2(0.052, 0.375, -0.6), folha2(0.012, 0.36, 0.9), poe(ponta, 0, 0.445));
}
function funda() {
  let corda = (s) => galho([V2(0, -0.02), V2(0.012 * s, 0.12), V2(0.03 * s, 0.26), V2(0.05 * s, 0.37)], () => 65e-4, "#b59a6c", 5), bolsa = pinta(lamina([[0.052, 0.36], [0.07, 0.42], [0.04, 0.475], [-0.04, 0.475], [-0.07, 0.42], [-0.052, 0.36]], [[0.035, 0.38], [0.048, 0.42], [0.028, 0.455], [-0.028, 0.455], [-0.048, 0.42], [-0.035, 0.38]], 0.03), "#a2583f", { feito: "couro" });
  return junta(corda(1), corda(-1), bolsa, poe(pinta(new THREE2.IcosahedronGeometry(0.036, 0), "#b3a894", { feito: "metal" }), 0, 0.415, 0.02), poe(galho([V2(0, 0), V2(0.02, -0.07), V2(-0.01, -0.13)], () => 6e-3, "#b59a6c", 5), 0, -0.02));
}
var vara = (cor, pts, r = 0.018) => galho(pts ?? [V2(4e-3, -0.62), V2(-8e-3, -0.25), V2(0.01, 0.1), V2(-4e-3, 0.36), V2(0, 0.55)], (k) => r + 4e-3 * k, cor), bordao = () => junta(vara("#7a5638", [V2(6e-3, -0.62), V2(-0.01, -0.2), V2(0.012, 0.2), V2(-6e-3, 0.55), V2(0.01, 0.82)], 0.02), anel(-0.6, 0.026, 0.07, FERRO), empunha(-0.055, 0.095, 0.0245), galho([V2(0.01, 0.62), V2(0.05, 0.6), V2(0.062, 0.55)], () => 5e-3, "#b59a6c", 4), poe(pinta(pilha([[-0.1, roda(7, 0.02)], [-0.075, roda(7, 0.052)], [-0.035, roda(7, 0.05)], [-8e-3, roda(7, 0.022)], [0.012, roda(7, 0.03)], [0.035, roda(7, 0.024)], [0.05, roda(7, 8e-3)]]), "#cda866", { feito: "couro" }), 0.066, 0.5), poe(cabo(-0.03, 0.03, 0.012, PAU_ESCURO), 0.066, 0.555));
function cajadoNodoso() {
  let cor = "#957048", volta = (r, g, x, y, z, a, b) => {
    let o = pinta(new THREE2.TorusGeometry(r, g, 6, 9, Math.PI * 1.75), cor, { mancha: 0.12 });
    return o.position.set(x, y, z), o.rotation.set(a, b, 0.6), o;
  }, raiz = junta(galho([V2(0, -0.62), V2(0.012, -0.3), V2(-0.014, 0.05), V2(0.014, 0.36), V2(-0.01, 0.6)], (k) => 0.019 + 0.012 * k, cor, 6), volta(0.075, 0.03, 0, 0.7, 0, 0.1, Math.PI / 2 - 0.1), volta(0.045, 0.027, 0, 0.705, 0.012, 0.3, Math.PI / 2 + 0.4), volta(0.062, 0.022, 0, 0.69, 0, 1.1, 0.4)), luz = pedra(0.024, "#e8d79a", "#a8842a");
  return junta(raiz, poe(luz, 0, 0.705), empunha(-0.055, 0.095, 0.0245));
}
function cajadoVidro() {
  let marcas = [-0.5, -0.36, -0.2, 0.16, 0.24, 0.35, 0.44].map((y, i) => poe(pinta(new THREE2.BoxGeometry(0.02, 8e-3, 6e-3), "#3a332f"), i % 2 ? 6e-3 : -6e-3, y, 0.0215)), vidro = pinta(pilha([[-0.02, roda(6, 0.03)], [0.06, roda(6, 0.048)], [0.15, roda(6, 0.03)], [0.22, roda(6, 2e-3)]]), "#bfe3f0", { feito: "metal", mancha: 0.22, brilho: { emissive: "#3d8fb8", emissiveIntensity: 0.4 } });
  return vidro.name = "pedra", junta(cabo(-0.62, 0.55, 0.021, "#ddd3c0", 8), marcas, empunha(0.4, 0.5, 0.0235), anel(0.545, 0.03, 0.06, FERRO), poe(vidro, 0, 0.58), empunha(-0.055, 0.095, 0.0235), anel(-0.61, 0.024, 0.06, FERRO));
}
function cajadoHilda() {
  let folha2 = (rz, rx, l) => {
    let o = pinta(lamina([[0, 0], [0.05, 0.045], [0.075, 0.05], [0.055, 0.09], [0.05, 0.13], [0, 0.2], [-0.05, 0.13], [-0.055, 0.09], [-0.075, 0.05], [-0.05, 0.045]].map(([x, y]) => [x * l, y * l]), Array(10).fill([0, 0.085 * l]), 0.012), "#c65a26", { feito: "couro", brilho: { emissive: "#7a2606", emissiveIntensity: 0.35 } });
    o.rotation.set(rx, Math.PI / 2, 0);
    let g = junta(o);
    return g.rotation.x = rz, g.position.y = 0.58, g;
  }, centro = pedra(0.022, "#ffbf5a", "#c26a10");
  return junta(vara("#4d382c", [V2(4e-3, -0.62), V2(-0.012, -0.25), V2(0.014, 0.12), V2(-8e-3, 0.4), V2(0, 0.6)], 0.019), galho([V2(0, 0.44), V2(0, 0.5, 0.04), V2(0, 0.56, 0.055)], (k) => 0.01 - 5e-3 * k, "#4d382c", 5), folha2(0, 0, 1.15), folha2(0.95, 0, 1), folha2(-0.95, 0, 1), poe(centro, 0.014, 0.6), empunha(0.24, 0.36, 0.0235, "#a89166"), empunha(-0.055, 0.095, 0.0235, "#a89166"));
}
function corpoDeSino(r, h, cor, brilho) {
  let casco = pinta(pilha([[0, roda(10, r * 0.2)], [h * 0.04, roda(10, r * 0.46)], [h * 0.2, roda(10, r * 0.58)], [h * 0.55, roda(10, r * 0.68)], [h * 0.8, roda(10, r * 0.84)], [h * 0.93, roda(10, r * 1.02)], [h, roda(10, r)]]), cor, { feito: "metal", sombra: (v) => 0.78 + 0.36 * (v.y / h), brilho });
  return junta(casco, [0.76, 0.88].map((k) => poe(pinta(new THREE2.TorusGeometry(r * (k < 0.8 ? 0.83 : 0.96), r * 0.045, 4, 10).rotateX(Math.PI / 2), cor, { feito: "metal" }), 0, h * k)), poe(pinta(new THREE2.IcosahedronGeometry(r * 0.24, 0), "#5c4630", { feito: "metal" }), 0, h * 1.05));
}
function sineta({ cor = "#c08f3e", pau = "#8f5f38", fio: linha = !1 } = {}) {
  let torneado = pinta(pilha([[-0.1, roda(8, 0.012)], [-0.085, roda(8, 0.022)], [-0.055, roda(8, 0.016)], [0, roda(8, 0.022)], [0.05, roda(8, 0.016)], [0.075, roda(8, 0.022)], [0.095, roda(8, 0.012)]]), pau), prata = linha ? { emissive: "#3f5f78", emissiveIntensity: 0.25 } : {};
  return junta(torneado, anel(0.1, 0.015, 0.026, linha ? "#cfd9de" : BRONZE), poe(corpoDeSino(0.092, 0.17, cor, prata), 0, 0.105), linha ? galho([V2(0.012, -0.08), V2(0.045, -0.04), V2(0.05, 0.03), V2(0.035, 0.075)], () => 55e-4, "#efe6d2", 4) : []);
}
var sinoDeBronze = () => junta(galho([V2(0.012, 0.09), V2(0.04, 0.03), V2(0.034, -0.045), V2(0, -0.075), V2(-0.034, -0.045), V2(-0.04, 0.03), V2(-0.012, 0.09)], () => 0.0125, "#7a4a2c", 5), poe(corpoDeSino(0.125, 0.22, "#7d6a3c"), 0, 0.09));
function carrilhao() {
  let pau = "#b98a58", trave = (y, l, r) => poe(cabo(-l, l, r, pau, 6), 0, y, 0, Math.PI / 2);
  return junta(cabo(-0.12, 0.17, 0.02, pau), trave(0.18, 0.15, 0.017), trave(0.36, 0.17, 0.022), [1, -1].map((s) => poe(cabo(0.18, 0.36, 0.016, pau, 6), 0.145 * s, 0)), [-2, -1, 0, 1, 2].map((i) => {
    let s = corpoDeSino(0.027, 0.062, "#c08f3e");
    return s.rotation.z = Math.PI, s.position.set(i * 0.053, 0.335, 0), s;
  }), empunha(-0.07, 0.07, 0.0225));
}
function turibulo() {
  let bola = "#b08c48", elo = (s, k) => poe(pinta(new THREE2.TorusGeometry(0.012, 38e-4, 4, 6).rotateY(k % 2 ? Math.PI / 2 : 0), bola, { feito: "metal" }), Math.cos(s) * 0.0112 * k, 0.026 + k * 0.0262, Math.sin(s) * 0.0112 * k), fogo = pedra(0.05, "#ffb24a", "#e07a14"), furos = Array.from({ length: 8 }, (_, i) => {
    let a = i / 8 * Math.PI * 2;
    return poe(pinta(new THREE2.TetrahedronGeometry(0.018, 0), "#ffa63c", { brilho: { emissive: "#d8700e", emissiveIntensity: 0.8 } }), Math.cos(a) * 0.081, 0.31, Math.sin(a) * 0.081);
  });
  return junta(poe(pinta(new THREE2.TorusGeometry(0.028, 7e-3, 4, 8), bola, { feito: "metal" }), 0, 0), [0.4, 2.5, 4.6].flatMap((s) => Array.from({ length: 9 }, (_, k) => elo(s, k + 1))), poe(pinta(pilha([[-0.075, roda(9, 0.02)], [-0.06, roda(9, 0.05)], [-0.02, roda(9, 0.082)], [0.02, roda(9, 0.09)], [0.026, roda(9, 0.1)], [0.036, roda(9, 0.1)], [0.042, roda(9, 0.09)], [0.075, roda(9, 0.074)], [0.1, roda(9, 0.036)], [0.112, roda(9, 0.034)]]), bola, { feito: "metal" }), 0, 0.335), poe(fogo, 0, 0.33), furos, poe(anel(0, 0.04, 0.02, bola), 0, 0.43));
}
function livro({ capa = "#4f7d94", folhas = "#efe6cf", fecho } = {}) {
  let g = new THREE2.Group();
  for (let s of [1, -1]) {
    let lado = junta(poe(pinta(new THREE2.BoxGeometry(0.165, 0.235, 0.012), capa, { feito: "couro" }), 0.083 * s, 0, 0), poe(pinta(new THREE2.BoxGeometry(0.15, 0.215, 0.026), folhas, { mancha: 0.02 }), 0.077 * s, 0, 0.017));
    for (let i = 0; i < 6; i++) lado.add(poe(pinta(new THREE2.BoxGeometry(0.1 - (i === 5 ? 0.04 : 0), 42e-4, 2e-3), "#9a8872", { feito: "papel" }), (0.08 - (i === 5 ? 0.02 : 0)) * s, 0.07 - i * 0.026, 0.031));
    lado.rotation.y = -0.32 * s, g.add(lado);
  }
  return g.add(poe(pinta(new THREE2.BoxGeometry(0.028, 0.235, 0.012), capa, { feito: "couro" }), 0, 0, -8e-3), poe(tira(0.1, "#a3392c"), 0.02, -0.1, 0.022, 0.1)), fecho && g.add(poe(pinta(new THREE2.TorusGeometry(0.02, 8e-3, 4, 8), fecho, { feito: "metal" }), 0.17, 0, 0.055)), g;
}
function orbe({ cor = "#9fd0ff", luz = "#2f7fd0" } = {}) {
  let o = pedra(0.048, cor, luz);
  return junta(poe(o, 0, 0.13), [0, 2.1, 4.2].map((a) => poe(pinta(new THREE2.OctahedronGeometry(0.014), cor, { brilho: { emissive: luz, emissiveIntensity: 1 } }), Math.cos(a) * 0.075, 0.13 + Math.sin(a) * 0.03, Math.sin(a) * 0.075)));
}
function alaude({ bojo: corDoBojo = "#8a5a34", mesa = "#d2a266", braco = "#5f3c25", festa = !1 } = {}) {
  let bojo = [[-0.2, 0.05], [-0.17, 0.115], [-0.1, 0.16], [-0.01, 0.165], [0.08, 0.13], [0.15, 0.075], [0.2, 0.034]], fundo2 = pinta(pilha(bojo.map(([y, r]) => [y, Array.from({ length: 10 }, (_, i) => {
    let a = Math.PI + i / 9 * Math.PI;
    return [Math.cos(a) * r, Math.sin(a) * r * 0.72 - 4e-3];
  })])), corDoBojo, { mancha: 0.16 }), tampo = (k, z, cor) => {
    let forma = new THREE2.Shape([...bojo.map(([y, r]) => new THREE2.Vector2(r * k, y * k)), ...[...bojo].reverse().map(([y, r]) => new THREE2.Vector2(-r * k, y * k))]);
    return poe(pinta(new THREE2.ExtrudeGeometry(forma, { depth: 6e-3, bevelEnabled: !1 }), cor), 0, 0, z);
  }, cravelhas = poe(junta(cabo(0, 0.13, 0.02, braco), [0.03, 0.06, 0.09].flatMap((y) => [1, -1].map((s) => poe(cabo(-0.02, 0.02, 7e-3, "#e6d9b8", 5), 0.03 * s, y, 0, Math.PI / 2)))), 0, 0.56, -8e-3);
  cravelhas.rotation.x = -0.9;
  let fios = [-1.5, -0.5, 0.5, 1.5].map((i) => new THREE2.Line(new THREE2.BufferGeometry().setFromPoints([V2(i * 0.012, -0.13, 0.016), V2(i * 7e-3, 0.56, 0.02)]), new THREE2.LineBasicMaterial({ color: "#f3ead2" }))), flor = (x, y, r, cor) => [0, 1, 2, 3, 4].map((k) => poe(pinta(new THREE2.CircleGeometry(r * 0.62, 6), cor, { feito: "couro" }), x + Math.cos(k * 1.257) * r * 0.75, y + Math.sin(k * 1.257) * r * 0.75, 0.0118)).concat(poe(pinta(new THREE2.CircleGeometry(r * 0.5, 7), "#e9b45a", { feito: "couro" }), x, y, 0.0126)), folha2 = (x, y, a) => poe(pinta(new THREE2.CircleGeometry(0.021, 5).scale(1, 0.42, 1), "#5f8a4e", { feito: "couro" }), x, y, 0.0114, a), enfeites = festa ? [flor(0.092, -0.055, 0.03, "#b2453a"), flor(-0.092, -0.055, 0.03, "#b2453a"), flor(0, -0.172, 0.02, "#5f8fb0"), folha2(0.112, 5e-3, 1.2), folha2(-0.112, 5e-3, 1.9), folha2(0.055, -0.098, 0.6), folha2(-0.055, -0.098, 2.5), [["#b2453a", 0.5, 0.2], ["#5f8fb0", -0.3, 0.23], ["#e9b45a", 0.15, 0.17]].map(([c, a, l], k) => poe(tira(l, c), 0.02 * Math.sign(a), 0.57, -0.02 - 8e-3 * k, a))].flat() : [];
  return junta(enfeites, fundo2, tampo(1, 0, festa ? "#c9a04c" : corDoBojo), tampo(0.94, 4e-3, mesa), poe(pinta(pilha([[0, roda(10, 0.046)], [4e-3, roda(10, 0.046)]]).rotateX(Math.PI / 2), "#3a2418"), 0, 0.03, 95e-4), poe(pinta(new THREE2.TorusGeometry(0.05, 6e-3, 4, 12), festa ? "#b2453a" : braco), 0, 0.03, 0.012), poe(pinta(new THREE2.BoxGeometry(0.075, 0.014, 0.014), braco), 0, -0.13, 0.012), poe(pinta(new THREE2.BoxGeometry(0.038, 0.4, 0.024), braco), 0, 0.37, 2e-3), [0.24, 0.3, 0.36, 0.42, 0.48].map((y) => poe(pinta(new THREE2.BoxGeometry(0.04, 4e-3, 4e-3), "#e6d9b8"), 0, y, 0.0155)), cravelhas, fios);
}
var chamas = (lista2) => junta(lista2.map(([x, y, z, l, g, cor, tomba]) => poe(pinta(pilha([[0, roda(5, g * 0.7)], [l * 0.28, roda(5, g)], [l * 0.62, roda(5, g * 0.55)], [l, roda(5, 2e-3)]]), cor, { mancha: 0.4, brilho: { emissive: cor, emissiveIntensity: 0.75 } }), x, y, z, tomba)));
function machadoDaAlda() {
  let [alto, longe] = [0.3, 0.205], gume2 = [[0.93, 0.5], [1.01, 0.3], [1.05, 0.06], [1.04, -0.2], [0.97, -0.46], [0.84, -0.68]].map(([x, y]) => [longe * x, 0.4 + alto * y]), a = [[0.012, 0.4 + 0.066], [longe * 0.5, 0.4 + 0.074], ...gume2, [longe * 0.62, 0.4 - 0.12], [longe * 0.42, 0.4 - 0.066], [0.012, 0.4 - 0.06]], m = a.map(([x, y], i) => i > 1 && i < 2 + gume2.length ? [longe * 0.68, 0.4 + (y - 0.4) * 0.66] : [x, y]), ferro = pinta(lamina(a, m, 0.021), "#5f676d", { feito: "metal", sombra: (v) => v.x > longe * 0.72 ? 1.5 : 0.8 + v.x / longe * 0.25, mancha: 0.05 }), fora = gume2.map(([x, y], i) => [x + 7e-3, y + (i === 0 ? 6e-3 : i === gume2.length - 1 ? -6e-3 : 0)]), dentro = gume2.map(([x, y]) => [x - 0.017, 0.4 + (y - 0.4) * 0.95]).reverse(), fio_ = [...fora, ...dentro], brasa2 = pinta(lamina(fio_, fio_.map(([x, y], i) => [x + (i < fora.length ? -6e-3 : 4e-3), y]), 95e-4), "#e8601e", { feito: "metal", mancha: 0.55, brilho: { emissive: "#d8400a", emissiveIntensity: 0.85 } });
  brasa2.name = "pedra";
  let olho = pinta(pilha([[0.4 - 0.066, roda(6, 0.028)], [0.4 - 0.045, roda(6, 0.04)], [0.4 + 0.05, roda(6, 0.04)], [0.4 + 0.07, roda(6, 0.03)]]), "#4f565c", { feito: "metal" }), nuca = poe(pinta(pilha([[-0.04, roda(4, 0.034, 0.03, Math.PI / 4)], [0.03, roda(4, 0.036, 0.032, Math.PI / 4)]]), "#5f676d", { feito: "metal" }), -0.05, 0.4, 0, Math.PI / 2), pau = galho([V2(-0.02, -0.17), V2(0.012, -0.1), V2(4e-3, 0.04), V2(-6e-3, 0.22), V2(0, 0.4 + 0.1)], (k) => k < 0.12 ? 0.027 - k * 0.05 : 0.02, "#a97b4c", 7), pano = [-0.075, -0.045, -0.015, 0.015, 0.045, 0.072].map((y, i) => pinta(pilha([[y - 0.017, roda(7, 0.0235)], [y, roda(7, 0.0275)], [y + 0.017, roda(7, 0.0235)]]), i % 2 ? "#e4d6b8" : "#a93f34", { feito: "couro" })), veios = [[0.1, 0.02, 0.5], [0.12, -0.05, -0.4], [0.085, -0.015, 0.1]].flatMap(([x, y, a_]) => [1, -1].map((s) => poe(pinta(new THREE2.BoxGeometry(0.05, 4e-3, 3e-3), "#ff8a2a", { brilho: { emissive: "#e0560e", emissiveIntensity: 1 } }), x, 0.4 + y, 0.0205 * s, a_)));
  return junta(pau, olho, nuca, ferro, brasa2, veios, pano, poe(tira(0.12, "#a93f34"), 0.018, -0.085, 0.018, 0.35), poe(tira(0.09, "#e4d6b8"), 0.012, -0.085, 0.02, -0.1), anel(0.4 - 0.078, 0.0265, 0.02));
}
function marreta() {
  let deitado = (o, x = 0) => (o.position.set(x, 0.68, 0), o.rotation.z = Math.PI / 2, o), cabeca = deitado(pinta(pilha([[-0.2, roda(8, 0.1, 0.1, Math.PI / 8)], [-0.177, roda(8, 0.128, 0.128, Math.PI / 8)], [-0.115, roda(8, 0.128, 0.128, Math.PI / 8)], [-0.095, roda(8, 0.1, 0.1, Math.PI / 8)], [0.095, roda(8, 0.1, 0.1, Math.PI / 8)], [0.115, roda(8, 0.128, 0.128, Math.PI / 8)], [0.177, roda(8, 0.128, 0.128, Math.PI / 8)], [0.2, roda(8, 0.1, 0.1, Math.PI / 8)]]), "#2a2c33", { feito: "metal", sombra: (v) => Math.abs(v.y) > 0.19 ? 1.7 : Math.abs(v.y) > 0.17 ? 1.35 : 0.95, mancha: 0.09 })), faces = [1, -1].map((s) => deitado(pinta(pilha([[-8e-3, roda(8, 0.098, 0.098, Math.PI / 8)], [8e-3, roda(8, 0.084, 0.084, Math.PI / 8)]].map(([y, r]) => [y * s, r])), "#8d969c", { feito: "metal", mancha: 0.1 }), 0.203 * s)), ouro = [1, -1].map((s) => deitado(pinta(pilha([[-0.017, roda(8, 0.104, 0.104, Math.PI / 8)], [0, roda(8, 0.113, 0.113, Math.PI / 8)], [0.017, roda(8, 0.104, 0.104, Math.PI / 8)]]), "#c99a3a", { feito: "metal", brilho: { emissive: "#7a4e08", emissiveIntensity: 0.4 } }), 0.072 * s)), curvas = [[-0.045, -0.052], [0.034, -0.019], [-0.034, 0.017], [0.045, 0.052]], estrada = [1, -1].flatMap((s) => curvas.slice(1).map(([x, y], i) => {
    let [x0, y0] = curvas[i];
    return poe(pinta(new THREE2.BoxGeometry(Math.hypot(x - x0, y - y0) + 8e-3, 0.012, 6e-3), "#ffc65a", { feito: "metal", brilho: { emissive: "#e08a14", emissiveIntensity: 0.9 } }), (x + x0) / 2, 0.68 + (y + y0) / 2, 0.0935 * s, Math.atan2(y - y0, x - x0));
  })), cunha = pinta(pilha([[0.68 + 0.085, roda(6, 0.036)], [0.68 + 0.12, roda(6, 0.034)], [0.68 + 0.15, roda(6, 0.016)]]), "#c99a3a", { feito: "metal" }), musgo = [[-0.15, 0.05, 0.1, 0.12], [-0.13, -0.06, 0.075, -0.1], [0.145, -0.05, 0.09, 0.1], [0.05, 0.07, 0.06, -0.14]].map(([x, z, l, a]) => poe(pinta(pilha([[-l, roda(4, 4e-3)], [-l * 0.45, roda(4, 0.017, 0.012)], [0.012, roda(4, 0.026, 0.02)]]), "#7a9a34", { feito: "couro", mancha: 0.14 }), x, 0.68 - 0.112, z, a));
  return junta(cabo(-0.46, 0.68 + 0.1, 0.025, "#3b2a22"), cabeca, faces, ouro, estrada, cunha, musgo, empunha(-0.12, 0.1, 0.027, "#5b3a2a"), empunha(-0.42, -0.2, 0.027, "#5b3a2a"), anel(0.68 - 0.13, 0.032, 0.035, "#c99a3a"), anel(-0.47, 0.031, 0.05, "#c99a3a"));
}
function lancaDaPromessa() {
  let costelas = Array.from({ length: 4 }, (_, i) => {
    let g = galho([V2(0.02, 0.9), V2(0.074, 0.9550000000000001), V2(0.066, 1.03), V2(0.016, 1.085)], () => 95e-4, "#b98a35", 5);
    return g.rotation.y = i * Math.PI / 2 + Math.PI / 4, g;
  }), fogo = chamas([[0, 0.9 + 0.012, 0, 0.165, 0.048, "#f0701c", 0], [0.02, 0.9 + 0.012, 0.016, 0.115, 0.032, "#ffa02e", -0.16], [-0.019, 0.9 + 0.012, -0.01, 0.125, 0.032, "#e2571c", 0.18], [0, 0.9 + 0.02, 0.034, 0.09, 0.024, "#ffcf5a", 0]]);
  fogo.name = "pedra";
  let b = 0.9 + 0.18, folha2 = [[0.016, b], [0.05, b + 0.075], [0.034, b + 0.16], [0, b + 0.27], [-0.034, b + 0.16], [-0.05, b + 0.075], [-0.016, b]], ponta = pinta(lamina(folha2, folha2.map(([x, v]) => [x * 0.25, b + (v - b) * 0.86]), 0.016), "#c9a04c", { feito: "metal", sombra: fio(b, b + 0.27), mancha: 0.03 }), fitas = [["#a93f34", 0.84, 0.17, 0.5], ["#5f8fb0", 0.84, 0.14, -0.35], ["#e4d6b8", 0.79, 0.16, 0.25], ["#7d8f4a", 0.79, 0.13, -0.6], ["#c9737a", 0.73, 0.15, 0.45], ["#d9a23c", 0.73, 0.12, -0.2]];
  return junta(cabo(-0.72, 0.87, 0.0195, "#6a4a34"), [0.6, -0.5].map((h) => poe(pinta(pilha([[-0.05, roda(7, 0.0205)], [0.05, roda(7, 0.0205)]]), "#33261f"), 0, h)), anel(0.9 - 0.02, 0.03, 0.07, "#b98a35"), costelas, fogo, poe(pinta(pilha([[-0.018, roda(8, 0.026)], [0.014, roda(8, 0.02)]]), "#b98a35"), 0, b), ponta, fitas.map(([c, h, l, a_], i) => poe(tira(l, c), 0.02 * Math.sign(a_), h, 0.016 * (i % 2 ? -1 : 1), a_)), [0.84, 0.79, 0.73].map((h, i) => anel(h, 0.0235, 0.022, ["#a93f34", "#e4d6b8", "#c9737a"][i])), empunha(-0.12, 0.1, 0.022), empunha(0.2, 0.4, 0.022), anel(-0.735, 0.025, 0.06, "#b98a35"));
}
function bestaDaVigia() {
  let COBRE = "#b5673a", LATAO = "#b98a35", coronha = pinta(pilha([[-0.31, roda(4, 0.034, 0.062, Math.PI / 4)], [-0.24, roda(4, 0.032, 0.052, Math.PI / 4)], [-0.15, roda(4, 0.028, 0.034, Math.PI / 4)], [0.02, roda(4, 0.032, 0.034, Math.PI / 4)], [0.42, roda(4, 0.029, 0.032, Math.PI / 4)]]), "#5b3a29", { mancha: 0.08 }), asa2 = (y, k, cor, t) => {
    let fora = [[-0.31 * k, y - 0.15], [-0.25 * k, y - 0.065], [-0.13 * k, y - 0.012], [0, y], [0.13 * k, y - 0.012], [0.25 * k, y - 0.065], [0.31 * k, y - 0.15]], dentro = [[0.22 * k, y - 0.09], [0.12 * k, y - 0.046], [0, y - 0.036], [-0.12 * k, y - 0.046], [-0.22 * k, y - 0.09]], a = [...fora, ...dentro];
    return pinta(lamina(a, a.map(([x, v], i) => [x * 0.98, v + (i < 7 ? -7e-3 : 6e-3)]), t), cor, { feito: "metal", sombra: () => 1.06 });
  }, pontas = [1, -1].map((s) => poe(pinta(new THREE2.IcosahedronGeometry(0.02, 0), LATAO), 0.308 * s, 0.253)), linha = new THREE2.Line(new THREE2.BufferGeometry().setFromPoints([V2(-0.305, 0.255, 4e-3), V2(0, 0.12, 0.036), V2(0.305, 0.255, 4e-3)]), new THREE2.LineBasicMaterial({ color: "#e8d9b0" }));
  linha.frustumCulled = !1;
  let virote = junta(cabo(0.09, 0.42, 8e-3, "#d9c49a", 5), pinta(pilha([[0.41, roda(4, 0.019)], [0.5, roda(4, 1e-3)]]), LATAO));
  virote.position.z = 0.036;
  let mira = poe(junta(poe(pinta(new THREE2.TorusGeometry(0.034, 75e-4, 5, 10).rotateX(Math.PI / 2), LATAO, { feito: "metal" }), 0, 0, 0.052), poe(cabo(-0.02, 0.02, 8e-3, LATAO, 5), 0, 0, 0.018, 0)), 0, 0.215, 0.026);
  mira.children[1].rotation.x = Math.PI / 2;
  let ambar = pedra(0.021, "#f0a93a", "#c26a10");
  ambar.position.set(0, 0.215, 0.078);
  let chapa = (y, h) => pinta(pilha([[y - h / 2, roda(4, 0.0345, 0.037, Math.PI / 4)], [y + h / 2, roda(4, 0.0345, 0.037, Math.PI / 4)]]), LATAO, { feito: "metal" }), estribo = poe(pinta(new THREE2.TorusGeometry(0.038, 9e-3, 4, 6), LATAO), 0, 0.46), gatilho = poe(pinta(pilha([[-0.05, roda(4, 8e-3)], [0.03, roda(4, 8e-3)]]), LATAO), 0, 0, -0.047), roda_ = poe(pinta(new THREE2.CylinderGeometry(0.036, 0.036, 0.014, 9).rotateZ(Math.PI / 2), COBRE, { feito: "metal" }), 0.042, -0.12, 0), manivela = junta(roda_, poe(cabo(0, 0.085, 8e-3, LATAO, 5), 0.055, -0.12, 0, -0.5), poe(cabo(0, 0.05, 0.013, PAU_ESCURO, 5), 0.098, -0.05, 0, -1.4));
  return junta(coronha, asa2(0.385, 1, COBRE, 0.02), asa2(0.345, 0.74, LATAO, 0.015), pontas, linha, virote, mira, ambar, chapa(0.33, 0.05), chapa(-0.02, 0.03), chapa(-0.285, 0.035), estribo, gatilho, manivela);
}
var escudoDaAlvorada = () => placa(roda(14, 0.275, 0.275, Math.PI / 14), {
  cores: ["#b9626b", "#6b3f3a"],
  aro: "#b98a35",
  emblema: (x) => {
    let raio = (a, largo, longe, cor) => desenho(x - 0.01, [[Math.sin(a - largo) * 0.115, -0.06 + Math.cos(a - largo) * 0.115], [Math.sin(a) * longe, -0.06 + Math.cos(a) * longe], [Math.sin(a + largo) * 0.115, -0.06 + Math.cos(a + largo) * 0.115]].reverse(), cor), sol = desenho(x + 4e-3, [...Array.from({ length: 9 }, (_, i) => [Math.cos(i / 8 * Math.PI) * 0.1, -0.06 + Math.sin(i / 8 * Math.PI) * 0.1])], "#ffcf6a");
    return sol.material.emissive.set("#c9781a"), sol.material.emissiveIntensity = 0.45, sol.name = "pedra", junta([-1.32, -0.66, 0, 0.66, 1.32].map((a) => raio(a, 0.2, Math.abs(a) > 1 ? 0.225 : a ? 0.25 : 0.285, "#e9b45a")), [-0.99, -0.33, 0.33, 0.99].map((a) => raio(a, 0.13, 0.2, "#f0d6a8")), sol, desenho(x, [[-0.225, -0.06], [0.225, -0.06], [0.215, -0.06 - 0.028], [-0.215, -0.06 - 0.028]], "#b98a35"), [[0.17, -0.12], [0.12, -0.16]].map(([w, y]) => desenho(x - 8e-3, [[-w, y], [w, y], [w - 0.02, y - 0.014], [-w + 0.02, y - 0.014]], "#e4a98f")));
  }
});
function machadinhaDeLenha() {
  let cunha = [[-0.035, 0.33499999999999996], [0.02, 0.33999999999999997], [0.09, 0.35], [0.132, 0.374], [0.142, 0.31], [0.128, 0.23399999999999999], [0.08, 0.26], [0.02, 0.262], [-0.035, 0.265]], ferro = pinta(lamina(cunha, cunha.map(([x, y]) => x > 0.1 ? [0.098, 0.3 + (y - 0.3) * 0.7] : [x, y]), 0.021), "#6d757b", { feito: "metal", sombra: (v) => v.x > 0.1 ? 1.5 : 0.92, mancha: 0.06 });
  return junta(galho([V2(-0.012, -0.13), V2(0.01, -0.06), V2(2e-3, 0.08), V2(-3e-3, 0.22), V2(0, 0.3 + 0.06)], (k) => k < 0.14 ? 0.025 - k * 0.045 : 0.0185, "#b98a58", 6), ferro, poe(galho([V2(0, 0), V2(0.028, -0.04), V2(8e-3, -0.075), V2(-0.02, -0.035), V2(0, 0)], () => 45e-4, "#b59a6c", 4), 4e-3, -0.1, 0.012));
}
function lancaDeColheita() {
  let fora = [[0.02, 0.84], [0.05, 0.96], [0.048, 1.1], [0.01, 1.24], [-0.075, 1.3599999999999999]], dentro = [[-0.032, 0.86 + 0.36], [-0.016, 0.86 + 0.24], [-0.014, 0.86 + 0.1], [-0.02, 0.86 - 0.02]], a = [...fora, ...dentro], m = a.map(([x, v], i) => i < 5 ? [x - 0.026, v - (i === 4 ? 0.04 : 0)] : [x + 6e-3, v]);
  return junta(galho([V2(6e-3, -0.72), V2(-8e-3, -0.3), V2(0.01, 0.15), V2(-6e-3, 0.55), V2(0, 0.86)], () => 0.0195, "#a98456", 6), pinta(lamina(a, m, 0.011), "#8e979c", { feito: "metal", sombra: fio(0.86, 0.86 + 0.5), mancha: 0.06 }), poe(empunha(-0.075, 0.075, 0.0245, "#c2a56e"), 0, 0.86 - 0.075), empunha(-0.1, 0.08, 0.0215, "#8a7a5c"), poe(tira(0.12, "#c2a56e"), 0.016, 0.86 - 0.14, 0.016, 0.35));
}
function lancaDoPasso() {
  let folha2 = [[0.018, 0.9], [0.05, 0.9500000000000001], [0.07, 1.04], [0.052, 1.1800000000000002], [0, 1.34], [-0.052, 1.1800000000000002], [-0.07, 1.04], [-0.05, 0.9500000000000001], [-0.018, 0.9]], asa2 = (s) => {
    let p = [[0.012 * s, 0.87], [0.07 * s, 0.895], [0.115 * s, 0.9550000000000001], [0.085 * s, 0.87], [0.02 * s, 0.835]];
    return pinta(lamina(p, p.map(([x, v]) => [x * 0.94, 0.9 - 0.02 + (v - 0.9 + 0.02) * 0.7]), 0.01), "#c4ccd0", { feito: "metal" });
  }, flamula = pinta(lamina([[0.02, 0.9 - 0.08], [0.2, 0.9 - 0.105], [0.155, 0.9 - 0.15], [0.21, 0.9 - 0.2], [0.02, 0.9 - 0.215]], [[0.022, 0.9 - 0.084], [0.196, 0.9 - 0.107], [0.151, 0.9 - 0.15], [0.204, 0.9 - 0.198], [0.022, 0.9 - 0.211]], 4e-3), "#34506f", { feito: "couro" });
  return junta(cabo(-0.72, 0.9, 0.0195, "#4a3428"), pinta(lamina(folha2, folha2.map(([x, v]) => [x * 0.24, 0.9 + (v - 0.9) * 0.88]), 0.018), "#c4ccd0", { feito: "metal", sombra: fio(0.9, 0.9 + 0.44), mancha: 0.02 }), poe(pinta(new THREE2.BoxGeometry(0.015, 0.2, 0.038), "#34506f", { feito: "metal" }), 0, 0.9 + 0.13), asa2(1), asa2(-1), flamula, anel(0.9 - 0.045, 0.027, 0.07, "#c4ccd0"), anel(0.9 - 0.225, 0.0235, 0.022, "#c4ccd0"), empunha(-0.12, 0.1, 0.022, "#34506f"), empunha(0.2, 0.4, 0.022, "#34506f"), anel(-0.735, 0.026, 0.07, "#c4ccd0"));
}
function bestaDeMateiro() {
  let coronha = pinta(pilha([[-0.28, roda(4, 0.03, 0.05, Math.PI / 4)], [-0.15, roda(4, 0.026, 0.034, Math.PI / 4)], [0.02, roda(4, 0.028, 0.03, Math.PI / 4)], [0.38, roda(4, 0.025, 0.028, Math.PI / 4)]]), "#a98456", { mancha: 0.1 }), ramo = galho([V2(-0.27, 0.25), V2(-0.17, 0.325), V2(0, 0.352), V2(0.17, 0.325), V2(0.27, 0.25)], (k) => 0.021 - 0.011 * Math.abs(k - 0.5) * 2, "#6f4f34", 6), linha = new THREE2.Line(new THREE2.BufferGeometry().setFromPoints([V2(-0.268, 0.252, 4e-3), V2(0, 0.12, 0.032), V2(0.268, 0.252, 4e-3)]), new THREE2.LineBasicMaterial({ color: "#d8c79c" }));
  linha.frustumCulled = !1;
  let virote = junta(cabo(0.09, 0.38, 8e-3, "#d9c49a", 5), pinta(pilha([[0.37, roda(4, 0.017)], [0.45, roda(4, 1e-3)]]), ACO));
  virote.position.z = 0.032;
  let laco = [0.6, -0.6].map((a) => poe(empunha(-0.045, 0.045, 85e-4, "#c2a56e"), 0, 0.35, 0.026, a));
  return junta(coronha, ramo, linha, virote, laco, poe(empunha(-0.02, 0.02, 0.034, "#c2a56e"), 0, 0.315), poe(pinta(pilha([[-0.05, roda(4, 8e-3)], [0.03, roda(4, 8e-3)]]), PAU_ESCURO), 0, 0, -0.043));
}
var escudoDaGuarda = () => placa(roda(16, 0.26, 0.26, Math.PI / 16), {
  cores: ["#8d969c", "#5a4030"],
  aro: "#565e65",
  emblema: (x) => junta(desenho(x - 8e-3, [[-0.215, 0.115], [-0.12, 0.115], [0, -0.03], [0.12, 0.115], [0.215, 0.115], [0.235, 0.05], [0.15, 0.05], [0, -0.13], [-0.15, 0.05], [-0.235, 0.05]], "#34506f"), poe(pinta(new THREE2.IcosahedronGeometry(0.036, 0), "#c4ccd0", { feito: "metal" }), x + 2e-3, 0.075, 0), [[0, -0.19], [0.15, -0.13], [-0.15, -0.13]].map(([z, y]) => poe(pinta(new THREE2.IcosahedronGeometry(0.016, 0), "#c4ccd0", { feito: "metal" }), x - 6e-3, y, z)))
});

// pagina/elenco.js
var TRAJES = {
  feiticeira: {
    partida: { nome: "Manto de folhas", arquivo: "feiticeira", tipo: "partida", saia: 0.052 },
    viagem: { nome: "Capa de viagem", arquivo: "feiticeira-viagem", tipo: "leve", saia: 0.052, fino: 0.45, segue: 0.92 },
    casca: { nome: "Armadura de casca", arquivo: "feiticeira-casca", tipo: "media" },
    geada: { nome: "Armadura de geada", arquivo: "feiticeira-geada", tipo: "pesada", saia: 0.052 },
    brasas: { nome: "Manto das brasas", arquivo: "feiticeira-brasas", tipo: "reliquia", saia: 0.052 }
  },
  cavaleiro: {
    partida: { nome: "Cota de malha", arquivo: "cavaleiro", tipo: "partida" },
    couro: { nome: "Couro de ca\xE7a", arquivo: "cavaleiro-couro", tipo: "leve" },
    escamas: { nome: "Escamas do lago", arquivo: "cavaleiro-escamas", tipo: "media" },
    placas: { nome: "Placas do Sino", arquivo: "cavaleiro-placas", tipo: "pesada" },
    sino: { nome: "Armadura do Sino Antigo", arquivo: "cavaleiro-sino", tipo: "reliquia" }
  },
  cacador: {
    partida: { nome: "Gib\xE3o do brejo", arquivo: "cacador", tipo: "partida" },
    junco: { nome: "Capa de junco", arquivo: "cacador-junco", tipo: "leve" },
    enguia: { nome: "Couro de enguia", arquivo: "cacador-enguia", tipo: "media" },
    carapaca: { nome: "Carapa\xE7a do brejo", arquivo: "cacador-carapaca", tipo: "pesada" },
    bruma: { nome: "Manto da bruma", arquivo: "cacador-bruma", tipo: "reliquia" }
  },
  barda: {
    partida: { nome: "Traje de estrada", arquivo: "barda", tipo: "partida" },
    festa: { nome: "Traje de festa", arquivo: "barda-festa", tipo: "leve", saia: 0.052, manga: 1.3, largo: 1.3 },
    saltimbanco: { nome: "Brigantina de saltimbanco", arquivo: "barda-saltimbanco", tipo: "media" },
    latao: { nome: "Coura\xE7a de lat\xE3o rosado", arquivo: "barda-latao", tipo: "pesada" },
    alvorada: { nome: "Plumas da alvorada", arquivo: "barda-alvorada", tipo: "reliquia" }
  },
  curandeira: {
    partida: { nome: "Avental de ervas", arquivo: "curandeira", tipo: "partida", saia: 0.052 },
    colheita: { nome: "Vestes de colheita", arquivo: "curandeira-colheita", tipo: "leve", saia: 0.052 },
    boticaria: { nome: "Casaco de botic\xE1ria", arquivo: "curandeira-boticaria", tipo: "media", saia: 0.052 },
    misericordia: { nome: "Placas da miseric\xF3rdia", arquivo: "curandeira-misericordia", tipo: "pesada", saia: 0.052, fino: 0.45 },
    prata: { nome: "Manto do sino de prata", arquivo: "curandeira-prata", tipo: "reliquia", saia: 0.052, manga: !0 }
  },
  tanque: {
    partida: { nome: "Gib\xE3o de pedreira", arquivo: "tanque", tipo: "partida" },
    peles: { nome: "Peles da serra", arquivo: "tanque-peles", tipo: "leve" },
    elos: { nome: "Cota de elos grossos", arquivo: "tanque-elos", tipo: "media" },
    muralha: { nome: "Armadura da muralha", arquivo: "tanque-muralha", tipo: "pesada", braco: 1.35 },
    granito: { nome: "Granito vivo", arquivo: "tanque-granito", tipo: "reliquia" }
  },
  mago: {
    partida: { nome: "T\xFAnica de n\xE9voa", arquivo: "mago", tipo: "partida", saia: 0.052 },
    estudo: { nome: "Roup\xE3o de estudo", arquivo: "mago-estudo", tipo: "leve", saia: 0.052, fino: 0.3 },
    astronomo: { nome: "Casaco de astr\xF4nomo", arquivo: "mago-astronomo", tipo: "media", saia: 0.052 },
    mare: { nome: "Placas da mar\xE9", arquivo: "mago-mare", tipo: "pesada", saia: 0.052 },
    inverno: { nome: "V\xE9u do inverno", arquivo: "mago-inverno", tipo: "reliquia", saia: 0.052, manga: 1.3 }
  },
  cavaleira: {
    partida: { nome: "Loriga de lanceira", arquivo: "cavaleira", tipo: "partida" },
    batedora: { nome: "Couro de batedora", arquivo: "cavaleira-batedora", tipo: "leve" },
    brigantina: { nome: "Brigantina azul", arquivo: "cavaleira-brigantina", tipo: "media" },
    trigal: { nome: "Placas do Trigal", arquivo: "cavaleira-trigal", tipo: "pesada" },
    meiodia: { nome: "Armadura do meio-dia", arquivo: "cavaleira-meiodia", tipo: "reliquia" }
  },
  besteiro: {
    partida: { nome: "Colete de mateiro", arquivo: "besteiro", tipo: "partida" },
    folhagem: { nome: "Capa de folhagem", arquivo: "besteiro-folhagem", tipo: "leve" },
    javali: { nome: "Couro de javali", arquivo: "besteiro-javali", tipo: "media" },
    tronco: { nome: "Tronco oco", arquivo: "besteiro-tronco", tipo: "pesada" },
    cobre: { nome: "Cobre vivo", arquivo: "besteiro-cobre", tipo: "reliquia" }
  },
  monge: {
    partida: { nome: "H\xE1bito do claustro", arquivo: "monge", tipo: "partida", saia: 0.052 },
    peregrino: { nome: "Faixas de peregrino", arquivo: "monge-peregrino", tipo: "leve", saia: 0.052 },
    claustro: { nome: "Casaco do claustro", arquivo: "monge-claustro", tipo: "media", saia: 0.052 },
    bronze: { nome: "Casca de bronze", arquivo: "monge-bronze", tipo: "pesada" },
    coruja: { nome: "Vig\xEDlia da coruja", arquivo: "monge-coruja", tipo: "reliquia", saia: 0.052 }
  }
};

// pagina/elmos.js
var elmos_exports = {};
__export(elmos_exports, {
  chapeu: () => chapeu,
  coroa: () => coroa,
  diadema: () => diadema,
  elmo: () => elmo,
  elmoSino: () => elmoSino,
  gorro: () => gorro
});
import * as THREE3 from "three";
var N = 16, giro = (i) => i / N * Math.PI * 2, rosto = (i) => Math.min(giro(i), Math.PI * 2 - giro(i));
function molde({ box, pontos }) {
  let c = box.getCenter(V2()), h = box.max.y - box.min.y, volta = (y) => {
    let r = new Array(N).fill(0);
    for (let i = 0; i < pontos.length; i += 3) {
      if (Math.abs(pontos[i + 1] - y) > h * 0.09) continue;
      let [x, z] = [pontos[i] - c.x, pontos[i + 2] - c.z], k = Math.round((Math.atan2(z, x) + Math.PI * 2) % (Math.PI * 2) / (Math.PI * 2) * N) % N;
      r[k] = Math.max(r[k], Math.hypot(x, z));
    }
    let meio = [...r].sort((a, b) => a - b)[Math.floor(N * 0.55)] || h * 0.4, liso = r.map((v) => Math.min(Math.max(v, meio * 0.8), meio * 1.14));
    return liso.map((v, i) => Math.max(v * 0.9, (liso[(i + N - 1) % N] + v * 2 + liso[(i + 1) % N]) / 4));
  }, anel2 = (y, folga, k = 1, so = () => !0) => volta(y).map((r, i) => so(i) ? [c.x + Math.cos(giro(i)) * (r + folga) * k, y, c.z + Math.sin(giro(i)) * (r + folga) * k] : null), cupula = (y, folga, alto, perfil) => {
    let base = volta(y);
    return perfil.map(([t, k]) => base.map((r, i) => [c.x + Math.cos(giro(i)) * (r + folga) * k, y + alto * t, c.z + Math.sin(giro(i)) * (r + folga) * k]));
  }, fora = (y, i, folga) => {
    let r = volta(y)[i] + folga;
    return V2(c.x + Math.cos(giro(i)) * r, y, c.z + Math.sin(giro(i)) * r);
  };
  return { c, h, topo: box.max.y, anel: anel2, cupula, fora };
}
function casca(rings, cor, mais) {
  let pos = [];
  for (let r = 1; r < rings.length; r++)
    for (let i = 0; i < N; i++) {
      let j = (i + 1) % N, [a, b, e, f] = [rings[r - 1][i], rings[r - 1][j], rings[r][i], rings[r][j]];
      a && b && e && f && pos.push(...a, ...b, ...e, ...b, ...f, ...e);
    }
  let g = new THREE3.BufferGeometry();
  return g.setAttribute("position", new THREE3.Float32BufferAttribute(pos, 3)), pinta(g, cor, mais);
}
var junta2 = (...os) => {
  let g = new THREE3.Group();
  return g.add(...os.flat()), g;
}, rebite = (p, r = 0.012, cor = "#c4ccd0") => {
  let m = pinta(new THREE3.IcosahedronGeometry(r, 0), cor, { feito: "metal" });
  return m.position.copy(p), m;
}, faixa = (m, y, alto, folga, cor, mais) => casca([m.anel(y - alto / 2, folga), m.anel(y - alto / 4, folga + 0.011), m.anel(y + alto / 4, folga + 0.011), m.anel(y + alto / 2, folga)], cor, mais), orla = (m, y, folga, abre, r, cor) => galho(Array.from({ length: N + 1 }, (_, i) => i % N).filter((i) => rosto(i) >= abre).sort((a, b) => a - b).map((i) => m.fora(y, i, folga)), () => r, cor, 5);
function nasal(m, y, alto, cor) {
  let g = lamina([[-0.026, 0], [0.026, 0], [0.015, -alto * 0.8], [0, -alto], [-0.015, -alto * 0.8]], [[-0.012, -4e-3], [0.012, -4e-3], [7e-3, -alto * 0.76], [0, -alto * 0.9], [-7e-3, -alto * 0.76]], 0.011), o = pinta(g, cor);
  return o.rotation.y = Math.PI / 2, o.position.copy(m.fora(y, 0, 0.024)), o;
}
var REDONDO = [[0, 1], [0.26, 0.98], [0.52, 0.87], [0.76, 0.66], [0.93, 0.36], [1, 0.03]];
function elmo(cab) {
  let m = molde(cab), y = m.topo - m.h * 0.66, alto = m.topo - y + 0.035, placa2 = (i) => rosto(i) > 0.95 && rosto(i) < 2.4;
  return junta2(
    casca(m.cupula(y, 0.022, alto, REDONDO), ACO, { sombra: (v) => 0.72 + 0.34 * ((v.y - y) / alto) }),
    faixa(m, y + 0.012, 0.055, 0.02, BRONZE),
    casca([m.anel(y + 0.01, 0.027, 1, placa2), m.anel(y - m.h * 0.18, 0.03, 1, placa2), m.anel(y - m.h * 0.34, 0.026, 1, placa2)], COURO, { sombra: (v) => 0.78 + 0.5 * ((v.y - y) / m.h + 0.34) }),
    orla(m, y - m.h * 0.34, 0.028, 0.95, 0.011, COURO),
    nasal(m, y, m.h * 0.26, BRONZE),
    [2, 5, 8, 11, 14].map((i) => rebite(m.fora(y + 0.012, i, 0.033)))
  );
}
function elmoSino(cab) {
  let m = molde(cab), y = m.topo - m.h * 0.64, alto = m.topo - y + 0.05, fecha = (abre) => (i) => rosto(i) >= abre, baixo2 = y - m.h * 0.52, borda = [3, N - 3].map((i) => galho([m.fora(y, i, 0.026), m.fora(y - m.h * 0.26, i, 0.028), m.fora(baixo2, i, 0.05)], () => 0.0125, BRONZE, 5)), topo = V2(m.c.x, y + alto, m.c.z);
  return junta2(
    casca(m.cupula(y, 0.026, alto, [[0, 1], [0.2, 0.985], [0.42, 0.9], [0.64, 0.74], [0.83, 0.5], [0.95, 0.26], [1, 0.08]]), FERRO, { sombra: (v) => 0.86 + 0.42 * ((v.y - y) / alto) }),
    casca([m.anel(y + 0.01, 0.024, 1, fecha(1)), m.anel(y - m.h * 0.2, 0.024, 1, fecha(1)), m.anel(y - m.h * 0.38, 0.032, 1, fecha(1)), m.anel(baixo2, 0.052, 1, fecha(1))], FERRO, { sombra: (v) => 0.84 + 0.3 * ((v.y - baixo2) / (y - baixo2)) }),
    faixa(m, y + 0.015, 0.06, 0.024, BRONZE),
    orla(m, baixo2, 0.052, 1, 0.014, BRONZE),
    borda,
    nasal(m, y, m.h * 0.3, BRONZE),
    // Four ribs up to the knob, as on a bell.
    [2, 6, 10, 14].map((i) => galho(m.cupula(y, 0.03, alto, [[0.06, 1], [0.42, 0.91], [0.64, 0.75], [0.83, 0.51], [0.98, 0.16]]).map((r) => V2(...r[i])), () => 95e-4, BRONZE, 4)),
    rebite(topo.clone().add(V2(0, 5e-3, 0)), 0.036, BRONZE),
    rebite(topo.clone().add(V2(0, 0.045, 0)), 0.02, "#d09a4c"),
    [1, 4, 7, 9, 12, 15].map((i) => rebite(m.fora(y + 0.015, i, 0.037)))
  );
}
function gorro(cab) {
  let m = molde(cab), y = m.topo - m.h * 0.47, alto = m.topo - y + 0.03, mechas = [], dado3 = (n) => Math.abs(Math.sin(n * 91.7) * 43.7) % 1;
  for (let fila2 = 0; fila2 < 3; fila2++)
    for (let i = 0; i < 22; i++) {
      let a = (i + fila2 * 0.5) / 22 * Math.PI * 2, k = Math.round(a / (Math.PI * 2) * N) % N, p = m.fora(y, k, 0.016 + (fila2 === 1 ? 0.016 : 4e-3));
      p.y = y + (1 - fila2) * m.h * 0.085;
      let l = 0.044 + dado3(i + fila2 * 31) * 0.02, g = new THREE3.ConeGeometry(0.03, l, 4).translate(0, l * 0.32, 0), tufo = pinta(g, ["#6b4c37", "#5a3f2e", "#4d3527"][fila2], { feito: "couro", mancha: 0.16 });
      tufo.position.copy(p), tufo.rotation.set(0, -a, -(1.9 + fila2 * 0.42 + dado3(i * 3 + fila2) * 0.35), "YXZ"), mechas.push(tufo);
    }
  return junta2(casca(m.cupula(y, 0.018, alto, REDONDO), "#46593f", { feito: "couro", passo: 0.75, sombra: (v) => 0.76 + 0.3 * ((v.y - y) / alto) }), faixa(m, y, 0.09, 0.012, "#4d3527", { feito: "couro" }), mechas);
}
function coroa(cab) {
  let m = molde(cab), y = m.topo - m.h * 0.56, g = junta2(faixa(m, y, 0.05, 6e-3, "#6b4a33"));
  for (let [i, s] of [[3, 1], [N - 3, -1]]) {
    let b = m.fora(y, i, 8e-3), p = (x, up, z) => b.clone().add(V2(x, up, z * s));
    g.add(galho([b, p(-0.03, 0.09, 0.05), p(-0.02, 0.19, 0.07), p(0.03, 0.27, 0.05)], (k) => 0.021 - 0.018 * k, "#c9b48c", 5), galho([p(-0.03, 0.09, 0.05), p(-0.08, 0.15, 0.09), p(-0.09, 0.2, 0.1)], (k) => 0.014 - 0.012 * k, "#c9b48c", 5), galho([p(-0.022, 0.17, 0.07), p(-0.06, 0.23, 0.08), p(-0.07, 0.27, 0.075)], (k) => 0.011 - 9e-3 * k, "#c9b48c", 5));
  }
  let frente = m.fora(y - 0.012, 0, 0.018);
  for (let [a, l] of [[0.55, 0.072], [0, 0.098], [-0.55, 0.072]]) {
    let folha2 = pinta(new THREE3.ConeGeometry(0.024, l, 4).scale(0.35, 1, 1).translate(0, l / 2, 0), "#b85c2a", { feito: "couro" });
    folha2.position.copy(frente), folha2.rotation.x = a, g.add(folha2);
  }
  return g;
}
function diadema(cab) {
  let m = molde(cab), y = m.topo - m.h * 0.56, gelo2 = { feito: "metal", brilho: { emissive: "#1c5f92", emissiveIntensity: 0.4 } }, g = junta2(faixa(m, y, 0.034, 4e-3, "#a9b6bf", { feito: "metal" }));
  for (let [i, l] of [[-3, 0.05], [-2, 0.072], [-1, 0.1], [0, 0.15], [1, 0.1], [2, 0.072], [3, 0.05]]) {
    let k = (i + N) % N, p = pinta(new THREE3.CylinderGeometry(2e-3, 0.021, l, 5).translate(0, l / 2, 0), i ? "#93cbe6" : "#7fc4e6", gelo2);
    p.position.copy(m.fora(y + 8e-3, k, 0.01)), p.rotation.set(Math.sin(giro(k)) * 0.16, 0, -Math.cos(giro(k)) * 0.14), g.add(p);
  }
  let gema = pinta(new THREE3.OctahedronGeometry(0.024).scale(0.6, 1.3, 1), "#2f63b8", { feito: "metal", brilho: { emissive: "#12306e", emissiveIntensity: 0.6 } });
  return gema.position.copy(m.fora(y, 0, 0.018)), g.add(gema), g;
}
function chapeu(cab) {
  let m = molde(cab), y = m.topo - m.h * 0.34, base = m.anel(y, 0.012).map(([x, , z]) => [x - m.c.x, z - m.c.z]), ring = (k, up, back = 0, aba = 0) => base.map(([x, z], i) => [m.c.x + x * k - back * m.h, y + up * m.h + x * k * 0.11 + (i % 2 ? aba : -aba) * m.h, m.c.z + z * k]), couro = { feito: "couro", passo: 0.75, mancha: 0.07 }, g = junta2(
    casca([ring(1.95, -0.1, 0, 0.018), ring(1.55, 0), ring(1.04, 0.02)], "#6f4d37", couro),
    casca([ring(1.95, -0.1, 0, 0.018), ring(1, -0.03)], "#4d3426", couro),
    casca([ring(1.06, 0), ring(1, 0.2)], "#c18a35", couro),
    casca([ring(1, 0.2), ring(0.82, 0.52, 0.03), ring(0.58, 0.96, 0.1), ring(0.37, 1.3, 0.26), ring(0.2, 1.5, 0.5), ring(0.02, 1.44, 0.82)], "#6f4d37", couro)
  );
  for (let [a, l] of [[0.5, 0.15], [0, 0.18], [-0.5, 0.15]]) {
    let folha2 = pinta(new THREE3.ConeGeometry(0.036, l, 4).scale(1, 1, 0.35).translate(0, l / 2, 0), "#b85c2a", couro);
    folha2.position.copy(m.fora(y + m.h * 0.06, 3, 0.02)), folha2.rotation.set(0.25, 0, a), g.add(folha2);
  }
  return g;
}

// pagina/maos.js
import * as THREE4 from "three";
var rad2 = Math.PI / 180, GESTO = {
  aberta: [2, 6, 10, 16, 8, 9],
  ordem: [0, 16, 26, 36, 14, 6],
  palma: [-4, -2, -2, 0, 4, 7],
  pede: [14, 20, 26, 34, 6, 8],
  calma: [26, 34, 42, 50, 22, 4],
  aponta: [0, 88, 96, 100, 58, 2],
  garra: [44, 40, 42, 48, 34, 14],
  fecha: [84, 88, 92, 96, 60, 2]
};
function mao({ L, W, cor, dentro = 1, unhas = !1, longos = 1 }) {
  let g = new THREE4.Group(), tom = (y0, y1) => (v) => 0.94 + 0.18 * Math.min(1, Math.max(0, (v.y - y0) / (y1 - y0))), faz2 = (rings) => pinta(pilha(rings), cor, { feito: "papel", mancha: 0.03, passo: 0.6, sombra: tom(rings[0][0], rings.at(-1)[0]) });
  g.add(faz2([[-0.12 * L, roda(7, 0.3 * W, 0.24 * W)], [0.06 * L, roda(7, 0.36 * W, 0.25 * W)], [0.34 * L, roda(7, 0.5 * W, 0.24 * W, 0.2)], [0.6 * L, roda(7, 0.49 * W, 0.19 * W, 0.2)], [0.68 * L, roda(7, 0.42 * W, 0.12 * W, 0.2)]]));
  let dedo = (x, y, comprido, r, partes) => {
    let juntas = [], em = g, raio = r;
    return partes.forEach((k, i) => {
      let j = new THREE4.Group(), l = comprido * k, fim = i === partes.length - 1, menor = fim ? unhas ? 0.02 : 0.6 : 0.9;
      j.position.set(i ? 0 : x, i ? comprido * partes[i - 1] : y, 0), j.add(faz2(fim ? [[-0.25 * raio, roda(5, raio * 0.9)], [l * 0.62, roda(5, raio * (unhas ? 0.6 : 0.94))], [l * (unhas ? 1.35 : 1), roda(5, raio * menor)]] : [[-0.25 * raio, roda(5, raio * 0.94)], [l * 0.5, roda(5, raio)], [l + 0.1 * raio, roda(5, raio * menor)]])), em.add(j), juntas.push(j), em = j, raio *= 0.9;
    }), juntas;
  }, quatro = [[0.35, 0.62], [0.12, 0.7], [-0.12, 0.65], [-0.34, 0.5]].map(([x, c], i) => dedo(x * W, (0.62 - Math.abs(i - 1.2) * 0.03) * L, c * L * longos, 0.125 * W, [0.44, 0.32, 0.24])), polegar = dedo(0.4 * W, 0.16 * L, 0.62 * L * longos, 0.145 * W, [0.52, 0.48]);
  return g.userData.posa = (c) => {
    quatro.forEach((js, i) => js.forEach((j, k) => j.rotation.set(dentro * c[i] * [0.42, 0.62, 0.42][k] * 1 * rad2, 0, (k ? 0 : (i - 1.5) * c[5]) * rad2))), polegar.forEach((j, k) => j.rotation.set(dentro * (k ? c[4] : c[4] * 0.5 + 14) * rad2, 0, (k ? 14 : -52 + c[4] * 0.35) * rad2));
  }, g.userData.posa(GESTO.aberta), g;
}

// pagina/bonecos.js
var V3 = (x = 0, y = 0, z = 0) => new THREE5.Vector3(x, y, z), Q2 = () => new THREE5.Quaternion(), NOMES = ["pronto", "arma", "golpe", "fim", "defende", "gesto", "apanha", "vence"], OMBRO = { arma: { rn: [-0.5, 1.56, 0.16], rd: [0.42, 0.9, 0.08] }, vence: { rn: [-0.36, 1.16, 0.3], rd: [-0.36, 0.93, 0.06] } }, AO_LADO = { arma: { rn: [-0.5, 1.56, 0.16], rd: [0.6, 0.79, 0.08] }, vence: OMBRO.vence }, A = armas_exports, uma = (nome, faz2, alcance, mais) => ({ nome, faz: faz2, chaves: CHAVES, alcance, ...mais }), pesada = (nome, faz2, alcance, mais) => ({ nome, faz: faz2, chaves: PESADA, duas: !0, vira: "chapa", alcance, ...mais }), vara2 = (nome, faz2, mais) => ({ nome, faz: faz2, chaves: CAJADO, duas: !0, vira: "garfo", corre: !0, tiro: "arcano", ...mais }), arco2 = (nome, como2, mais) => ({ nome, faz: () => A.arco(como2), chaves: ARCO, duas: !0, esquerda: !0, tiro: "flecha", ...mais }), sino = (nome, faz2, mais) => ({ nome, faz: faz2, chaves: TOQUE, duas: !0, tiro: "devocao", ...mais }), livro2 = (nome, como2, mais) => ({ nome, faz: () => A.livro(como2), chaves: LIVRO, duas: !0, esquerda: !0, livro: !0, tiro: "arcano", ...mais }), ARMAS = {
  espada_de_feira: uma("Espada de Feira", A.espada, 1.12, { muda: AO_LADO }),
  alfanje_gasto: uma("Alfanje Gasto", A.alfanje, 1.15, { muda: AO_LADO }),
  malho_de_ferrador: uma("Malho de Ferrador", A.malho, 1.05, { muda: OMBRO }),
  espada_longa_da_guarda: uma("Espada Longa da Guarda", A.espadaLonga, 1.3, { boa: 1 }),
  machado_dentado: uma("Machado Dentado", A.machado, 1.05, { boa: 1, muda: OMBRO }),
  montante: pesada("Montante de Ferro", A.espadao, 1.4, { boa: 1, novo: !0 }),
  machado_de_guerra: pesada("Machado de Guerra", A.machadao, 1.25, { boa: 2, novo: !0 }),
  montante_do_passo: pesada("Montante do Passo", () => A.espadao({ gelo: !0 }), 1.45, { boa: 2 }),
  ticao_de_baltazar: uma("Ti\xE7\xE3o de Baltazar", A.ticao, 1.1, { boa: 3, muda: OMBRO }),
  arco_de_teixo: arco2("Arco de Teixo", { cor: "#8c4a30" }),
  funda_de_pastor: { nome: "Funda de Pastor", faz: A.funda, chaves: TOQUE, duas: !0, tiro: "pedra" },
  par_de_adagas: uma("Par de Adagas", A.adaga, 0.95, { duas: !0, par: "adaga", muda: AO_LADO }),
  lanca_de_caca: { nome: "Lan\xE7a de Ca\xE7a", faz: A.lanca, chaves: LANCA, duas: !0, vira: "chapa", corre: !0, alcance: 1.75, boa: 1 },
  arco_composto: arco2("Arco Composto", { cor: "#4a342b", pontas: "#eadfc4", volta: 0.055, faixas: [0.17, 0.3] }, { boa: 1 }),
  besta_de_manivela: { nome: "Besta de Manivela", faz: A.besta, chaves: BESTA, duas: !0, vira: "topo", tiro: "flecha", boa: 2 },
  arco_de_nuno: arco2("Arco de Nuno", { cor: "#c2a578", pontas: "#d9c8a0", volta: 0.03, fita: "#6f9cb5" }, { boa: 3 }),
  cartilha_de_feiticos: livro2("Cartilha de Feiti\xE7os", { capa: "#4f7d94" }),
  varinha_de_aveleira: { nome: "Varinha de Aveleira", faz: A.varinha, chaves: CHAVES, muda: AO_LADO, tiro: "arcano" },
  cajado_nodoso: vara2("Cajado Nodoso", A.cajadoNodoso),
  cajado_de_vidro: vara2("Cajado de Vidro-da-Serra", A.cajadoVidro, { boa: 1 }),
  grimorio_do_moleiro: livro2("Grim\xF3rio do Moleiro", { capa: "#cdbb96", fecho: "#a5762f" }, { boa: 1 }),
  cajado_de_ambar: vara2("Cajado de \xC2mbar", A.cajado, { boa: 2 }),
  cajado_de_gelo: vara2("Cajado de Gelo", A.cajadoGelo, { boa: 2, novo: !0 }),
  cajado_de_hilda: vara2("Cajado de Hilda", A.cajadoHilda, { boa: 3 }),
  sineta_de_capela: sino("Sineta de Capela", A.sineta),
  bordao_de_peregrino: vara2("Bord\xE3o de Peregrino", A.bordao, { tiro: void 0, alcance: 1.35 }),
  turibulo: sino("Tur\xEDbulo", A.turibulo, { pende: { golpe: [0.9, -0.42, 0.05], arma: [-0.3, -0.9, 0.32], vence: [-0.12, -0.97, 0.22], fim: [0.6, -0.8, 0.05], apanha: [-0.4, -0.9, 0.05] } }),
  sino_de_bronze: sino("Sino de Bronze", A.sinoDeBronze, { boa: 1 }),
  cetro_da_romaria: uma("Cetro da Romaria", A.cetro, 1.1, { boa: 1, muda: OMBRO }),
  alaude: { nome: "Ala\xFAde de Estrada", faz: A.alaude, chaves: ALAUDE, duas: !0, vira: "chapa", atras: 0.05, tiro: "devocao", boa: 1, novo: !0 },
  carrilhao_de_viagem: sino("Carrilh\xE3o de Viagem", A.carrilhao, { boa: 2 }),
  sineta_de_tobias: sino("Sineta de Tobias", () => A.sineta({ cor: "#c3ccd2", pau: "#6b3f2a", fio: !0 }), { boa: 3 }),
  machado_de_alda: uma("Machado da Alda", A.machadoDaAlda, 1.08, { boa: 3, muda: OMBRO, novo: !0 }),
  marreta_do_marreta_preta: pesada("Marreta do Marreta Preta", A.marreta, 1.3, { boa: 3, novo: !0 }),
  lanca_da_promessa: { nome: "Lan\xE7a da Promessa", faz: A.lancaDaPromessa, chaves: LANCA, duas: !0, vira: "chapa", corre: !0, alcance: 1.75, boa: 3, novo: !0 },
  besta_da_vigia: { nome: "Besta da Vigia", faz: A.bestaDaVigia, chaves: BESTA, duas: !0, vira: "topo", tiro: "flecha", boa: 3, novo: !0 },
  machadinha_de_lenha: uma("Machadinha de Lenha", A.machadinhaDeLenha, 0.98, { muda: AO_LADO, novo: !0 }),
  lanca_de_colheita: { nome: "Lan\xE7a de Colheita", faz: A.lancaDeColheita, chaves: LANCA, duas: !0, vira: "chapa", corre: !0, alcance: 1.75, novo: !0 },
  lanca_do_passo: { nome: "Lan\xE7a do Passo", faz: A.lancaDoPasso, chaves: LANCA, duas: !0, vira: "chapa", corre: !0, alcance: 1.8, boa: 2, novo: !0 },
  besta_de_mateiro: { nome: "Besta de Mateiro", faz: A.bestaDeMateiro, chaves: BESTA, duas: !0, vira: "topo", tiro: "flecha", novo: !0 },
  alaude_de_festa: { nome: "Ala\xFAde de Festa", faz: () => A.alaude({ bojo: "#3f6f7d", mesa: "#ecd9ac", braco: "#4a2f3a", festa: !0 }), chaves: ALAUDE, duas: !0, vira: "chapa", atras: 0.05, tiro: "devocao", boa: 1, novo: !0 }
}, GRUPOS = {
  "De perto": ["espada_de_feira", "alfanje_gasto", "machadinha_de_lenha", "lanca_de_colheita", "lanca_do_passo", "par_de_adagas", "malho_de_ferrador", "espada_longa_da_guarda", "machado_dentado", "cetro_da_romaria", "lanca_de_caca", "bordao_de_peregrino", "montante", "machado_de_guerra", "montante_do_passo", "ticao_de_baltazar", "machado_de_alda", "lanca_da_promessa", "marreta_do_marreta_preta"],
  "De longe": ["arco_de_teixo", "funda_de_pastor", "besta_de_mateiro", "arco_composto", "besta_de_manivela", "arco_de_nuno", "besta_da_vigia"],
  Magia: ["varinha_de_aveleira", "cartilha_de_feiticos", "cajado_nodoso", "cajado_de_vidro", "grimorio_do_moleiro", "cajado_de_ambar", "cajado_de_gelo", "cajado_de_hilda"],
  "Sinos e m\xFAsica": ["sineta_de_capela", "turibulo", "sino_de_bronze", "alaude", "alaude_de_festa", "carrilhao_de_viagem", "sineta_de_tobias"]
}, ESCUDOS = {
  broquel_de_tabua: { nome: "Broquel de T\xE1bua", faz: A.broquelTabua },
  broquel_da_alda: { nome: "Broquel da Alda", faz: A.escudoRedondo },
  escudo_da_serra: { nome: "Escudo da Serra", faz: A.escudoTorre, novo: !0 },
  escudo_da_guarda: { nome: "Escudo da Guarda", faz: A.escudoDaGuarda, novo: !0 },
  escudo_da_alvorada: { nome: "Escudo da Alvorada", faz: A.escudoDaAlvorada, novo: !0 }
}, DAS_CRIATURAS = {}, qual = (n) => ARMAS[n] ?? DAS_CRIATURAS[n], OUTROS = { adaga: A.adaga, orbe: A.orbe }, corpo_ = (nome, classe, povo, alto, pes, maos, elmos, arma2, escudo) => ({ nome, classe, povo, alto, pes, maos, frente: 0.05, cabeca: 0.62, elmos, arma: arma2, escudo }), GENTE = {
  feiticeira: corpo_("Feiticeira", "Mago", "Galhados", 1.5, 0.78, 0.9, { chapeu: "Chap\xE9u", coroa: "Coroa de galhos", diadema: "Diadema de gelo" }, "cajado_de_ambar"),
  cavaleiro: corpo_("Cavaleiro", "Cavaleiro", "Pedreiros", 1.42, 0.86, 0.92, { elmo: "Elmo", elmoSino: "Elmo do Sino", gorro: "Gorro de pele" }, "espada_longa_da_guarda", "broquel_da_alda"),
  cacador: corpo_("Ca\xE7ador", "Ca\xE7ador", "Brumeiros", 1.56, 0.8, 0.92, { gorro: "Gorro de pele", chapeu: "Chap\xE9u" }, "arco_composto"),
  barda: corpo_("Barda", "Bardo", "Penados", 1.5, 0.78, 0.9, {}, "alaude"),
  curandeira: corpo_("Curandeira", "Curandeiro", "Valeiros", 1.42, 0.76, 0.9, { chapeu: "Chap\xE9u", coroa: "Coroa de galhos" }, "sineta_de_capela"),
  tanque: corpo_("Guardi\xE3", "Tanque", "Pedreiros", 1.48, 0.86, 0.92, { elmo: "Elmo", elmoSino: "Elmo do Sino", gorro: "Gorro de pele" }, "malho_de_ferrador", "escudo_da_serra"),
  mago: corpo_("Mago", "Mago", "Brumeiros", 1.62, 0.78, 0.9, { chapeu: "Chap\xE9u", diadema: "Diadema de gelo" }, "grimorio_do_moleiro"),
  cavaleira: corpo_("Lanceira", "Cavaleiro", "Valeiros", 1.6, 0.8, 0.92, { elmo: "Elmo", elmoSino: "Elmo do Sino", diadema: "Diadema de gelo" }, "lanca_de_caca"),
  besteiro: corpo_("Besteiro", "Ca\xE7ador", "Galhados", 1.54, 0.8, 0.92, {}, "besta_de_manivela"),
  monge: corpo_("Monge", "Curandeiro", "Penados", 1.5, 0.8, 0.9, { gorro: "Gorro de pele", chapeu: "Chap\xE9u" }, "bordao_de_peregrino")
};
for (let [k, trajes] of Object.entries(TRAJES)) GENTE[k].trajes = trajes;
GENTE.feiticeira.trajes.geada && (GENTE.feiticeira.trajes.geada.esconde = (r, g, b) => r > g * 1.22 && r > b * 1.4);
for (let k of Object.keys(GENTE)) Object.keys(GENTE[k].trajes ?? {}).length || delete GENTE[k];
var ROSTO = { lado: 0.3, meio: 0.885 }, CARAS = ["firme", "grito", "dor", "alegria"], CARA = { arma: "firme", golpe: "grito", fim: "firme", defende: "firme", gesto: "grito", apanha: "dor", vence: "alegria" }, AJUSTE = /* @__PURE__ */ new Map([
  [CHAVES, { pronto: [-0.06, -0.05, 0.12], arma: [-0.16, 0.05, 0], defende: [-0.1, -0.07, 0.17], gesto: [-0.17, 0.06, 0], apanha: [-0.06, -0.05, 0.1], vence: [-0.12, 0, 0] }],
  [CAJADO, { arma: [-0.1, -0.02, 0.05], golpe: [0.03, -0.02, 0.16], gesto: [-0.2, 0.02, 0], apanha: [-0.1, 0, 0], vence: [-0.17, -0.02, 0], defende: [0.05, 0, 0.03] }],
  [LANCA, { gesto: [-0.2, 0.02, 0], apanha: [-0.1, 0, 0], vence: [-0.17, -0.02, 0], golpe: [0, -0.02, 0.1], arma: [0, -0.04, 0.08], fim: [0, 0, 0.06] }],
  [PESADA, { arma: [-0.12, 0, 0.06], gesto: [-0.16, 0.04, 0], apanha: [-0.08, -0.04, 0], vence: [-0.12, 0, 0] }],
  [BESTA, { gesto: [-0.18, 0.02, 0], apanha: [-0.1, -0.04, 0], vence: [-0.16, 0, 0], arma: [0.02, -0.06, 0.06], golpe: [0.02, -0.06, 0.06] }],
  [ARCO, {}],
  [TOQUE, { arma: [-0.15, -0.02, 0], gesto: [-0.16, 0.02, 0], vence: [-0.12, 0, 0], defende: [0.08, -0.03, 0.02] }],
  [LIVRO, { arma: [-0.17, -0.02, 0], gesto: [-0.18, 0.02, 0], vence: [-0.14, 0, 0], defende: [0.06, -0.12, 0.02] }],
  [ALAUDE, {}],
  [PUNHOS, { arma: [-0.1, 0.02, 0.06], gesto: [-0.1, 0.06, 0.1] }],
  [GESTOS, { arma: [-0.08, 0.02, 0.05], gesto: [-0.08, 0.04, 0.08] }]
]), BENTO = { peito: V3(-0.04, 1.416, 0), braco: 0.531, quadril: 0.945 }, guardados = /* @__PURE__ */ new Map(), traz = async (n, pele = n) => {
  let guarda = (k, pede) => (guardados.has(k) || (guardados.set(k, pede()), guardados.get(k).catch(() => guardados.delete(k))), guardados.get(k)), [corpo, tinta_] = await Promise.all([
    guarda(`${n}.glb`, async () => {
      let r = await fetch(`pecas/${n}.glb`);
      if (!r.ok) throw new Error(`${n}.glb: ${r.status}`);
      return r.arrayBuffer();
    }),
    guarda(`${pele}.webp`, () => new THREE5.TextureLoader().loadAsync(`pecas/${pele}.webp`).then(async (t) => (await t.image.decode(), t)))
  ]);
  return [await new GLTFLoader().parseAsync(corpo.slice(0), ""), tinta_];
}, nada = new THREE5.DataTexture(new Uint8Array(4), 1, 1);
function comRosto(material, u) {
  return material.onBeforeCompile = (s) => {
    Object.assign(s.uniforms, u), s.vertexShader = s.vertexShader.replace("#include <common>", `#include <common>
uniform mat4 uRepouso; uniform vec3 uJanela; varying vec3 vRosto; varying float vFrente;`).replace("#include <begin_vertex>", `#include <begin_vertex>
vec3 aqui = (uRepouso * vec4(position, 1.)).xyz; vRosto = vec3(.5 - (aqui.z - uJanela.x) / uJanela.z, .5 + (aqui.y - uJanela.y) / uJanela.z, normalize(mat3(uRepouso) * normal).x); vFrente = aqui.x;`), s.fragmentShader = s.fragmentShader.replace("#include <common>", `#include <common>
uniform sampler2D uCaras; uniform float uCara; uniform float uFundo; varying vec3 vRosto; varying float vFrente;`).replace("#include <map_fragment>", `#include <map_fragment>
			if (uCara >= 0. && vFrente > uFundo && vRosto.x > 0. && vRosto.x < 1. && vRosto.y > 0. && vRosto.y < 1.) { vec4 cara = texture2D(uCaras, vec2((clamp(vRosto.x, .004, .996) + uCara) / ${CARAS.length}., vRosto.y)); diffuseColor.rgb = mix(diffuseColor.rgb, cara.rgb, cara.a * smoothstep(.12, .34, vRosto.z)); }`);
  }, material.customProgramCacheKey = () => "rosto", material;
}
var tinta = (map) => (map.flipY = !1, map.colorSpace = THREE5.SRGBColorSpace, map.anisotropy = 8, new THREE5.MeshLambertMaterial({ map })), ease = (a, b, x) => {
  let t = Math.min(1, Math.max(0, (x - a) / (b - a)));
  return t * t * (3 - 2 * t);
};
function pernas(skin) {
  let p = skin.geometry.attributes.position, v = V3(), [x, z, n] = [0, 0, 0];
  for (let i2 = 0; i2 < p.count; i2++)
    v.fromBufferAttribute(p, i2).applyMatrix4(skin.bindMatrix), v.y > 0.1 && v.y < 0.15 && Math.abs(v.z) < 0.17 && (x += v.x, z += Math.abs(v.z), n++);
  let canela = n > 30 ? { x: x / n, z: z / n } : { x: 0.03, z: 0.07 }, i = skin.skeleton.bones.findIndex((b) => /LeftUpLeg$/.test(b.name)), q = V3().setFromMatrixPosition(skin.skeleton.boneInverses[i].clone().invert()).applyMatrix4(skin.bindMatrix), reta = (y) => {
    let k = Math.min(1, Math.max(0, (y - 0.125) / (q.y - 0.125)));
    return { x: canela.x + (q.x - canela.x) * k, z: canela.z + (Math.abs(q.z) - canela.z) * k };
  }, fatias = Array.from({ length: 24 }, (_, i2) => ({ y: 0.01 + i2 * 0.02, dots: [] }));
  for (let i2 = 0; i2 < p.count; i2++)
    v.fromBufferAttribute(p, i2).applyMatrix4(skin.bindMatrix), fatias[Math.floor(v.y / 0.02)]?.dots.push([v.x, Math.abs(v.z)]);
  for (let f of fatias) {
    Object.assign(f, reta(f.y));
    for (let go = 0; go < 4; go++) {
      let near = f.dots.filter(([a, b]) => Math.hypot(a - f.x, b - f.z) < 0.052);
      if (near.length < 12) break;
      f.x = near.reduce((s, d) => s + d[0], 0) / near.length, f.z = near.reduce((s, d) => s + d[1], 0) / near.length;
    }
  }
  return { em: (y) => fatias[Math.min(23, Math.max(0, Math.floor(y / 0.02)))], canela, quadril: { x: q.x, y: q.y, z: Math.abs(q.z) } };
}
function bracos(skin, name) {
  let junta3 = (n) => V3().setFromMatrixPosition(skin.skeleton.boneInverses[name.indexOf(n)].clone().invert()), ossos = ["Left", "Right"].flatMap((s) => {
    let [a, b, c, d] = ["Arm", "ForeArm", "Hand", "HandMiddle1"].map((n) => junta3(s + n));
    return [[a, b], [b, c], [c, d.clone().add(d.clone().sub(c))]].map(([x, y], i) => [new THREE5.Line3(x, y), [0.085, 0.08, 0.058][i]]);
  }), perto = V3();
  return (v, a_mais = 1) => ossos.some(([o, grosso]) => o.closestPointToPoint(v, !0, perto).distanceTo(v) < grosso * a_mais);
}
function cores(skin, image) {
  let { uv } = skin.geometry.attributes, n = 512, g = Object.assign(document.createElement("canvas"), { width: n, height: n }).getContext("2d", { willReadFrequently: !0 });
  g.drawImage(image, 0, 0, n, n);
  let dots = g.getImageData(0, 0, n, n).data;
  return (i) => {
    let at = (Math.min(n - 1, Math.floor(uv.getY(i) * n)) * n + Math.min(n - 1, Math.floor(uv.getX(i) * n))) * 4;
    return [dots[at], dots[at + 1], dots[at + 2]];
  };
}
function alisa(skin, aperto, desde) {
  let { position: p, skinIndex: si, skinWeight: sw } = skin.geometry.attributes, index = skin.geometry.index, name = skin.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, "")), braco = bracos(skin, name), v = V3(), ids = /* @__PURE__ */ new Map(), de = new Int32Array(p.count), donos = [];
  for (let i = 0; i < p.count; i++) {
    let k = `${p.getX(i).toFixed(4)} ${p.getY(i).toFixed(4)} ${p.getZ(i).toFixed(4)}`;
    ids.has(k) || (ids.set(k, donos.length), donos.push(i)), de[i] = ids.get(k);
  }
  let muda2 = donos.map((i) => (v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix), v.y > desde && v.y < 0.66 && !braco(v, aperto))), pesos = donos.map((i) => {
    let m = /* @__PURE__ */ new Map();
    for (let j = 0; j < 4; j++) sw.getComponent(i, j) > 0 && m.set(si.getComponent(i, j), (m.get(si.getComponent(i, j)) ?? 0) + sw.getComponent(i, j));
    return m;
  }), juntos = donos.map(() => /* @__PURE__ */ new Set());
  for (let i = 0; i < index.count; i += 3) for (let j = 0; j < 3; j++) {
    let [a, b] = [de[index.getX(i + j)], de[index.getX(i + (j + 1) % 3)]];
    a !== b && (juntos[a].add(b), juntos[b].add(a));
  }
  for (let go = 0; go < 5; go++) pesos = pesos.map((m, a) => {
    if (!muda2[a] || !juntos[a].size) return m;
    let o = new Map([...m].map(([b, w]) => [b, w * 0.5])), k = 0.5 / juntos[a].size;
    for (let c of juntos[a]) for (let [b, w] of pesos[c]) o.set(b, (o.get(b) ?? 0) + w * k);
    return o;
  });
  for (let i = 0; i < p.count; i++) {
    if (!muda2[de[i]]) continue;
    let l = [...pesos[de[i]]].sort((a, b) => b[1] - a[1]).slice(0, 4), s = l.reduce((x, y) => x + y[1], 0);
    for (let j = 0; j < 4; j++) si.setComponent(i, j, l[j]?.[0] ?? 0), sw.setComponent(i, j, (l[j]?.[1] ?? 0) / s);
  }
  si.needsUpdate = sw.needsUpdate = !0;
}
function saia(skin, { saia: normal, perna = normal, manga, fino: aperta = 0.66, largo = 1, segue = 0.76 }, image) {
  let J = pernas(skin), folga = 1 + Math.max(0, J.canela.z - 0.074) * 6, { position: p, skinIndex: si, skinWeight: sw } = skin.geometry.attributes, name = skin.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, "")), [hips, spine, lu, ru] = ["Hips", "Spine", "LeftUpLeg", "RightUpLeg"].map((n) => name.indexOf(n)), braco = bracos(skin, name), rest = skin.bindMatrix, back = rest.clone().invert(), v = V3(), longe = (y) => {
    let E = J.em(y);
    return Math.hypot(v.x - E.x, Math.abs(v.z) - E.z);
  }, index = skin.geometry.index, cruza = [], w = V3();
  for (let i = 0; i < index.count; i += 3) for (let j = 0; j < 3; j++)
    v.fromBufferAttribute(p, index.getX(i + j)).applyMatrix4(rest), w.fromBufferAttribute(p, index.getX(i + (j + 1) % 3)).applyMatrix4(rest), v.z * w.z < 0 && cruza.push(v.y + (w.y - v.y) * v.z / (v.z - w.z));
  let barra2 = cruza.sort((a, b) => a - b)[4] - 0.014, cor = cores(skin, image), tons = { dentro: [], fora: [] }, tom = (i) => {
    let [r, g, b] = cor(i), s = r + g + b + 40;
    return [r / s, g / s, b / s, s / 2400];
  };
  for (let i = 0; i < p.count; i++) {
    if (v.fromBufferAttribute(p, i).applyMatrix4(rest), v.y > 0.45 || v.y < 0 || Math.abs(v.z) > (0.112 + (0.55 - v.y) * 0.34) * folga * largo) continue;
    let d = longe(v.y);
    v.y > 0.22 && v.y < 0.42 && (d < 0.036 ? tons.dentro.push(tom(i)) : d > 0.1 * folga && tons.fora.push(tom(i)));
  }
  let meio = (l) => [0, 1, 2, 3].map((j) => l.map((c) => c[j]).sort((a, b) => a - b)[l.length >> 1]), dif = (a, b) => Math.hypot(...a.map((x, j) => x - b[j])), [calca, vestido] = tons.dentro.length > 20 && tons.fora.length > 20 ? [meio(tons.dentro), meio(tons.fora)] : [], sabe2 = calca && dif(calca, vestido) > 0.07;
  skin.userData.saia = { barra: barra2, sabe: sabe2, folga, calca, vestido, dentro: tons.dentro.length, fora: tons.fora.length };
  for (let i = 0; i < p.count; i++) {
    if (v.fromBufferAttribute(p, i).applyMatrix4(rest), v.y > 0.55 || v.y < 0.1 || Math.abs(v.z) > (0.112 + (0.55 - v.y) * 0.34) * folga * largo || manga && v.y > (manga > 1 ? 0.33 : 0.43) && braco(v, Number(manga))) continue;
    let arm = 0;
    for (let j = 0; j < 4; j++) /Arm|Hand|Shoulder/.test(name[si.getComponent(i, j)]) && (arm += sw.getComponent(i, j));
    let E = J.em(v.y), leg = longe(v.y), calcado = sabe2 && v.y > 0.17 && v.y < 0.44 && leg < 0.1 * folga && dif(tom(i), calca) < dif(tom(i), vestido) * 0.6;
    if (!(leg > perna * folga && !calcado && v.y < 0.5 && v.y > Math.max(0.12, barra2)) && arm < 0.02) {
      if (v.y > Math.max(0.12, barra2 - 0.02) && v.y < 0.44 && (calcado || leg < perna * folga)) {
        let z = Math.sign(v.z) * E.z, fino = 1 + ((leg < perna * folga ? aperta : 0.4) - 1) * ease(barra2 - 0.02, barra2 + 0.04, v.y);
        v.set(E.x + (v.x - E.x) * fino, v.y, z + (v.z - z) * fino).applyMatrix4(back), p.setXYZ(i, v.x, v.y, v.z);
      }
      continue;
    }
    let k = segue * ease(0.47, Math.max(0.2, barra2), v.y), side = ease(-0.07, 0.07, v.z), up = v.y > 0.47 ? ease(0.47, 0.55, v.y) : 0;
    [[hips, (1 - k) * (1 - up)], [spine, (1 - k) * up], [ru, k * side], [lu, k * (1 - side)]].forEach(([b, x], j) => {
      si.setComponent(i, j, b), sw.setComponent(i, j, x);
    });
  }
  si.needsUpdate = sw.needsUpdate = p.needsUpdate = !0;
}
function esconde(skin, image, cor) {
  let p = skin.geometry.attributes.position, tinge2 = cores(skin, image), back = skin.bindMatrix.clone().invert(), v = V3(), some = /* @__PURE__ */ new Set();
  for (let i = 0; i < p.count; i++)
    v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix), !(v.y > 0.5 || v.y < 0.24 || Math.abs(v.z) > 0.15) && cor(...tinge2(i)) && some.add(i);
  let index = skin.geometry.index, onde2 = (i) => `${p.getX(i).toFixed(4)} ${p.getY(i).toFixed(4)} ${p.getZ(i).toFixed(4)}`, lugares = new Set([...some].map(onde2));
  for (let i = 0; i < index.count; i += 3) {
    let canto = [0, 1, 2].map((j) => index.getX(i + j));
    if (canto.some((c) => lugares.has(onde2(c)))) for (let c of canto) some.add(c);
  }
  let todos = new Set([...some].map(onde2)), quais = Array.from({ length: p.count }, (_, i) => i).filter((i) => todos.has(onde2(i)));
  for (let i of quais) {
    if (v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix), Math.abs(v.z) > 0.16 || Math.hypot(v.x - 0.03, Math.abs(v.z) - 0.053) > 0.1) continue;
    let z = Math.sign(v.z) * 0.053;
    v.set(0.03 + (v.x - 0.03) * 0.15, v.y, z + (v.z - z) * 0.15).applyMatrix4(back), p.setXYZ(i, v.x, v.y, v.z);
  }
  p.needsUpdate = !0;
}
function abas(skin, grosso = 1) {
  let { position: p, skinIndex: si, skinWeight: sw } = skin.geometry.attributes, name = skin.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, "")), [hips, spine, lu, ru] = ["Hips", "Spine", "LeftUpLeg", "RightUpLeg"].map((n) => name.indexOf(n)), v = V3(), braco = bracos(skin, name);
  for (let i = 0; i < p.count; i++) {
    if (v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix), v.y > 0.56 || v.y < 0.25 || Math.abs(v.z) > 0.185 || braco(v, grosso)) continue;
    let arm = 0;
    for (let j = 0; j < 4; j++) /Arm|Hand|Shoulder/.test(name[si.getComponent(i, j)]) && (arm += sw.getComponent(i, j));
    if (arm < 0.02) continue;
    let k = 0.45 * ease(0.46, 0.3, v.y), up = ease(0.47, 0.56, v.y);
    [[hips, (1 - k) * (1 - up)], [spine, (1 - k) * up], [v.z > 0 ? ru : lu, k], [hips, 0]].forEach(([b, x], j) => {
      si.setComponent(i, j, b), sw.setComponent(i, j, x);
    });
  }
  si.needsUpdate = sw.needsUpdate = !0;
}
async function pessoa(quem, traje, { nu = !1, me = GENTE[quem] } = {}) {
  traje ??= Object.keys(me.trajes)[0];
  let roupa = me.trajes[traje], [gltf, map] = await traz(roupa.arquivo), root = new THREE5.Group(), body = gltf.scene, bones = {}, skin, chao2 = new THREE5.Group();
  root.add(chao2.add(body)), body.traverse((o) => {
    o.isBone && (bones[o.name.replace(/^mixamorig:?/, "")] = o), o.isSkinnedMesh && (skin = o);
  }), skin.material = tinta(map), skin.frustumCulled = !1, body.scale.multiplyScalar(me.alto), root.updateMatrixWorld(!0);
  let rosto2 = { y: ROSTO.meio * me.alto, z: 0 }, u = { uRepouso: { value: skin.matrixWorld.clone() }, uJanela: { value: V3(rosto2.z, rosto2.y, ROSTO.lado * me.alto) }, uCaras: { value: nada }, uCara: { value: -1 }, uFundo: { value: 0 } }, caras = nu ? null : await new THREE5.TextureLoader().loadAsync(`pecas/rosto-${roupa.arquivo}.webp`).catch(() => null);
  if (caras && (caras.colorSpace = THREE5.SRGBColorSpace, caras.generateMipmaps = !1, caras.minFilter = THREE5.LinearFilter, u.uCaras.value = caras), nu || comRosto(skin.material, u), me.molda) {
    let p = skin.geometry.attributes.position, volta = skin.bindMatrix.clone().invert(), v = V3();
    for (let i = 0; i < p.count; i++)
      me.molda(v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix)), v.applyMatrix4(volta), p.setXYZ(i, v.x, v.y, v.z);
    p.needsUpdate = !0, skin.geometry.computeVertexNormals();
  }
  roupa.esconde && esconde(skin, map.image, roupa.esconde), roupa.saia ? saia(skin, roupa, map.image) : roupa.pronta || abas(skin, roupa.braco), roupa.pronta || alisa(skin, roupa.braco ?? (roupa.manga > 1 ? roupa.manga : 1), roupa.saia ? 0.43 : 0.12);
  let W = (n, v = V3()) => bones[n].getWorldPosition(v), wq = (o) => o.getWorldQuaternion(Q2()), g = skin.geometry, names = skin.skeleton.bones.map((b) => b.name), inHand = (s) => {
    let box = new THREE5.Box3(), v = V3();
    for (let i = 0; i < g.attributes.position.count; i++) {
      let w = 0;
      for (let j = 0; j < 4; j++) names[g.attributes.skinIndex.getComponent(i, j)]?.includes(s + "Hand") && (w += g.attributes.skinWeight.getComponent(i, j));
      w > 0.85 && box.expandByPoint(v.fromBufferAttribute(g.attributes.position, i).applyMatrix4(skin.matrixWorld));
    }
    return box.getCenter(V3());
  }, hand = (s) => {
    let h = bones[s + "Hand"], inv = wq(h).invert(), [o, m] = [W(s + "Hand"), W(s + "HandMiddle1")], along = m.clone().sub(o).normalize(), across = V3(1, 0, 0);
    across.addScaledVector(along, -across.dot(along)).normalize();
    let local = (d) => d.clone().applyQuaternion(inv);
    return { h, size: m.distanceTo(o), along: local(along), across: local(across), blade: local(across), palm: local(along.clone().cross(across)), meio: h.worldToLocal(inHand(s)) };
  }, [HR, HL] = [hand("Right"), hand("Left")], corpo = new Corpo(root, bones, HR, HL);
  for (let [n, k2] of Object.entries(me.cresce ?? {})) bones[n]?.scale.multiplyScalar(k2);
  let at = corpo.at;
  {
    let v = V3(), [frente, tras, lado] = [[], [], []], p = skin.geometry.attributes.position, braco = bracos(skin, skin.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, "")));
    for (let i = 0; i < p.count; i++)
      v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix), !braco(v, 0.72) && (v.fromBufferAttribute(p, i).applyMatrix4(skin.matrixWorld), !(v.y > at.RightArm.y - 0.05 * me.alto || v.y < at.Spine.y || Math.abs(v.z) > at.RightArm.z + 0.03 * me.alto) && ((v.x > at.Spine2.x ? frente : tras).push(Math.abs(v.x - at.Spine2.x)), lado.push(Math.abs(v.z))));
    let quase = (l, k2) => l.sort((a, b) => a - b)[Math.floor(l.length * k2)] ?? 0.1 * me.alto, [f, t, z] = [quase(frente, 0.9), quase(tras, 0.9), quase(lado, 0.93)];
    corpo.tronco = { x: (f - t) / 2, rx: (f + t) / 2 + 0.024, rz: z + 0.012, alto: at.RightArm.y - at.Spine2.y - 0.01 * me.alto, baixo: at.Spine2.y - at.Hips.y };
  }
  u.uFundo.value = at.Head.x + 0.025 * me.alto;
  let k = (at.RightArm.distanceTo(at.RightForeArm) + at.RightForeArm.distanceTo(at.RightHand)) / BENTO.braco * me.maos, chest = at.RightArm.clone().add(at.LeftArm).multiplyScalar(0.5), leg = at.Hips.y / BENTO.quadril, wide = at.RightArm.z / 0.172, maos = null;
  if (me.maos_) {
    let p = skin.geometry.attributes.position, cor = cores(skin, map.image), back = skin.matrixWorld.clone().invert();
    maos = {};
    for (let [s, H] of [["Right", HR], ["Left", HL]]) {
      let dele = [], v = V3(), pulso = W(s + "Hand"), dir = (d) => d.clone().applyQuaternion(wq(H.h)), [al, ac] = [dir(H.along), dir(H.across)], med = { al: [], ac: [], tons: [] };
      for (let i = 0; i < p.count; i++) {
        let w = 0;
        for (let j = 0; j < 4; j++) names[g.attributes.skinIndex.getComponent(i, j)]?.includes(s + "Hand") && (w += g.attributes.skinWeight.getComponent(i, j));
        w < 0.5 || (dele.push(i), v.fromBufferAttribute(p, i).applyMatrix4(skin.matrixWorld).sub(pulso), med.al.push(v.dot(al)), med.ac.push(v.dot(ac)), med.tons.push(cor(i)));
      }
      let faixa2 = (l) => (l.sort((a, b) => a - b), l[Math.floor(l.length * 0.96)] - l[Math.floor(l.length * 0.04)]), [L, Wd] = [faixa2(med.al) * 0.8, faixa2(med.ac) * 0.86], tons = med.tons.sort((a, b) => a[0] + a[1] + a[2] - b[0] - b[1] - b[2]).slice(Math.floor(med.tons.length * 0.6), Math.floor(med.tons.length * 0.97)), c = me.maos_[s] ?? new THREE5.Color().setRGB(...[0, 1, 2].map((k2) => tons.reduce((t, x) => t + x[k2], 0) / tons.length / 255), THREE5.SRGBColorSpace).getStyle(), o = mao({ L, W: Wd, cor: c, dentro: s === "Right" ? 1 : -1, ...me.maos_ }), dentro = back.clone(), fundo3 = pulso.clone().addScaledVector(al, -0.2 * L).applyMatrix4(dentro);
      for (let i of dele) p.setXYZ(i, fundo3.x, fundo3.y, fundo3.z);
      let f = bones[s + "ForeArm"];
      f.add(o), o.scale.setScalar(1 / f.getWorldScale(V3()).x), o.position.copy(f.worldToLocal(pulso.clone()));
      let eixos = Q2().setFromRotationMatrix(new THREE5.Matrix4().makeBasis(ac, al, ac.clone().cross(al)));
      maos[s] = { o, inv: wq(H.h).invert().multiply(eixos) };
    }
    p.needsUpdate = !0;
  }
  let grip = (H) => root.worldToLocal(H.h.localToWorld(H.meio.clone())), bring = (p, d = [0, 0, 0]) => {
    let P = { lu: 0, ru: 0, lh: 0, rh: 0, re: 0, le: 0, go: 0, puxa: 0, ...p }, hp = V3(...p.hp).multiplyScalar(leg), place = (n) => {
      let v = V3(...n).sub(BENTO.peito).sub(V3(...p.hp));
      return chest.clone().add(hp).add(V3(v.x * k + me.frente, v.y * k, v.z * k * Math.max(1, wide))).toArray();
    };
    return P.hp = hp.toArray(), P.rn = place(p.rn).map((x, i) => x + d[i]), p.ln && (P.ln = place(p.ln)), P.lf = [p.lf[0] * me.pes, p.lf[1] * me.pes, p.lf[2]], P.rf = [p.rf[0] * me.pes, p.rf[1] * me.pes, p.rf[2]], P.lu *= leg, P.k = [p.k[0], p.k[1] * me.cabeca, p.k[2]], P;
  }, prontas = /* @__PURE__ */ new Map(), embaixo = () => {
    let y = 1, v = V3();
    return itens.arma.traverse((m) => {
      let p = m.isMesh && m.geometry.attributes.position;
      for (let i = 0; p && i < p.count; i += 3) y = Math.min(y, m.localToWorld(v.fromBufferAttribute(p, i)).y);
    }), y;
  }, fundo2 = () => {
    let y = 9, v = V3(), p = skin.geometry.attributes.position;
    for (let i = 0; i < p.count; i += 5) y = Math.min(y, skin.localToWorld(skin.applyBoneTransform(i, v.fromBufferAttribute(p, i))).y);
    return y;
  }, posesDe = (nome) => {
    if (prontas.has(nome)) return prontas.get(nome);
    let tipo = qual(nome), poses = {}, resolve = (n, longe) => {
      let d = AJUSTE.get(tipo.chaves)?.[n] ?? [0, 0, 0], chave = { ...tipo.chaves[n] ?? tipo.chaves.pronto, ...tipo.muda?.[n], ...me.muda?.[n] };
      tipo.chaves === PESADA && n === "arma" && corpo.tronco.rz > 0.122 * me.alto && (delete chave.ls, Object.assign(chave, { ln: CHAVES.arma.ln, ld: CHAVES.arma.ld }));
      let P2 = bring(chave, [d[0] + longe * 0.012, d[1], d[2] + longe * 0.026]);
      roupa.saia && n === "defende" && (P2.hp[1] *= 0.5, P2.lf[0] *= 0.8, P2.rf[0] *= 0.8), roupa.saia && n === "golpe" && (P2.hp[1] *= 0.6, P2.lf[0] *= 0.82, P2.rf[0] *= 0.86), P2.ln ??= [...P2.rn];
      for (let i = 0; i < 12; i++) {
        corpo.settle(P2);
        let falta = { lf: corpo.short.Left, rf: corpo.short.Right };
        if (Math.max(falta.lf, falta.rf) < 8e-3) break;
        for (let f of ["lf", "rf"]) P2[f][0] -= Math.sign(P2[f][0] - P2.hp[0]) * Math.min(falta[f] * 0.9, 0.6 * Math.abs(P2[f][0] - P2.hp[0]));
        P2.hp[1] -= Math.max(falta.lf, falta.rf) * 0.4;
      }
      let D = V3(...P2.rd).normalize(), junto = (move) => {
        for (let i = 0; i < 7; i++)
          i ? corpo.put(P2) : corpo.settle(P2), root.updateMatrixWorld(!0), move();
      };
      if (tipo.esquerda)
        P2.lb && (P2.lb = V3(...P2.lb).normalize().toArray()), P2.mede && junto(() => P2.rn = V3(...P2.rn).add(grip(HL).addScaledVector(V3(...P2.ld).normalize(), -P2.mede * k).sub(grip(HR))).toArray()), corpo.settle(P2);
      else if (tipo.duas) {
        if (P2.ls !== void 0) {
          P2.lb = D.toArray();
          let L = V3(...P2.ld);
          P2.ld = L.addScaledVector(D, -L.dot(D)).normalize().toArray();
          for (let i = 0; i < 12; i++) {
            let falta = () => grip(HR).addScaledVector(D, P2.ls * k).sub(grip(HL));
            P2.ln = V3(...P2.rn).addScaledVector(D, P2.ls * k).toArray(), junto(() => P2.ln = V3(...P2.ln).add(falta()).toArray());
            let d2 = falta();
            if (d2.length() < 0.02) break;
            Math.abs(P2.ls) > 0.14 && (P2.ls *= 0.88), P2.rn = V3(...P2.rn).addScaledVector(d2.normalize(), -0.02 * me.alto).toArray(), P2.rn[2] = Math.max(P2.rn[2], chest.z + 0.1 * me.alto);
          }
        }
        corpo.settle(P2);
      } else {
        corpo.settle(P2);
        let e = V3(0, 0, 1).cross(D).normalize();
        e.dot(V3(...P2.ed)) < 0 && e.negate(), P2.ed = Object.assign(e.toArray(), { said: !0 }), corpo.settle(P2);
      }
      return [P2, D, Math.max(corpo.preso.Right, tipo.esquerda ? 0 : corpo.preso.Left * 0.7)];
    };
    for (let n of [...NOMES, ...me.mais ?? []]) {
      let [P2, D, preso] = resolve(n, 0);
      for (let longe = 1; longe < 6 && preso > 0.012; longe++) {
        let outra = resolve(n, longe);
        outra[2] < preso - 2e-3 && ([P2, D, preso] = outra);
      }
      corpo.settle(P2), P2.ed = [...P2.ed], P2.cara = CARA[n] ?? "", P2.nome = n, P2.preso = preso;
      for (let i = 0; i < 3; i++) {
        eu2.poe(P2);
        let falta = 0.012 - embaixo();
        if (falta <= 0 && !(P2.planta && tipo.corre)) break;
        if (tipo.corre) P2.rs = (P2.rs ?? 0.9) + Math.sign(D.y) * falta / (k * Math.max(0.3, Math.abs(D.y)));
        else for (let h of ["rn", "ln"]) (h === "rn" ? !tipo.esquerda : tipo.esquerda || tipo.duas && P2.ls !== void 0) && (P2[h][1] += falta);
      }
      P2.deita && (P2.sobe = 0, eu2.poe(P2), P2.sobe = 4e-3 - fundo2() + (P2.salta ?? 0)), poses[n] = P2;
    }
    let caido = { ...CAIDO, ...me.muda?.cai };
    tipo.esquerda && Object.assign(caido, { ln: [-0.12, 0.9, 0.6], ld: [0.2, 0.3, 1], lb: [0, 1, 0.3], rn: CAIDO.ln, rd: [0, 0.4, 1] }), (roupa.saia || me.tunica) && Object.assign(caido, { lu: 0.12, lh: 26 });
    let P = Object.assign(bring(caido), { cara: "dor", nome: "cai", sobe: 0 });
    return P.ln ??= [...P.rn], corpo.settle(P), P.ed = [...P.ed], eu2.poe(P), P.sobe = 4e-3 - fundo2(), poses.cai = P, prontas.set(nome, poses), poses;
  }, itens = {}, level = (o, bone, pos, x, y) => {
    let X2 = x.clone().normalize(), Y = y.clone().addScaledVector(X2, -y.dot(X2)).normalize();
    o.scale.setScalar((me.armas ?? 1) / bone.getWorldScale(V3()).x), o.quaternion.setFromRotationMatrix(new THREE5.Matrix4().makeBasis(X2, Y, X2.clone().cross(Y))), o.position.copy(pos);
  };
  corpo.rested(), root.updateMatrixWorld(!0);
  let skull = new THREE5.Box3(), pontos = [];
  for (let i = 0, v = V3(); i < g.attributes.position.count; i++) {
    v.fromBufferAttribute(g.attributes.position, i).applyMatrix4(skin.matrixWorld);
    let perto = Math.hypot(v.x - at.Head.x, v.z) < 0.14 * me.alto;
    v.y > at.Head.y + 0.06 * me.alto && perto && skull.expandByPoint(v), v.y > at.Head.y - 0.06 * me.alto && perto && pontos.push(v.x, v.y, v.z);
  }
  let headInv = wq(bones.Head).invert(), headAt = bones.Head.worldToLocal(V3(0, 0, 0)), headScale = 1 / bones.Head.getWorldScale(V3()).x, usa = (slot, nome) => {
    if (itens[slot]?.removeFromParent(), itens[slot]?.traverse((o2) => o2.geometry?.dispose()), delete itens[slot], !nome) return;
    let o = slot === "elmo" ? elmos_exports[nome]({ box: skull, pontos }) : (qual(nome) ?? ESCUDOS[nome])?.faz() ?? OUTROS[nome]();
    if (o.name = nome, slot === "elmo")
      bones.Head.add(o), o.quaternion.copy(headInv), o.scale.setScalar(headScale), o.position.copy(headAt);
    else {
      let H = slot === "escudo" || qual(nome)?.esquerda ? HL : HR;
      H.h.add(o), level(o, H.h, H.meio, H.along, H === HL ? H.across : H.blade);
    }
    itens[slot] = o;
  }, Z2 = V3(0, 0.12, 1), segura = (P) => {
    let o = itens.arma, tipo = o && qual(o.name);
    if (!tipo) return;
    if (itens.luz && (itens.luz.visible = !!P.brilha), tipo.livro) {
      let n = V3(-0.42, 0.62, 0.66).applyQuaternion(wq(root)).normalize(), y = V3(0.35, 1, 0).applyQuaternion(wq(root));
      y.addScaledVector(n, -y.dot(n)).normalize(), o.quaternion.copy(wq(HL.h).invert().multiply(Q2().setFromRotationMatrix(new THREE5.Matrix4().makeBasis(y.clone().cross(n), y, n)))), o.position.copy(HL.h.worldToLocal(HL.h.localToWorld(HL.meio.clone()).addScaledVector(n, 0.05)));
      return;
    }
    if (tipo.esquerda) {
      o.userData.corda?.(P.puxa > 0.5 ? o.worldToLocal(HR.h.localToWorld(HR.meio.clone())) : null);
      return;
    }
    if (tipo.pende) {
      let y = V3(...tipo.pende[P.nome] ?? [0.05, -1, 0]).applyQuaternion(wq(root)).normalize(), z2 = V3(0, 0, 1).applyQuaternion(wq(root));
      z2.addScaledVector(y, -z2.dot(y)).normalize(), o.quaternion.copy(wq(HR.h).invert().multiply(Q2().setFromRotationMatrix(new THREE5.Matrix4().makeBasis(y.clone().cross(z2), y, z2))));
      return;
    }
    if (!tipo.vira) return;
    let q = wq(HR.h), Y = HR.blade.clone().applyQuaternion(q).normalize(), z = (P.deita ? V3(1, 0, 0) : tipo.vira === "topo" ? V3(0, 0.85, 0.55) : Z2.clone()).applyQuaternion(wq(root));
    z.addScaledVector(Y, -z.dot(Y)).normalize();
    let X2 = tipo.vira === "garfo" ? z : Y.clone().cross(z);
    o.quaternion.copy(q.invert().multiply(Q2().setFromRotationMatrix(new THREE5.Matrix4().makeBasis(X2, Y, X2.clone().cross(Y))))), o.position.copy(tipo.atras ? HR.h.worldToLocal(HR.h.localToWorld(HR.meio.clone()).addScaledVector(z, -tipo.atras)) : HR.meio), tipo.corre && o.position.addScaledVector(HR.blade, ((P.rs ?? 0.9) - 0.9) * k / HR.h.getWorldScale(V3()).x);
  }, eu2 = {
    quem,
    traje,
    root,
    bones,
    itens,
    skin,
    corpo,
    mix: (a, b, t) => {
      let o = {};
      for (let n of /* @__PURE__ */ new Set([...Object.keys(a), ...Object.keys(b)])) {
        let [x, y] = [a[n], b[n]];
        Array.isArray(x) && Array.isArray(y) ? o[n] = x.map((v, i) => v + (y[i] - v) * t) : typeof x == "number" && typeof y == "number" ? o[n] = x + (y - x) * t : o[n] = (t < 0.5 ? x : y) ?? x ?? y;
      }
      return o;
    },
    usa,
    rosto: rosto2,
    maos,
    repouso: u.uRepouso.value,
    alto: me.alto,
    poses: null,
    /** Gives back what they take on the graphics card. They have to be made again to come back. */
    larga() {
      root.removeFromParent(), root.traverse((o) => o.geometry?.dispose());
      for (let t of [map, caras]) t?.dispose();
      skin.material.dispose(), skin.skeleton.dispose();
      for (let k2 of ["glb", "webp"]) guardados.delete(`${roupa.arquivo}.${k2}`);
    },
    /** Changes the weapon, and with it every pose. A shield goes only with what one hand holds. */
    arma(nome, escudo) {
      let keep = [root.position.clone(), root.quaternion.clone(), root.scale.clone()];
      root.position.set(0, 0, 0), root.quaternion.identity(), root.scale.set(1, 1, 1), chao2.rotation.z = 0, chao2.position.set(0, 0, 0), root.updateMatrixWorld(!0), corpo.rested(), root.updateMatrixWorld(!0), usa("arma", nome), usa("escudo", qual(nome).par ?? (qual(nome).duas ? null : escudo)), usa("luz", qual(nome).livro ? "orbe" : qual(nome).luz ?? null), eu2.poses = posesDe(nome), root.position.copy(keep[0]), root.quaternion.copy(keep[1]), root.scale.copy(keep[2]);
    },
    poe(P) {
      chao2.rotation.z = 0, chao2.position.set(0, 0, 0), root.updateMatrixWorld(!0), u.uCara.value = caras ? CARAS.indexOf(P.cara) : -1, corpo.put(P);
      for (let [s, k2] of [["Right", P.maoD], ["Left", P.maoE]])
        if (!maos) k2 && corpo.abre(s, k2);
        else {
          let { o, inv } = maos[s];
          o.quaternion.copy(o.parent.getWorldQuaternion(Q2()).invert().multiply(bones[s + "Hand"].getWorldQuaternion(Q2())).multiply(inv)), o.userData.posa(Array.isArray(k2) ? k2 : GESTO[k2] ?? GESTO.calma);
        }
      if (bones.Chao) {
        let c = bones.Chao;
        c.position.copy(c.parent.worldToLocal(root.localToWorld(V3(P.hp[0] * 0.6, 0, P.hp[2] * 0.6).add(V3(...P.barra ?? [0, 0, 0])).add(at.Chao)))), corpo.set("Chao", Q2().setFromEuler(new THREE5.Euler((P.gira?.[1] ?? 0) * Math.PI / 180, P.hr[0] * 0.8 * Math.PI / 180, (P.gira?.[0] ?? 0) * Math.PI / 180, "YZX")));
      }
      for (let [n, a] of Object.entries({ ...me.ossos, ...P.ossos })) corpo.set(n, corpo.turned("Spine2").multiply(Q2().setFromEuler(new THREE5.Euler(a[2] * Math.PI / 180, a[0] * Math.PI / 180, a[1] * Math.PI / 180, "YZX"))));
      root.updateMatrixWorld(!0), segura(P);
      let deita = (P.deita ?? 0) * Math.PI / 180;
      chao2.rotation.z = deita, chao2.position.set((P.deita ? 0.45 * me.alto : 0) * Math.sin(deita), (P.voa ?? me.flutua ?? 0) + (P.sobe ?? 0), 0), root.updateMatrixWorld(!0);
    }
  };
  return eu2.arma(me.arma, me.escudo), eu2;
}

// pagina/criaturas.js
import * as THREE9 from "three";

// pagina/bichos.js
import * as THREE6 from "three";
var V4 = (x = 0, y = 0, z = 0) => new THREE6.Vector3(x, y, z), Q3 = () => new THREE6.Quaternion(), rad3 = Math.PI / 180, clamp2 = THREE6.MathUtils.clamp, eul = (y = 0, p = 0, r = 0) => Q3().setFromEuler(new THREE6.Euler(r * rad3, y * rad3, -p * rad3, "YZX")), X = V4(1, 0, 0), Z = V4(0, 0, 1), Bicho = class extends Corpo {
  constructor(root, bones, escala2) {
    super(root, bones), this.escala = escala2;
  }
  /** Turns the body around its hips, moved by hp. */
  quadris(P, meio) {
    this.rested(), this.base = this.root.getWorldQuaternion(Q3());
    let R = eul(...P.hr), o = this.b.Raiz, at = this.at.Raiz.clone().sub(meio).applyQuaternion(R).add(meio).add(V4(...P.hp).multiplyScalar(this.escala));
    return o.position.copy(o.parent.worldToLocal(this.root.localToWorld(at))), this.set("Raiz", R), R;
  }
  /** Two bones from the bone a to a place, bent to the side of pole. */
  alcanca(a, b, fim, T, pole) {
    let at = this.at, A2 = this.where(a), k = this.circle(A2, T, at[b].distanceTo(at[a]), at[fim].distanceTo(at[b]), pole), meio = k.at(k.side), reto = at[b].clone().sub(at[a]), p0 = at[b].clone().sub(at[a].clone().lerp(at[fim], 0.5));
    return p0.length() < 0.02 * this.escala && p0.copy(pole), this.set(a, this.turn(reto, p0, meio.clone().sub(A2), k.side)), this.set(b, this.turn(at[fim].clone().sub(at[b]), p0, k.end.clone().sub(meio), k.side)), Math.max(0, T.distanceTo(k.end));
  }
}, Fera = class extends Bicho {
  constructor(root, bones, escala2) {
    super(root, bones, escala2), this.meio = this.at.TrasE0.clone().lerp(this.at.TrasD0, 0.5), this.pes = { fe: "FrenteE3", fd: "FrenteD3", te: "TrasE3", td: "TrasD3" };
  }
  put(P) {
    let RH = this.quadris(P, this.meio), [RC, RN, RK] = [eul(...P.c), eul(...P.n), eul(...P.k)], entre = (a, b, t) => a.clone().slerp(b, t);
    this.set("Coluna0", entre(RH, RC, 0.3)), this.set("Coluna1", entre(RH, RC, 0.7)), this.set("Coluna2", RC), this.set("Coluna3", entre(RC, RN, 0.35)), this.set("Cabeca0", entre(RC, RN, 0.7)), this.set("Cabeca1", entre(RN, RK, 0.35)), this.set("Cabeca2", RK), this.set("Cabeca3", RK);
    for (let [s, k] of [["E", -1], ["D", 1]]) this.set(`Orelha${s}`, RK.clone().multiply(eul(k * P.o * 0.35, -P.o, k * P.o * 0.25)));
    this.set("Mandibula", RK.clone().multiply(Q3().setFromAxisAngle(Z, -P.j * rad3)));
    for (let i = 0; this.b[`Rabo${i}`]; i++) this.set(`Rabo${i}`, RH.clone().multiply(eul(P.r[1] * (0.4 + i * 0.35), P.r[0] + P.r[2] * i)));
    for (let [k, n, para] of [["fe", "FrenteE", -1], ["fd", "FrenteD", -1], ["te", "TrasE", 1], ["td", "TrasD", 1]]) this.pata(n, P[k], para);
  }
  /** Three joints that reach for where the paw is. A paw in the air folds, unless it is thrown forward or left behind. */
  pata(n, [x, y, z, solta = 0], para) {
    let at = this.at, e = this.escala, T = at[n + 3].clone().add(V4(x * e, y * e + (this.sola?.[n] ?? 0), z * e)), dobra = clamp2(y * 210, 0, 62) * (para < 0 ? 1 : 0.55) * (1 - solta) + solta * (para < 0 ? -8 : 24), Rm = Q3().setFromAxisAngle(Z, -dobra * rad3), pulso = T.clone().add(at[n + 2].clone().sub(at[n + 3]).applyQuaternion(Rm));
    (this.short ??= {})[n] = this.alcanca(n + 0, n + 1, n + 2, pulso, V4(para, 0, 0)), this.set(n + 2, Rm), this.set(n + 3, Q3().setFromAxisAngle(Z, -(dobra * 0.7 + solta * (para < 0 ? -6 : 30)) * rad3));
  }
}, Ave = class extends Bicho {
  constructor(root, bones, escala2) {
    super(root, bones, escala2), this.meio = this.at.PernaE0.clone().lerp(this.at.PernaD0, 0.5), this.pes = { pe: "PernaE2", pd: "PernaD2" }, this.vertebras = Object.keys(bones).filter((n) => /^Cabeca\d$/.test(n)).length;
  }
  put(P) {
    let RH = this.quadris(P, this.meio), [RC, RN, RK] = [eul(...P.c), eul(...P.n), eul(...P.k)];
    this.set("Tronco", RC);
    let n = this.vertebras;
    for (let i = 0; i < n; i++) {
      let t = (i + 1) / n, R = i === n - 1 ? RK : RC.clone().slerp(RN, Math.min(1, t * 1.5));
      this.set(`Cabeca${i}`, i === n - 2 && n > 2 ? RN.clone().slerp(RK, 0.35) : R);
    }
    for (let [s, k, a] of [["E", 1, P.ae], ["D", -1, P.ad]]) {
      let [sobe, atras, torce = 0, ponta = 0] = a, R = RC.clone().multiply(Q3().setFromAxisAngle(V4(0, 1, 0), k * atras * rad3)).multiply(Q3().setFromAxisAngle(X, k * sobe * rad3)).multiply(Q3().setFromAxisAngle(Z, torce * rad3));
      this.b[`Asa${s}0`].scale.setScalar(P.env), this.set(`Asa${s}0`, R), this.set(`Asa${s}1`, R.clone().multiply(Q3().setFromAxisAngle(X, k * ponta * rad3)));
    }
    this.set("Rabo0", RH.clone().multiply(eul(P.r[1], P.r[0])));
    for (let [n_, F] of [["PernaE", P.pe], ["PernaD", P.pd]]) {
      let e = this.escala, [x, y, z, solto2 = 0] = F, T = this.at[n_ + 2].clone().add(V4(x * e, y * e, z * e));
      (this.short ??= {})[n_] = this.alcanca(n_ + 0, n_ + 1, n_ + 2, T, V4(-1, 0, 0)), this.set(n_ + 2, eul(0, solto2 * 70, 0));
    }
  }
}, Sapo = class extends Bicho {
  constructor(root, bones, escala2) {
    super(root, bones, escala2), this.meio = this.at.TrasE0.clone().lerp(this.at.TrasD0, 0.5), this.pes = { fe: "FrenteE2", fd: "FrenteD2", te: "TrasE2", td: "TrasD2" };
  }
  put(P) {
    this.quadris(P, this.meio);
    let [RC, RK] = [eul(...P.c), eul(...P.k)];
    this.set("Tronco", RC), this.set("Cabeca0", RK), this.set("Mandibula", RK.clone().multiply(Q3().setFromAxisAngle(Z, -P.j * rad3)));
    for (let [k, n, s] of [["fe", "FrenteE", -1], ["fd", "FrenteD", 1], ["te", "TrasE", -1], ["td", "TrasD", 1]]) {
      let [x, y, z, solto2 = 0] = P[k], e = this.escala, T = this.at[n + 2].clone().add(V4(x * e, y * e, z * e)), frente = k[0] === "f";
      (this.short ??= {})[n] = this.alcanca(n + 0, n + 1, n + 2, T, frente ? V4(-0.7, 0, 0.7 * s) : V4(1, 0.15, 0.7 * s)), this.set(n + 2, eul(0, solto2 * (frente ? 50 : 75), 0));
    }
  }
}, Aranha = class extends Bicho {
  constructor(root, bones, escala2) {
    super(root, bones, escala2), this.meio = this.at.Raiz.clone(), this.pes = Object.fromEntries([1, 2, 3, 4].flatMap((i) => ["E", "D"].map((s) => [`p${i}${s.toLowerCase()}`, `Perna${i}${s}3`])));
  }
  put(P) {
    let RH = this.quadris(P, this.meio);
    this.set("Cabeca0", eul(...P.k)), this.set("Abdomen", eul(...P.a));
    for (let s of ["E", "D"]) this.set(`Palpo${s}`, RH.clone().multiply(eul(0, P.p, 0)));
    for (let [k, pe] of Object.entries(this.pes)) {
      let n = pe.slice(0, -1), at = this.at, e = this.escala, T = at[pe].clone().add(V4(P[k][0] * e, P[k][1] * e, P[k][2] * e)), A2 = this.where(n + 0), fora = T.clone().sub(A2).setY(0).normalize(), c = this.circle(A2, T, at[n + 1].distanceTo(at[n + 0]), at[pe].distanceTo(at[n + 1]), V4(fora.x * 0.4, 1, fora.z * 0.4)), joelho = c.at(c.side), p0 = at[n + 1].clone().sub(at[n + 0].clone().lerp(at[pe], 0.4));
      this.set(n + 0, this.turn(at[n + 1].clone().sub(at[n + 0]), p0, joelho.clone().sub(A2), c.side));
      let R = this.turn(at[pe].clone().sub(at[n + 1]), p0, c.end.clone().sub(joelho), c.side);
      for (let i of [1, 2, 3]) this.set(n + i, R);
      (this.short ??= {})[n] = Math.max(0, T.distanceTo(c.end));
    }
  }
}, LOBO = {
  pronto: { hp: [-0.01, -0.075, 0], hr: [0, -4, 0], c: [2, 8, 0], n: [9, 36, 0], k: [22, 10, 3], j: -15, r: [8, 0, 2], fe: [0.05, 0, -0.03], fd: [-0.06, 0, 0.03], te: [-0.07, 0, -0.03], td: [0.05, 0, 0.03], o: 24 },
  arma: { hp: [-0.17, -0.22, 0], hr: [0, -4, 0], c: [0, 4, 0], n: [2, 26, 0], k: [8, 2, 0], j: -14, r: [24, 0, 3], o: 40 },
  golpe: { hp: [0.06, 0.06, 0], hr: [4, 2, 0], c: [6, 12, 0], n: [8, 54, 0], k: [14, 16, -4], j: 30, r: [40, 0, -4], fe: [0.34, 0.2, -0.06, 0.8], fd: [0.16, 0.08, 0.06, 0.5], te: [-0.36, 0.14, -0.03, 0.6], td: [-0.22, 0.06, 0.03, 0.4], o: 46 },
  fim: { hp: [0, -0.12, 0], hr: [0, 2, 0], c: [0, 12, 0], n: [12, 26, 0], k: [20, 14, 12], j: -22, r: [30, 6, 0], fe: [0.14, 0, -0.06], fd: [0.02, 0, 0.06], te: [-0.14, 0, -0.04], td: [-0.04, 0, 0.04], o: 40 },
  defende: { hp: [-0.06, -0.15, 0.02], hr: [2, -2, -1], c: [6, 9, -3], n: [16, 34, 0], k: [22, 24, -8], j: -8, r: [-14, 2, 5], fe: [0.2, 0, -0.03], fd: [-0.04, 0, 0.05], te: [-0.07, 0, -0.05], td: [0.06, 0, 0.05], o: 44 },
  gesto: { hp: [-0.05, -0.095, 0], hr: [0, -5, 0], c: [0, -8, 0], n: [-2, -40, 0], k: [-3, -56, 0], j: 6, r: [-8, 0, 4], o: 48 },
  apanha: { hp: [-0.12, -0.17, 0.04], hr: [6, -9, -4], c: [14, 7, -9], n: [22, 30, 0], k: [34, 24, -18], j: 4, r: [-4, 8, 3], fe: [0.2, 0, -0.03], fd: [0.06, 0.1, 0.08], te: [-0.09, 0, -0.05], td: [0.18, 0, 0.03], o: 66 },
  vence: { hp: [-0.02, -0.03, 0], hr: [0, -3, 0], c: [0, -6, 0], n: [14, -6, 0], k: [34, -4, 6], j: -8, r: [36, 6, -3], o: 8 },
  cai: { deita: 82, hp: [0, -0.02, 0], hr: [0, 3, 0], c: [2, -4, 0], n: [6, -8, 0], k: [8, -24, 0], j: -6, r: [-30, 6, -4], fe: [0.26, 0.05, 0.02, 0.4], fd: [0.1, 0.12, 0, 0.3], te: [-0.02, 0.09, 0, 0.3], td: [-0.2, 0.03, 0, 0.4], o: 50 }
}, como = (base, muda2) => {
  let o = {};
  for (let n of /* @__PURE__ */ new Set([...Object.keys(base), ...Object.keys(muda2)])) o[n] = { ...base.pronto, ...muda2.pronto, ...n === "pronto" ? {} : base[n], ...muda2[n] };
  return o;
}, CORVO = {
  pronto: { hp: [0, -0.02, 0], hr: [0, 6, 0], c: [0, 10, 0], n: [6, 8, 0], k: [14, 4, 6], ae: [2, 6, 0, 0], ad: [2, 6, 0, 0], env: 1, r: [-4, 0], pe: [0.05, 0, 0], pd: [-0.06, 0, 0] },
  arma: { hp: [-0.06, -0.08, 0], hr: [26, -12, 0], c: [32, -16, 0], n: [22, -14, 0], k: [10, -2, 0], ae: [92, 24, 0, 8], ad: [84, 58, 0, 6], env: 1.3, r: [10, 0], pe: [0.06, 0, 0], pd: [-0.04, 0, 0] },
  golpe: { hp: [0.12, 0.1, 0], hr: [16, 34, 0], c: [18, 44, 0], n: [8, 52, 0], k: [2, 40, 0], ae: [78, 40, 0, 10], ad: [72, 60, 0, 8], env: 1.3, r: [-14, 0], pe: [-0.02, 0.16, 0, 0.5], pd: [-0.16, 0.12, 0, 0.7] },
  fim: { hp: [0.04, -0.06, 0], hr: [0, 24, 0], c: [0, 34, 0], n: [4, 46, 0], k: [10, 40, -8], ae: [30, 30, 0, 6], ad: [30, 30, 0, 6], env: 1.12, r: [-10, 0] },
  defende: { hp: [-0.04, -0.1, 0], hr: [0, 4, 0], c: [0, 6, 0], n: [10, 14, 0], k: [22, 14, 8], ae: [34, -46, 0, -30], ad: [20, -38, 0, -30], env: 1.18, r: [4, 0] },
  gesto: { hp: [0, 0, 0], hr: [34, -8, 0], c: [38, -14, 0], n: [30, -26, 0], k: [22, -34, 0], ae: [64, 30, 0, 12], ad: [62, 34, 0, 12], env: 1.25, r: [6, 0] },
  apanha: { hp: [-0.1, -0.02, 0.02], hr: [6, -16, -10], c: [12, -22, -12], n: [22, -14, -8], k: [36, 4, -20], ae: [76, 10, 0, 24], ad: [30, 24, 0, 4], env: 1.2, r: [16, 6], pe: [0.12, 0.1, 0, 0.5], pd: [-0.08, 0, 0] },
  vence: { hp: [0, 0.01, 0], hr: [0, -4, 0], c: [0, -6, 0], n: [20, -8, 0], k: [44, -6, 10], ae: [10, 20, 0, 0], ad: [10, 20, 0, 0], env: 1.05, r: [-6, 0] },
  cai: { caido: 1, hp: [0, 0, 0], hr: [24, -80, 0], c: [24, -84, 0], n: [22, -88, 0], k: [40, -78, 14], ae: [70, 0, 0, 0], ad: [46, -10, 0, 0], env: 1.15, r: [30, 0], pe: [0.12, 0.8, 0, -0.6], pd: [-0.02, 0.92, 0, -0.4] },
  voo: { voa: 0.4, hp: [0, 0, 0], hr: [42, 26, 0], c: [46, 26, 0], n: [28, 12, 0], k: [16, 4, 0], ae: [88, 14, 0, 14], ad: [62, 0, 0, 14], env: 1.45, r: [-20, 0], pe: [-0.16, 0.2, 0, 1], pd: [-0.22, 0.16, 0, 1] }
}, SAPO = {
  pronto: { hp: [0, 0, 0], hr: [0, 0, 0], c: [0, 0, 0], k: [14, 0, 2], j: 0, lingua: 0, fe: [0, 0, 0], fd: [0, 0, 0], te: [0, 0, 0], td: [0, 0, 0] },
  arma: { hp: [-0.05, -0.02, 0], hr: [0, -4, 0], c: [0, -10, 0], k: [2, -18, 0], j: 10, lingua: 0 },
  golpe: { hp: [0.05, 0.04, 0], hr: [0, 2, 0], c: [0, 6, 0], k: [0, -8, 0], j: 42, lingua: 1.15 },
  fim: { hp: [0.02, 0, 0], hr: [0, 2, 0], c: [0, 5, 0], k: [8, 6, 0], j: 14, lingua: 0.24 },
  defende: { hp: [-0.06, -0.01, 0], hr: [0, 4, 0], c: [0, 8, 0], k: [16, 18, 4], j: 0, lingua: 0 },
  gesto: { hp: [0, 0.03, 0], hr: [0, -8, 0], c: [0, -16, 0], k: [6, -26, 0], j: 30, lingua: 0 },
  apanha: { hp: [-0.1, 0.02, 0.03], hr: [8, -8, -8], c: [14, -14, -10], k: [26, -10, -16], j: 18, lingua: 0, fe: [0.02, 0.1, 0, 0.4] },
  vence: { hp: [0, 0.05, 0], hr: [0, -4, 0], c: [4, -8, 0], k: [30, -6, 6], j: 4, lingua: 0 },
  cai: { deita: 168, hp: [0, 0, 0], hr: [0, 0, 0], c: [0, 0, 0], k: [0, 14, 0], j: 14, lingua: 0.3, fe: [0.04, 0.14, 0.03, 0.6], fd: [0, 0.18, -0.03, 0.6], te: [0.02, 0.1, 0, 0.6], td: [0.06, 0.14, 0, 0.6] },
  salto: { voa: 0.8, hp: [0.06, 0.04, 0], hr: [0, -26, 0], c: [0, -28, 0], k: [0, -18, 0], j: 12, lingua: 0, fe: [0.12, 0.16, 0.02, 0.8], fd: [0.18, 0.1, -0.02, 0.8], te: [-0.3, -0.18, 0.02, 1], td: [-0.36, -0.12, -0.02, 1] }
}, ANDA = { p1e: [0, 0, 0], p1d: [0, 0, 0], p2e: [0, 0, 0], p2d: [0, 0, 0], p3e: [0, 0, 0], p3d: [0, 0, 0], p4e: [0, 0, 0], p4d: [0, 0, 0] }, encolhe = { p1e: [-0.4, 0.5, 0.34], p1d: [-0.36, 0.46, -0.36], p2e: [-0.12, 0.56, 0.5], p2d: [-0.08, 0.5, -0.52], p3e: [0.2, 0.52, 0.6], p3d: [0.24, 0.56, -0.6], p4e: [0.5, 0.5, 0.5], p4d: [0.46, 0.54, -0.5] }, TECELA = {
  pronto: { hp: [0, 0, 0], hr: [0, 0, 0], k: [4, 0, 0], a: [0, 0, 0], p: 0, ...ANDA, p1d: [0.04, 0, 0.02], p2e: [0.03, 0, 0] },
  arma: { hp: [-0.12, 0.05, 0], hr: [0, -16, 0], k: [0, -22, 0], a: [0, -6, 0], p: -20, p1e: [-0.1, 0.62, 0.12], p1d: [-0.02, 0.76, -0.12], p2e: [0.05, 0, 0], p2d: [0.05, 0, 0] },
  golpe: { hp: [0.36, 0.1, 0], hr: [6, -8, 0], k: [8, 4, 0], a: [4, 15, 0], p: -44, p1e: [0.46, 0.5, 0.12], p1d: [0.56, 0.36, -0.12], p2e: [0.5, 0.3, 0.06], p2d: [0.44, 0.42, -0.06], p3e: [0.16, 0, 0], p3d: [0.12, 0, 0], p4e: [0.06, 0, 0], p4d: [0.1, 0, 0] },
  fim: { hp: [0.08, -0.06, 0], hr: [0, 8, 0], k: [0, 12, 0], a: [0, 8, 0], p: -6, p1e: [0.1, 0, 0.06], p1d: [0.12, 0, -0.06], p2e: [0.08, 0, 0], p2d: [0.08, 0, 0] },
  defende: { hp: [-0.06, -0.1, 0], hr: [0, 6, 0], k: [0, 12, 0], a: [0, 10, 0], p: 10, p1e: [-0.24, 0.2, 0.2], p1d: [-0.2, 0.24, -0.2] },
  gesto: { hp: [0.02, 0.08, 0], hr: [0, 16, 0], k: [0, -2, 0], a: [0, 44, 0], p: 0, p1e: [0.02, 0.12, 0], p1d: [0.04, 0, 0] },
  apanha: { hp: [-0.14, 0, 0.04], hr: [10, -10, -12], k: [16, -10, -10], a: [-6, -8, -6], p: -30, p1e: [-0.04, 0.4, 0.04], p1d: [0.06, 0.12, 0], p2e: [0, 0.16, 0] },
  vence: { hp: [0, 0.1, 0], hr: [0, -8, 0], k: [16, -10, 0], a: [0, 6, 0], p: -10, p1e: [0, 0.4, 0.1], p1d: [0.02, 0.34, -0.1] },
  cai: { deita: 176, hp: [0, 0, 0], hr: [0, 0, 0], k: [0, 0, 0], a: [0, 0, 0], p: 20, ...encolhe }
}, POSES = {
  lobo: como(LOBO, { uivo: LOBO.gesto }),
  raposa: como(LOBO, { pronto: { hr: [0, 0, 0], c: [2, 6, 0], n: [10, 18, 0], k: [26, 4, 6], r: [26, 8, 2], o: 4 }, arma: { hp: [-0.14, -0.2, 0], hr: [0, -14, 0], c: [0, 6, 0], n: [4, 22, 0], k: [8, 2, 0], j: 0, r: [40, 8, 4], o: 30 }, golpe: { hp: [0.06, 0.2, 0], hr: [6, -6, 0], c: [8, 4, 0], n: [8, 44, 0], k: [16, 18, -4], j: 13, r: [46, 6, -10], fe: [0.42, 0.34, -0.05, 0.85], fd: [0.16, 0.2, 0.06, 0.15], te: [-0.42, 0.2, -0.05, 0.9], td: [-0.12, 0.24, 0.06, 0.3], o: 48 }, fim: { j: 2 }, gesto: { hp: [0, -0.02, 0], hr: [0, 0, 0], c: [4, 0, 0], n: [24, -8, 0], k: [52, 0, 14], j: 6, r: [44, 10, -3], o: 0, fe: [0.12, 0.16, 0] }, apanha: { j: 8, r: [16, 8, 2] }, vence: { n: [20, -10, 0], k: [44, -8, 12], j: 4, r: [50, 12, -4], o: 0 } }),
  javali: como(LOBO, { pronto: { hr: [0, -2, 0], c: [2, 6, 0], n: [6, 14, 0], k: [14, 12, 0], j: -4, r: [0, 6, 0], o: 6 }, arma: { hp: [-0.12, -0.08, 0], hr: [0, 2, 0], c: [0, 10, 0], n: [2, 24, 0], k: [6, 32, 0], j: 0, r: [20, 0, 0], fd: [-0.14, 0.12, 0.02], o: 30 }, golpe: { hp: [0.1, 0.03, 0], hr: [6, -4, 0], c: [8, 0, 0], n: [10, 10, 0], k: [16, 10, -6], j: 14, r: [30, 0, 0], fe: [0.34, 0.22, 0, 0.5], fd: [0.08, 0.04, 0, 0.2], te: [-0.3, 0.06, 0, 0.5], td: [-0.1, 0, 0], o: 36 }, fim: { hp: [0, -0.02, 0], c: [2, 2, 0], n: [10, 4, 0], k: [18, 0, 8], j: 6, o: 20 }, defende: { n: [8, 30, 0], k: [14, 40, 0], j: -2 }, gesto: { hp: [-0.02, 0, 0], hr: [4, -6, 0], c: [6, -8, 0], n: [12, -6, 0], k: [22, -8, 0], j: 26, fe: [0.1, 0.18, 0] }, apanha: { hp: [-0.1, -0.08, 0.03], c: [12, 2, -6], n: [16, 8, 0], k: [28, 8, -12], j: 14 }, vence: { hp: [0, 0, 0], n: [14, 2, 0], k: [28, 0, 0], j: 10, r: [30, 10, 0] } }),
  urso: como(LOBO, {
    pronto: { hr: [0, -2, 0], c: [0, 4, 0], n: [6, 12, 0], k: [16, 12, 4], j: -2, r: [0, 0, 0], o: 6 },
    arma: { hp: [-0.24, 0.12, 0], hr: [0, -52, 0], c: [0, -60, 0], n: [4, -30, 0], k: [8, -8, 0], j: 12, fe: [-0.18, 0.98, -0.1, 0.9], fd: [-0.06, 1.16, 0.12, 0.9], te: [-0.1, 0, -0.06], td: [0.02, 0, 0.06], o: 20 },
    golpe: { hp: [-0.06, 0.09, 0], hr: [0, -36, 0], c: [-14, -38, -6], n: [-6, -14, 0], k: [4, 4, -6], j: 26, fe: [0.02, 0.6, -0.1, 0.8], fd: [0.22, 0.62, -0.02, 0.9], te: [-0.14, 0, -0.06], td: [0.06, 0, 0.06], o: 34 },
    fim: { hp: [0, -0.06, 0], c: [6, 10, 0], n: [10, 18, 0], k: [14, 20, 6], j: 8, fe: [0.1, 0, 0], fd: [0.2, 0, -0.06] },
    defende: { hp: [-0.05, -0.08, 0], c: [4, 6, 0], n: [10, 14, 0], k: [18, 26, 0], j: -4, fd: [0.1, 0.2, -0.1] },
    gesto: { hp: [-0.24, 0.13, 0], hr: [0, -58, 0], c: [0, -68, 0], n: [4, -56, 0], k: [10, -40, 0], j: 32, fe: [-0.14, 0.8, -0.2, 0.9], fd: [-0.08, 0.88, 0.2, 0.9], te: [-0.08, 0, -0.08], td: [0.04, 0, 0.08], o: 30 },
    apanha: { n: [18, 6, 0], k: [30, 4, -14], j: 18 },
    vence: { hp: [0, 0, 0], n: [10, 6, 0], k: [26, 2, 10], j: 16, o: 0 },
    dorme: { hp: [-0.04, -0.22, 0], hr: [0, 0, 0], c: [2, 6, 0], n: [8, 22, 0], k: [16, 22, 10], j: -4, fe: [0.3, 0, 0, 0], fd: [0.34, 0, 0, 0], te: [0.12, 0, -0.08], td: [0.16, 0, 0.08], o: 40 }
  }),
  cervo: como(LOBO, {
    pronto: { hp: [0, -0.01, 0], hr: [0, -2, 0], c: [2, 0, 0], n: [8, 6, 0], k: [20, 10, 2], j: -4, r: [0, 0, 0], o: 6 },
    arma: { hp: [-0.1, -0.06, 0], hr: [0, -2, 0], c: [4, 0, 0], n: [12, 26, 0], k: [22, 50, 4], j: 0, fe: [-0.02, 0.24, -0.02], o: 20 },
    golpe: { hp: [0.1, -0.05, 0], hr: [6, 6, 0], c: [10, 12, 0], n: [18, 48, 0], k: [30, 80, 8], j: 0, r: [30, 0, 0], fe: [-0.06, 0.1, -0.03, 0.2], fd: [0.34, 0.1, 0.03, 0.5], te: [-0.14, 0.02, 0, 0.2], td: [-0.06, 0, 0], o: 30 },
    fim: { hp: [0.02, -0.04, 0], c: [0, 8, 0], n: [10, 40, 0], k: [16, 30, 10], j: 2 },
    defende: { hp: [-0.06, -0.1, 0], fe: [0.08, 0, 0], c: [2, 6, 0], n: [14, 32, 0], k: [24, 56, 0], j: -2 },
    gesto: { hp: [-0.06, 0.03, 0], hr: [0, -40, 0], c: [0, -44, 0], n: [4, -36, 0], k: [10, -26, 0], j: 16, fe: [0.1, 0.56, -0.06, 0], fd: [0.62, 1, 0.08, 1], te: [0.02, 0, -0.04], td: [0.12, 0, 0.04], o: 26 },
    apanha: { hp: [-0.12, -0.08, 0.03], fe: [0.04, 0, 0], c: [12, -4, -6], n: [20, -8, -4], k: [30, 4, -16], j: 10 },
    vence: { hr: [0, -4, 0], c: [2, -6, 0], n: [14, -10, 0], k: [34, 2, 4], j: -4, o: 0 },
    cai: { deita: 76, n: [4, 20, 0], k: [6, 10, 0] }
  }),
  lince: como(LOBO, {
    pronto: { hp: [0, -0.1, 0], hr: [0, -2, 0], c: [2, 10, 0], n: [8, 20, 0], k: [22, 6, 4], j: -6, r: [30, 10, -4], o: 8 },
    arma: { hp: [-0.16, -0.24, 0], hr: [0, -12, 0], c: [0, 8, 0], n: [2, 30, 0], k: [6, 8, 0], j: 6, r: [50, 0, -6], o: 50 },
    golpe: { hp: [0.06, 0.24, 0], hr: [0, -16, 0], c: [0, -14, 0], n: [2, 4, 0], k: [6, -6, 0], j: 26, r: [40, 0, -8], fe: [0.3, 0.5, -0.08, 0.95], fd: [0.22, 0.38, 0.08, 0.9], te: [-0.4, 0.1, -0.03, 0.8], td: [-0.32, 0.04, 0.03, 0.7], o: 56 },
    fim: { j: 4 },
    defende: { j: 10, r: [30, 0, -4], o: 60 },
    gesto: { hp: [-0.02, -0.08, 0], c: [2, 2, 0], n: [10, 6, 0], k: [22, -4, 0], j: 28, r: [60, 10, -10], o: 58, fd: [0.12, 0.3, 0.02, 0.7] },
    apanha: { j: 18 },
    vence: { n: [18, -4, 0], k: [40, -4, 10], j: 0, r: [50, 14, -8], o: 0 }
  }),
  uivante: como(LOBO, { pronto: { hp: [0, 0, 0], hr: [0, 0, 0], c: [2, 4, 0], n: [8, 14, 0], k: [20, 6, 2], j: 0, r: [30, 6, -2], o: 30 }, golpe: { hp: [0.16, 0.03, 0], hr: [6, -6, 0], c: [8, 0, 0], n: [10, 42, 0], k: [14, 12, -4], j: 32, r: [52, 0, -6], fe: [0.62, 0.36, -0.05, 0.95], fd: [0.4, 0.16, 0.05, 0.8], te: [-0.44, 0.04, -0.03, 0.8], td: [-0.26, 0, 0.03, 0.4], o: 58 }, fim: { j: 6 }, gesto: { n: [-2, -48, 0], k: [-3, -66, 0], j: 18, r: [20, 0, -4] }, vence: { n: [-2, -48, 0], k: [6, -62, 0], j: 14, r: [30, 0, -4] }, apanha: { j: 14 }, uivo: { n: [-2, -48, 0], k: [-3, -66, 0], j: 18, r: [20, 0, -4], hp: [-0.05, -0.095, 0], c: [0, -8, 0] } }),
  corvo: como(CORVO, {}),
  garca: como(CORVO, {
    pronto: { hr: [0, 4, 0], c: [0, 6, 0], n: [6, 10, 0], k: [14, 8, 0], ae: [-14, 14, 0, -20], ad: [-14, 14, 0, -20], pe: [0.04, 0, 0], pd: [-0.06, 0, 0] },
    arma: { hp: [-0.04, -0.04, 0], hr: [22, -8, 0], c: [26, -12, 0], n: [14, -34, 0], k: [4, 12, 0], ae: [50, 26, 0, 10], ad: [50, 26, 0, 10], env: 1.2, r: [6, 0] },
    golpe: { hp: [0.12, -0.12, 0], hr: [0, 34, 0], c: [0, 46, 0], n: [0, 96, 0], k: [0, 30, 0], ae: [46, 50, 0, 6], ad: [46, 50, 0, 6], env: 1.2, r: [-20, 0], pe: [0.16, 0, 0], pd: [-0.14, 0, 0] },
    fim: { hp: [0.04, -0.06, 0], hr: [0, 18, 0], c: [0, 24, 0], n: [-4, 58, 0], k: [-10, 34, 0], ae: [16, 30, 0, 0], ad: [16, 30, 0, 0], env: 1.08 },
    defende: { hp: [-0.06, -0.12, 0], hr: [0, 4, 0], c: [0, 4, 0], n: [6, -30, 0], k: [12, 24, 0], ae: [40, -40, 0, -10], ad: [26, -34, 0, -10], env: 1.2 },
    gesto: { n: [0, -30, 0], k: [6, -52, 0], env: 1.3 },
    apanha: { hp: [-0.12, -0.04, 0.03], n: [24, -28, -10], k: [40, 0, -24] },
    vence: { n: [14, -14, 0], k: [44, -4, 0], ae: [-10, 14, 0, -20], ad: [-10, 14, 0, -20], pe: [0.02, 0.3, 0, 0.6] },
    cai: { n: [22, -110, 0], k: [50, -60, 0], pe: [0.3, 0.72, 0, -0.4], pd: [0.1, 0.9, 0, -0.2] },
    voo: { voa: 0.34, hr: [40, 38, 0], c: [44, 40, 0], n: [20, 16, 0], k: [10, 10, 0], ae: [86, 14, 0, 14], ad: [60, 0, 0, 14], env: 1.5, pe: [-0.5, 0.5, 0, 1], pd: [-0.56, 0.44, 0, 1] }
  }),
  coruja: como(CORVO, {
    pronto: { hr: [0, 2, 0], c: [0, 4, 0], n: [6, 4, 0], k: [20, 4, 8], ae: [6, 4, 0, 0], ad: [6, 4, 0, 0] },
    golpe: { hp: [0.06, 0.34, 0], hr: [40, -20, 0], c: [44, -12, 0], n: [26, 10, 0], k: [12, 14, 0], ae: [88, 20, 0, 10], ad: [70, 6, 0, 10], env: 1.45, pe: [0.24, 0.4, 0, -0.5], pd: [0.14, 0.32, 0, -0.5] },
    fim: { hr: [0, 12, 0], c: [0, 18, 0], n: [4, 20, 0], k: [10, 18, -6] },
    arma: { hp: [-0.06, -0.08, 0], hr: [44, -10, 0], c: [48, -12, 0], n: [30, -10, 0], k: [14, 2, 0], ae: [96, 14, 0, 6], ad: [78, 4, 0, 8], env: 1.35, pe: [0.06, 0, 0], pd: [-0.04, 0, 0] },
    gesto: { hp: [0, 0.02, 0], hr: [40, 0, 0], c: [44, -4, 0], n: [38, 4, 0], k: [26, 8, 34], ae: [70, -10, 0, 6], ad: [70, -10, 0, 6], env: 1.4 },
    vence: { n: [40, 0, 0], k: [96, -2, 0] },
    voo: { voa: 0.36, hr: [44, 24, 0], c: [48, 22, 0], n: [30, 8, 0], k: [18, -4, 0], ae: [86, 12, 0, 12], ad: [64, 0, 0, 14], env: 1.6 }
  }),
  sapo: como(SAPO, {}),
  // The old one: it sleeps like a stone.
  sapao: como(SAPO, {
    dorme: { hp: [-0.03, -0.02, 0], hr: [0, 2, 0], c: [0, 6, 0], k: [0, 16, 0], j: -2, lingua: 0 }
  }),
  tecela: como(TECELA, {})
}, CORPOS = { lobo: Fera, raposa: Fera, javali: Fera, urso: Fera, cervo: Fera, lince: Fera, uivante: Fera, corvo: Ave, garca: Ave, coruja: Ave, sapo: Sapo, sapao: Sapo, tecela: Aranha };
function mix(a, b, t) {
  let o = {};
  for (let n of /* @__PURE__ */ new Set([...Object.keys(a), ...Object.keys(b)])) {
    let [x, y] = [a[n], b[n]];
    Array.isArray(x) && Array.isArray(y) ? o[n] = Array.from({ length: Math.max(x.length, y.length) }, (_, i) => (x[i] ?? 0) + ((y[i] ?? 0) - (x[i] ?? 0)) * t) : typeof x == "number" || typeof y == "number" ? o[n] = (x ?? 0) + ((y ?? 0) - (x ?? 0)) * t : o[n] = (t < 0.5 ? x : y) ?? x ?? y;
  }
  return o;
}
function emagrece(skin, quanto) {
  let { position: p, skinIndex: si, skinWeight: sw } = skin.geometry.attributes, nomes = skin.skeleton.bones.map((b) => b.name), costas = V4().setFromMatrixPosition(skin.skeleton.boneInverses[nomes.indexOf("Coluna1")].clone().invert()), volta = skin.bindMatrix.clone().invert(), v = V4();
  for (let i = 0; i < p.count; i++) {
    let w = 0;
    for (let j = 0; j < 4; j++) /^(Raiz|Coluna[0-2])$/.test(nomes[si.getComponent(i, j)]) && (w += sw.getComponent(i, j));
    w < 0.02 || (v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix), v.z *= 1 - quanto * w, v.y < costas.y && (v.y += (costas.y - v.y) * quanto * 0.9 * w), v.applyMatrix4(volta), p.setXYZ(i, v.x, v.y, v.z));
  }
  let junta3 = (n) => V4().setFromMatrixPosition(skin.skeleton.boneInverses[nomes.indexOf(n)].clone().invert()), ossos = /* @__PURE__ */ new Map();
  for (let l of ["FrenteE", "FrenteD", "TrasE", "TrasD"]) for (let k of [0, 1, 2]) ossos.set(nomes.indexOf(l + k), new THREE6.Line3(junta3(l + k), junta3(l + (k + 1))));
  let perto = V4();
  for (let i = 0; i < p.count; i++) for (let j = 0; j < 4; j++) {
    let o = ossos.get(si.getComponent(i, j)), w = sw.getComponent(i, j);
    !o || w < 0.02 || (v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix), v.lerp(o.closestPointToPoint(v, !0, perto), quanto * 0.62 * w).applyMatrix4(volta), p.setXYZ(i, v.x, v.y, v.z));
  }
  p.needsUpdate = !0, skin.geometry.computeVertexNormals();
}
function lingua() {
  let g = new THREE6.Group(), fita = pinta(new THREE6.CylinderGeometry(0.03, 0.045, 1, 6, 4).rotateZ(-Math.PI / 2).translate(0.5, 0, 0), "#c8596a", { feito: "couro", mancha: 0.1 }), ponta = pinta(new THREE6.IcosahedronGeometry(0.075, 1).scale(1.1, 0.7, 1.1), "#d96c7a", { feito: "couro", mancha: 0.1 }), fundo2 = pinta(new THREE6.IcosahedronGeometry(1, 1), "#5a1f2a", { feito: "couro", mancha: 0.12 });
  return fundo2.material.side = THREE6.DoubleSide, g.add(fita, ponta), { g, fita, ponta, fundo: fundo2 };
}
async function bicho(quem, { arquivo = quem, pele = arquivo, forma, alto, cresce = {}, magro = 0, muda: muda2 = {} }) {
  let [gltf, map] = await traz(arquivo, pele), root = new THREE6.Group(), chao2 = new THREE6.Group(), body = gltf.scene, bones = {}, skin;
  root.add(chao2.add(body)), body.traverse((o) => {
    o.isBone && (bones[o.name] = o), o.isSkinnedMesh && (skin = o);
  }), map.flipY = !1, map.colorSpace = THREE6.SRGBColorSpace, map.anisotropy = 8, skin.material = new THREE6.MeshLambertMaterial({ map }), skin.frustumCulled = !1, magro && emagrece(skin, magro), root.updateMatrixWorld(!0);
  let caixa = new THREE6.Box3().setFromBufferAttribute(skin.geometry.attributes.position).applyMatrix4(skin.matrixWorld), u = alto / (caixa.max.y - caixa.min.y);
  body.scale.multiplyScalar(u), body.position.y = -caixa.min.y * u, root.updateMatrixWorld(!0);
  let quadril = V4();
  (bones.TrasE0 ?? bones.PernaE0 ?? bones.Raiz).getWorldPosition(quadril);
  let Forma = CORPOS[forma], corpo = new Forma(root, bones, Forma === Fera || Forma === Ave ? quadril.y / 0.6 : u / 1.25);
  for (let [n, k] of Object.entries(cresce))
    bones[n] && (bones[n].scale.multiplyScalar(k), /3$/.test(n) && corpo.at[n].y < 0.2 * alto && ((corpo.sola ??= {})[n.slice(0, -1)] = corpo.at[n].y * (k - 1)));
  let itens = {}, boca;
  if (forma === "sapo" || forma === "sapao") {
    let desce = forma === "sapao" ? -0.033 : 0;
    boca = lingua(), bones.Cabeca0.add(boca.g, boca.fundo);
    let inv = bones.Cabeca0.getWorldQuaternion(Q3()).invert(), s = 1 / bones.Cabeca0.getWorldScale(V4()).x, onde2 = (x, y) => bones.Cabeca0.worldToLocal(body.localToWorld(V4(x, y, 0)));
    boca.g.quaternion.copy(inv), boca.g.scale.setScalar(forma === "sapao" ? s * 1.9 : s), boca.g.position.copy(onde2(0.36, 0.135 + desce)), boca.fundo.quaternion.copy(inv), boca.fundo.scale.set(0.12, 0.1, 0.2).multiplyScalar(s * u), boca.fundo.position.copy(onde2(0.3, 0.12 + desce)), itens.lingua = boca.g;
  }
  let poses = {};
  for (let [n, P] of Object.entries(POSES[forma])) poses[n] = { nome: n, sobe: 0, voa: 0, deita: 0, ...P, ...muda2[n] };
  let eu2 = {
    quem,
    root,
    bones,
    itens,
    skin,
    corpo,
    poses,
    mix,
    alto,
    largo: (caixa.max.x - caixa.min.x) * u,
    poe(P) {
      if (chao2.rotation.x = 0, chao2.position.set(0, 0, 0), root.updateMatrixWorld(!0), corpo.put(P), boca) {
        let l = P.lingua;
        boca.g.visible = l > 0.02, boca.fundo.visible = P.j > 3, boca.fita.scale.x = Math.max(0.01, l), boca.ponta.position.x = l;
      }
      let a = P.deita * rad3;
      chao2.rotation.x = a, chao2.position.set(0, P.voa * alto * 0.62 + P.sobe, -Math.sin(a) * alto * 0.4), root.updateMatrixWorld(!0);
    },
    larga() {
      root.removeFromParent(), root.traverse((o) => o.geometry?.dispose()), map.dispose(), skin.material.dispose(), skin.skeleton.dispose();
    }
  }, v = V4(), p = skin.geometry.attributes.position;
  for (let n of Object.keys(poses)) {
    let P = poses[n];
    if (!P.deita && !P.caido) continue;
    eu2.poe(P);
    let y = 9;
    for (let i = 0; i < p.count; i += 3) y = Math.min(y, skin.localToWorld(skin.applyBoneTransform(i, v.fromBufferAttribute(p, i))).y);
    P.sobe = 4e-3 - y;
  }
  return eu2.poe(poses.pronto), eu2;
}

// pagina/gelo_e_fogo.js
import * as THREE7 from "three";
var V5 = (x = 0, y = 0, z = 0) => new THREE7.Vector3(x, y, z), Q4 = () => new THREE7.Quaternion(), rad4 = Math.PI / 180, dado2 = (n) => {
  let x = Math.sin(n * 91.7 + 47.3) * 24634.6345;
  return x - Math.floor(x);
};
function solto(quem, alto, POSES3, corpo, aplica) {
  let root = new THREE7.Group(), centro = new THREE7.Group();
  centro.name = "Centro", root.add(centro.add(corpo));
  let poses = Object.fromEntries(Object.entries(POSES3).map(([n, P]) => [n, { nome: n, ...POSES3.pronto, ...P }])), eu2 = {
    quem,
    root,
    alto,
    poses,
    mix,
    bones: { Centro: centro },
    itens: {},
    poe(P) {
      centro.position.set(P.hp[0] * alto, P.hp[1] * alto, P.hp[2] * alto), centro.rotation.set(P.hr[2] * rad4, P.hr[0] * rad4, -P.hr[1] * rad4, "YZX"), aplica(P), root.updateMatrixWorld(!0);
    },
    larga() {
      root.removeFromParent(), root.traverse((o) => (o.geometry?.dispose(), o.material?.dispose?.()));
    }
  };
  return eu2.poe(poses.pronto), eu2;
}
function fogoFatuo(alto) {
  let H = alto, lingua2 = (l, r, cores2, mais) => {
    let g = new THREE7.CylinderGeometry(1, 1, 1, 6, 7, !1).toNonIndexed(), p = g.attributes.position, base = new Float32Array(p.count * 3), c = new Float32Array(p.count * 3), [a, b, d] = cores2.map((x) => new THREE7.Color(x)), cor = new THREE7.Color();
    for (let i = 0; i < p.count; i++) {
      let t = p.getY(i) + 0.5, raio = r * Math.sin(Math.PI * Math.min(1, 0.05 + 0.95 * t ** 0.6)) ** 0.85;
      base.set([p.getX(i) * raio, t * l, p.getZ(i) * raio], i * 3), cor.copy(a).lerp(b, Math.min(1, t * 1.9)).lerp(d, Math.max(0, t * 1.9 - 0.9)).multiplyScalar(0.93 + dado2(Math.floor(i / 3) + l * 50) * 0.14), c.set([cor.r, cor.g, cor.b], i * 3);
    }
    g.setAttribute("color", new THREE7.BufferAttribute(c, 3));
    let m = new THREE7.Mesh(g, new THREE7.MeshLambertMaterial({ vertexColors: !0, flatShading: !0, side: THREE7.DoubleSide, emissive: "#1c8a7c", emissiveIntensity: 0.5, ...mais }));
    return m.userData = { base, l }, m;
  }, FORA = ["#2c8f86", "#58cdb6", "#c6f7dd"], vidro = { transparent: !0, opacity: 0.8, depthWrite: !1 }, linguas = [[0, -0.02, 0.98, 0.2, 0], [-0.17, 0.02, 0.62, 0.14, -1], [0.18, 0, 0.7, 0.145, 1], [-0.27, -0.03, 0.36, 0.09, -1.7], [0.28, -0.02, 0.4, 0.095, 1.7], [0.05, -0.16, 0.76, 0.13, 0.4], [-0.08, -0.15, 0.55, 0.12, -0.6]].map(([z, x, l, r, lado], i) => {
    let m = lingua2(l * H, r * H, FORA, vidro);
    return m.position.set(x * H * 0.8, 0.03 * H * Math.abs(lado), z * H * 0.72), m.userData.lado = lado, m.userData.fase = i * 1.7, m;
  }), oco = [[0, 0.6, 0.15], [-0.07, 0.44, 0.1], [0.075, 0.48, 0.105]].map(([z, l, r], i) => {
    let m = lingua2(l * H, r * H, ["#0d3b45", "#0f4650", "#1d7a78"], { emissive: "#04191f", emissiveIntensity: 0.4 });
    return m.position.set(0.075 * H, 0.05 * H, z * H), m.userData.lado = z * 6, m.userData.fase = i + 0.5, m;
  }), fenda = new THREE7.Shape([[-0.5, 0.06], [-0.1, 0.3], [0.5, 0.42], [0.16, -0.1], [-0.2, -0.16]].map(([x, y]) => new THREE7.Vector2(x, y))), olhos = [-1, 1].map((s) => {
    let o = new THREE7.Mesh(new THREE7.ShapeGeometry(fenda), new THREE7.MeshBasicMaterial({ color: "#eafff0", side: THREE7.DoubleSide }));
    o.scale.set(0.095 * H * s, 0.1 * H, 1);
    let g = new THREE7.Group();
    return g.add(o), g.rotation.set(0, Math.PI / 2 - s * 0.32, 0), g.position.set(0.215 * H, 0.275 * H, s * -0.054 * H), g;
  }), corpo = new THREE7.Group();
  corpo.add(...oco, ...olhos, ...linguas);
  let curva = (m, a, abre) => {
    let p = m.geometry.attributes.position, { base, l, lado, fase } = m.userData;
    for (let i = 0; i < p.count; i++) {
      let t = base[i * 3 + 1] / l, s = Math.sin(t * 4.2 + fase) * 0.035 * H * t;
      p.setXYZ(i, base[i * 3] + a[0] * t * t * l * 0.42 + s * 0.6, base[i * 3 + 1] * (1 - 0.12 * Math.abs(a[0]) * t), base[i * 3 + 2] + (a[1] * 0.42 + lado * 0.2 * abre) * t * t * l + s);
    }
    p.needsUpdate = !0, m.geometry.computeVertexNormals();
  };
  return solto("fogo_fatuo", alto, {
    pronto: { hp: [0, 0.16, 0], hr: [52, 0, 0], estica: [1, 1], curva: [-0.25, 0.1], abre: 1, olho: 1 },
    arma: { hp: [-0.14, 0.12, 0], hr: [46, -12, 0], estica: [1.18, 0.78], curva: [-0.9, 0], abre: 0.4, olho: 0.45 },
    golpe: { hp: [0.3, 0.3, 0], hr: [42, 26, 0], estica: [0.92, 1.3], curva: [-1.5, 0], abre: 1.7, olho: 1.5 },
    fim: { hp: [0.08, 0.18, 0], hr: [46, 10, 0], estica: [1.05, 0.94], curva: [-0.9, 0], abre: 1.3, olho: 0.9 },
    defende: { hp: [-0.06, 0.1, 0], hr: [54, 4, 0], estica: [0.84, 0.72], curva: [0.3, 0], abre: 0.1, olho: 0.35 },
    gesto: { hp: [0, 0.26, 0], hr: [62, -4, 6], estica: [1.16, 1.16], curva: [0.2, 0.3], abre: 2.4, olho: 1.35 },
    apanha: { hp: [-0.2, 0.2, 0], hr: [58, -28, -12], estica: [0.86, 0.96], curva: [1.4, 0.4], abre: 1.6, olho: 0.3 },
    vence: { hp: [0, 0.24, 0], hr: [58, 0, 6], estica: [1, 1.12], curva: [0, 0.5], abre: 1.2, olho: 0.7 },
    cai: { hp: [0, 0.01, 0], hr: [54, 0, 0], estica: [1.05, 0.2], curva: [-0.3, 0.2], abre: 1.6, olho: 0.12 }
  }, corpo, (P) => {
    corpo.scale.set(P.estica[0], P.estica[1], P.estica[0]);
    for (let m of [...linguas, ...oco]) curva(m, P.curva, P.abre);
    for (let o of olhos) o.children[0].scale.y = 0.1 * H * P.olho, o.position.x = (0.215 + P.curva[0] * 0.036) * H;
  });
}
var gelo = (g, cor = "#8cc6e4", mais = {}) => pinta(g, cor, { feito: "metal", mancha: 0.16, brilho: { emissive: "#1d5f94", emissiveIntensity: 0.32 }, ...mais }), lasca = (l, r, cor, lados = 5) => {
  let g = new THREE7.ConeGeometry(r * 0.6, l * 0.3, lados).rotateX(Math.PI).translate(0, l * 0.15, 0), ponta = new THREE7.ConeGeometry(r * 0.6, l * 0.7, lados).rotateY(lados % 2 ? Math.PI : 0).translate(0, l * 0.65, 0), o = new THREE7.Group(), claro = (v) => 0.72 + v.y / l * 0.62;
  return o.add(gelo(g, cor, { sombra: claro }), gelo(ponta, cor, { sombra: claro })), o;
};
function coracao(alto) {
  let R = alto * 0.24, nucleo = new THREE7.IcosahedronGeometry(1, 1);
  {
    let p = nucleo.attributes.position;
    for (let i = 0; i < p.count; i++) {
      let [a, b, c] = [p.getZ(i), p.getY(i), p.getX(i)], m = Math.abs(a), y = b > 0 ? b * (0.42 + 1.5 * m * (1.3 - m)) + 0.16 * m : b * (1.45 - 0.75 * m);
      p.setXYZ(i, c * 0.55 * R, y * R, a * (b < 0 ? 1.12 + b * 0.3 : 1.2) * R);
    }
  }
  let corpo = new THREE7.Group(), coracao_ = gelo(nucleo, "#2f6fb4", { mancha: 0.42, sombra: (v) => 0.78 + Math.max(0, v.y / R) * 0.5, brilho: { emissive: "#123f8c", emissiveIntensity: 0.5 } }), luz = pinta(new THREE7.OctahedronGeometry(R * 0.42, 0).scale(0.6, 1.4, 0.9), "#ffd6a0", { feito: "papel", brilho: { emissive: "#ff6f1f", emissiveIntensity: 1 } });
  luz.position.set(R * 0.42, R * 0.02, 0), corpo.add(coracao_, luz);
  let lascas = Array.from({ length: 17 }, (_, i) => {
    let a = i / 17 * Math.PI * 2 + (dado2(i) - 0.5) * 0.24, cima = Math.cos(a), l = R * (0.7 + 0.95 * Math.max(0, cima) + 0.5 * dado2(i + 40) + (i % 3 === 0 ? 0.45 : 0)), o = lasca(l, R * (0.3 + 0.16 * dado2(i + 9)), i % 4 === 1 ? "#c9ecfb" : i % 4 === 3 ? "#5fa6d6" : "#8cc6e4"), vira = Q4().setFromEuler(new THREE7.Euler(a, 0, 0)).multiply(Q4().setFromEuler(new THREE7.Euler(0, 0, (dado2(i + 20) - 0.35) * 0.9)));
    return o.userData = { vira, raio: V5(0, 1, 0).applyEuler(new THREE7.Euler(a, 0, 0)), longe: R * (0.82 + 0.16 * Math.max(0, cima)), alvo: [R * (0.9 + 1.7 * dado2(i + 31)), R * 1.5 * (dado2(i + 51) - 0.42), R * 1.5 * (dado2(i + 91) - 0.5)] }, corpo.add(o), o;
  }), soltas = Array.from({ length: 6 }, (_, i) => {
    let o = gelo(new THREE7.OctahedronGeometry(R * (0.07 + 0.05 * dado2(i + 70)), 0).scale(0.7, 1.6, 0.8), "#c9ecfb");
    return o.userData = { a: i * 1.05 + 0.4, r: R * (1.9 + 0.5 * dado2(i + 80)), y: (dado2(i + 60) - 0.4) * R * 1.6 }, corpo.add(o), o;
  });
  return solto("coracao_da_invernia", alto, {
    pronto: { hp: [0, 0.6, 0], hr: [62, 0, 0], abre: 1, luz: 1, voa: 0 },
    arma: { hp: [-0.06, 0.64, 0], hr: [66, -12, 0], abre: 0.42, luz: 1.5 },
    golpe: { hp: [-0.06, 0.6, 0], hr: [44, 8, 0], abre: 1, luz: 2.2, voa: 1 },
    fim: { hp: [0.03, 0.6, 0], hr: [56, 4, 0], abre: 1.3, luz: 1.2 },
    defende: { hp: [-0.05, 0.58, 0], hr: [54, 6, 0], abre: 0.62, luz: 0.7 },
    gesto: { hp: [0, 0.74, 0], hr: [72, -8, 10], abre: 1.35, luz: 2.4 },
    apanha: { hp: [-0.1, 0.6, 0], hr: [74, -16, -20], abre: 0.86, luz: 0.5 },
    vence: { hp: [0, 0.72, 0], hr: [68, 0, 0], abre: 1.2, luz: 1.6 },
    cai: { hp: [0, 0.27, 0], hr: [64, 14, -62], abre: 0.3, luz: 0.16 }
  }, corpo, (P) => {
    let frente = V5(1, -0.06, 0).normalize().applyQuaternion(Q4().setFromEuler(new THREE7.Euler(P.hr[2] * rad4, P.hr[0] * rad4, -P.hr[1] * rad4, "YZX")).invert()), lado = V5(0, 1, 0).cross(frente).normalize(), reto = Q4().setFromUnitVectors(V5(0, 1, 0), frente);
    for (let o of lascas) {
      let { vira, raio, longe, alvo } = o.userData;
      o.position.copy(raio).multiplyScalar(longe * (0.62 + 0.38 * P.abre)).lerp(frente.clone().multiplyScalar(alvo[0] * 1.6).addScaledVector(V5(0, 1, 0), alvo[1]).addScaledVector(lado, alvo[2]), P.voa), o.quaternion.copy(vira).slerp(reto, P.voa), o.scale.set(1, 0.45 + 0.55 * P.abre, 1);
    }
    for (let o of soltas) o.position.set(Math.sin(o.userData.a) * o.userData.r * 0.4 * P.abre, o.userData.y * P.abre, Math.cos(o.userData.a) * o.userData.r * P.abre * 0.9);
    luz.material.emissiveIntensity = Math.min(1.1, P.luz * 0.8), luz.scale.setScalar(0.7 + 0.3 * Math.min(2, P.luz));
  });
}
function gela(material, { forca = 1, resto = 0.14, repouso, pescoco = 1e6 } = {}) {
  let antes = material.onBeforeCompile, u = { uGelo: { value: forca }, uResto: { value: resto }, uCorpo: { value: repouso ?? new THREE7.Matrix4() }, uPescoco: { value: pescoco } };
  material.onBeforeCompile = (s, r) => {
    antes?.call(material, s, r), Object.assign(s.uniforms, u), s.vertexShader = s.vertexShader.replace("#include <common>", `#include <common>
uniform mat4 uCorpo; varying float vAltura;`).replace("#include <begin_vertex>", `#include <begin_vertex>
vAltura = (uCorpo * vec4(position, 1.)).y;`), s.fragmentShader = s.fragmentShader.replace("#include <common>", `#include <common>
uniform float uGelo; uniform float uResto; uniform float uPescoco; varying float vAltura;`).replace("#include <color_fragment>", `#include <color_fragment>
				{ float claro = dot(diffuseColor.rgb, vec3(.3, .59, .11));
				vec3 azul = claro < .2 ? mix(vec3(.004, .026, .085), vec3(.03, .15, .33), claro / .2) : claro < .55 ? mix(vec3(.03, .15, .33), vec3(.2, .47, .69), (claro - .2) / .35) : mix(vec3(.2, .47, .69), vec3(.55, .8, .93), min(1., (claro - .55) / .35));
				// Rust, leather and gold still show, dulled, under the ice.
				float quente = smoothstep(.04, .2, diffuseColor.r - diffuseColor.b) * .58 * (1. - smoothstep(uPescoco - .06, uPescoco, vAltura)); // but not in a face
				diffuseColor.rgb = mix(diffuseColor.rgb, azul, uGelo * (1. - max(uResto, quente)));
				diffuseColor.rgb *= mix(vec3(1.), vec3(.74, .84, .96), quente * uGelo); }`).replace("#include <opaque_fragment>", `{ vec3 paraCima = inverseTransformDirection(normal, viewMatrix); float neve = smoothstep(.78, .98, paraCima.y);
				outgoingLight = mix(outgoingLight, vec3(.86, .93, .98), neve * .42 * uGelo);
				outgoingLight += pow(1. - clamp(abs(dot(normal, normalize(vViewPosition))), 0., 1.), 4.) * vec3(.14, .3, .4) * uGelo; }
				#include <opaque_fragment>`);
  };
  let chave = material.customProgramCacheKey?.() ?? "";
  return material.customProgramCacheKey = () => chave + "gelo", material.needsUpdate = !0, u;
}
function crosta(b, { quantos = 1 } = {}) {
  let h = b.alto, at = b.corpo.at;
  b.poe(b.poses.pronto), b.corpo.rested(), b.root.updateMatrixWorld(!0);
  let prende2 = (osso, o, p) => {
    let B = b.bones[osso];
    if (!B) return;
    B.add(o);
    let inv = B.getWorldQuaternion(Q4()).invert();
    return o.quaternion.premultiply(inv), o.scale.multiplyScalar(1 / B.getWorldScale(V5()).x), o.position.copy(B.worldToLocal(p.clone())), o;
  }, pontas = [], pingo = (osso, p, l) => {
    let o = lasca(l * h, 0.016 * h * (0.8 + l * 4), "#b9e2f4", 4), g = new THREE7.Group();
    o.rotation.x = Math.PI, g.add(o), pontas.push(prende2(osso, g, p));
  };
  for (let [s, lado] of [["Left", -1], ["Right", 1]]) {
    let [A2, B, C] = [at[s + "Arm"], at[s + "ForeArm"], at[s + "Hand"]];
    for (let i = 0; i < 3; i++) {
      let o = lasca((0.07 + 0.045 * dado2(i + lado * 3)) * h, 0.022 * h, i % 2 ? "#c9ecfb" : "#8cc6e4");
      o.rotation.set(lado * (0.3 + i * 0.32), 0, 0.5 - i * 0.45), i < 1 + quantos * 2 && prende2(s + "Arm", o, A2.clone().add(V5((0.02 - i * 0.03) * h, 0.03 * h, lado * (0 + i * 0.012) * h)));
    }
    pingo(s + "ForeArm", B.clone().lerp(C, 0.25).add(V5(0, -0.035 * h, 0)), 0.075), quantos > 0.5 && pingo(s + "ForeArm", B.clone().lerp(C, 0.62).add(V5(0, -0.03 * h, 0)), 0.05);
    let F = at[s + "Foot"];
    for (let i = 0; i < 4; i++) {
      let a = i * 1.55 + (lado > 0 ? 0.4 : 1.1), o = lasca((0.06 + 0.07 * dado2(i * 3 + lado)) * h, 0.026 * h, i % 2 ? "#c9ecfb" : "#8cc6e4");
      o.rotation.set(Math.cos(a) * 0.5, 0, -Math.sin(a) * 0.5), i < 1 + quantos * 3 && prende2(s + "Foot", o, V5(F.x + 0.03 * h + Math.sin(a) * 0.055 * h, 0, F.z + Math.cos(a) * 0.055 * h));
    }
  }
  return pontas.filter(Boolean);
}

// pagina/armas_criaturas.js
import * as THREE8 from "three";
function foice() {
  let fora = [[0, 0.05], [0.16, 0.075], [0.34, 0.03], [0.5, -0.08], [0.62, -0.26]], dentro = [[0.62, -0.26], [0.44, -0.12], [0.29, -0.045], [0.14, -0.02], [0, -0.03]], a = [...fora, ...dentro.slice(1)].map(([x, y]) => [x + 0.02, 0.86 + y]), m = a.map(([x, y], i) => i < 5 ? [x, y - (i === 4 ? 0 : 0.018)] : [x, y + 0.012]), folha2 = pinta(lamina(a, m, 0.016), "#8f999d", { feito: "metal", mancha: 0.07, sombra: (v) => v.y < 0.86 - 0.02 - (v.x > 0.3 ? (v.x - 0.3) * 0.6 : 0) ? 1.3 : 0.86 });
  return junta(galho([V2(0.03, -0.62), V2(-0.02, -0.3), V2(0.012, 0.06), V2(0, 0.45), V2(0, 0.86 + 0.05)], (k) => 0.024 + 3e-3 * k, "#6e4d33", 7), folha2, poe(pinta(pilha([[-0.05, roda(6, 0.04)], [0.06, roda(6, 0.04)]]), FERRO), 0, 0.86 + 0.01), anel(0.86 - 0.07, 0.036, 0.03, "#8a6a42"), galho([V2(0, 0.3), V2(0.06, 0.32), V2(0.1, 0.33)], () => 0.014, "#6e4d33", 5), empunha(-0.08, 0.08, 0.029, "#8a6a42"));
}
function foicinha() {
  let arco3 = (r, dy, a0, a1) => Array.from({ length: 9 }, (_, i) => {
    let t = a0 + (a1 - a0) * i / 8;
    return [0.13 - Math.cos(t) * r, 0.24 + dy + Math.sin(t) * r * 1.12];
  }), fora = arco3(0.17, 0, -0.75, 2.2), dentro = arco3(0.143, -0.012, -0.7, 2.12).reverse(), a = [...fora, ...dentro], c = a.map(([x, y], i) => {
    let o = a[a.length - 1 - i];
    return [x + (o[0] - x) * 0.42, y + (o[1] - y) * 0.42];
  });
  return junta(pinta(lamina(a, c, 0.011), "#9fc0d2", { feito: "metal", mancha: 0.08, sombra: () => 1.12, brilho: { emissive: "#1d4f74", emissiveIntensity: 0.25 } }), cabo(-0.12, 0.1, 0.018, "#5c4636"), anel(0.1, 0.022, 0.03, FERRO), empunha(-0.09, 0.07, 0.0205, "#3f5168"));
}
function remo() {
  let a = [[0.02, 0.66], [0.062, 0.75], [0.075, 0.92], [0.062, 1.1], [0, 1.135], [-0.062, 1.1], [-0.075, 0.92], [-0.062, 0.75], [-0.02, 0.66]];
  return junta(cabo(-0.72, 0.66 + 0.12, 0.022, "#74583c", 7), pinta(lamina(a, a.map(([x, v]) => [x * 0.3, 0.66 + (v - 0.66) * 0.9 + 0.02]), 0.016), "#86694a", { feito: "madeira", mancha: 0.1, sombra: (v) => 1.05 - Math.max(0, v.y - 0.66 - 0.25) * 1.1 }), poe(cabo(-0.05, 0.05, 0.02, "#74583c", 6), 0, -0.73, 0, Math.PI / 2), empunha(-0.09, 0.09, 0.026, "#6b6f5c"), [0.42, 0.45, 0.48].map((v) => anel(v, 0.0245, 0.02, "#b5a076")));
}
function halo(r, cor, forca = 0.7) {
  let c = Object.assign(document.createElement("canvas"), { width: 64, height: 64 }), g = c.getContext("2d"), luz = g.createRadialGradient(32, 32, 0, 32, 32, 32);
  luz.addColorStop(0, "rgba(255,255,255,1)"), luz.addColorStop(0.3, "rgba(255,255,255,.42)"), luz.addColorStop(1, "rgba(255,255,255,0)"), g.fillStyle = luz, g.fillRect(0, 0, 64, 64);
  let s = new THREE8.Sprite(new THREE8.SpriteMaterial({ map: new THREE8.CanvasTexture(c), color: cor, transparent: !0, opacity: forca, blending: THREE8.AdditiveBlending, depthWrite: !1 }));
  return s.scale.setScalar(r * 2), s;
}
function brasa(r, longe, cor) {
  return junta(new THREE8.Mesh(new THREE8.IcosahedronGeometry(r, 1), new THREE8.MeshBasicMaterial({ color: cor })), halo(longe, cor, 0.55));
}
function lampiao() {
  let vidro = pinta(pilha([[-0.182, roda(6, 0.04)], [-0.15, roda(6, 0.05)], [-0.1, roda(6, 0.05)], [-0.068, roda(6, 0.036)]]), "#e9a24a", { feito: "papel", mancha: 0.16, sombra: (v) => 1.3 - Math.abs(v.y + 0.135) * 9, brilho: { emissive: "#c4610f", emissiveIntensity: 0.55 } }), chama = pinta(pilha([[-0.165, roda(5, 0.012)], [-0.145, roda(5, 0.021)], [-0.12, roda(5, 0.012)], [-0.092, roda(5, 1e-3)]]), "#fff0c0", { feito: "papel", brilho: { emissive: "#ffcf6a", emissiveIntensity: 1 } });
  chama.name = "pedra", chama.scale.set(2.3, 1, 2.3);
  let barra2 = (a) => galho([V2(Math.cos(a) * 0.042, -0.188, Math.sin(a) * 0.042), V2(Math.cos(a) * 0.056, -0.15, Math.sin(a) * 0.056), V2(Math.cos(a) * 0.056, -0.1, Math.sin(a) * 0.056), V2(Math.cos(a) * 0.04, -0.062, Math.sin(a) * 0.04)], () => 62e-4, "#4a4038", 4), h = halo(0.2, "#ffa94a", 0.6);
  return h.position.y = -0.125, junta(poe(pinta(new THREE8.TorusGeometry(0.024, 55e-4, 4, 8), "#4a4038", { feito: "metal" }), 0, -0.012), pinta(pilha([[-0.072, roda(6, 0.06)], [-0.06, roda(6, 0.064)], [-0.046, roda(6, 0.03)], [-0.034, roda(6, 0.012)]]), "#5a4c3e", { feito: "metal" }), vidro, chama, Array.from({ length: 6 }, (_, i) => barra2(i * Math.PI * 2 / 6)), pinta(pilha([[-0.208, roda(6, 0.046)], [-0.196, roda(6, 0.058)], [-0.18, roda(6, 0.052)]]), "#5a4c3e", { feito: "metal" }), h);
}
function lancaDeGelo() {
  let gelo2 = (g, k = 1) => pinta(g, "#5e9fcc", { feito: "metal", mancha: 0.3, sombra: (v) => k * (0.72 + (v.y + 0.7) * 0.26), brilho: { emissive: "#0f3f78", emissiveIntensity: 0.3 } }), lasca2 = (x, y, z, l, r, a, b) => {
    let o = gelo2(new THREE8.ConeGeometry(r, l, 5).translate(0, l / 2, 0), 1.12);
    return o.position.set(x, y, z), o.rotation.set(b, 0, a), o;
  };
  return junta(gelo2(pilha([[-0.74, roda(6, 4e-3)], [-0.6, roda(6, 0.026)], [-0.2, roda(6, 0.022, 0.026, 0.3)], [0.2, roda(6, 0.028)], [0.6, roda(6, 0.024, 0.028, 0.4)], [0.86, roda(6, 0.034)]])), gelo2(pilha([[0.8, roda(6, 0.03)], [0.92, roda(6, 0.066, 0.034)], [1.06, roda(6, 0.05, 0.028)], [1.34, roda(6, 2e-3)]]), 1.15), lasca2(0.02, 0.84, 0, 0.2, 0.024, -0.7, 0), lasca2(-0.02, 0.8, 0, 0.17, 0.022, 0.75, 0), lasca2(0, 0.78, 0.02, 0.13, 0.018, 0, 0.7), lasca2(0.015, 0.42, 0, 0.1, 0.014, -0.8, 0.2), lasca2(-0.015, -0.42, 0, 0.09, 0.013, 2.2, 0.1));
}
function ticao2() {
  let chama = (x, y, z, l, g, cor, t) => poe(pinta(pilha([[0, roda(5, g * 0.7)], [l * 0.28, roda(5, g)], [l * 0.62, roda(5, g * 0.55)], [l, roda(5, 2e-3)]]), cor, { mancha: 0.4, brilho: { emissive: cor, emissiveIntensity: 0.75 } }), x, y, z, t), brasa2 = pinta(pilha([[0.44, roda(6, 0.034)], [0.52, roda(6, 0.038)], [0.58, roda(6, 0.02)]]), "#d9481a", { mancha: 0.5, brilho: { emissive: "#c23a08", emissiveIntensity: 0.8 } });
  return brasa2.name = "pedra", junta(galho([V2(0.01, -0.16), V2(-8e-3, 0.02), V2(0.014, 0.22), V2(-4e-3, 0.46)], (k) => 0.022 + 0.012 * k, "#352b27", 7), galho([V2(0.01, 0.26), V2(0.05, 0.31), V2(0.07, 0.37)], (k) => 0.011 - 5e-3 * k, "#352b27", 5), brasa2, chama(0, 0.5, 0, 0.17, 0.034, "#e8641c", 0.12), chama(0.018, 0.5, 0.012, 0.12, 0.024, "#ffa838", -0.3), empunha(-0.08, 0.08, 0.0255, "#3f3029"));
}
var machadinha2 = () => {
  let o = machado({ dentes: !1 });
  return o.scale.set(0.82, 0.86, 0.82), o;
};
function sinoRachado() {
  let s = corpoDeSino(0.085, 0.15, "#77673f");
  s.rotation.z = Math.PI;
  let racha = pinta(lamina([[0, -0.035], [0.012, -0.075], [-4e-3, -0.1], [0.014, -0.15], [-0.012, -0.15], [-0.018, -0.1], [-4e-3, -0.075]], Array(7).fill([0, -0.1]), 4e-3), "#1d1a16", { feito: "couro" });
  return racha.position.z = 0.072, junta(galho([V2(0, 0.09), V2(4e-3, 0.04), V2(0, 0)], () => 55e-4, "#b59a6c", 4), s, racha);
}
function estilhaco() {
  let gelo2 = (l, r, cor) => pinta(pilha([[-l * 0.42, roda(5, 1e-3)], [-l * 0.12, roda(5, r)], [l * 0.1, roda(5, r * 0.86)], [l * 0.58, roda(5, 1e-3)]]), cor, { feito: "metal", mancha: 0.18, sombra: (v) => 0.85 + v.y / l * 0.5, brilho: { emissive: "#1d6fb0", emissiveIntensity: 0.45 } }), g = junta(gelo2(0.44, 0.052, "#8fd0ee"), poe(gelo2(0.17, 0.02, "#d2f0fb"), 0.085, -0.1), poe(gelo2(0.14, 0.017, "#d2f0fb"), -0.07, -0.13), poe(gelo2(0.1, 0.014, "#5fa6d6"), 0.03, -0.2, 0.06));
  return g.rotation.z = -Math.PI / 2, g.position.x = 0.36, junta(g);
}
function aurora() {
  let o = pinta(new THREE8.IcosahedronGeometry(0.05, 1), "#ffd9a0", { feito: "papel", mancha: 0.12, brilho: { emissive: "#e0701a", emissiveIntensity: 0.5 } }), raio = (a, l) => {
    let r = pinta(pilha([[0.075, roda(4, 2e-3)], [0.095, roda(4, 0.011)], [0.075 + l, roda(4, 1e-3)]]), "#f7a865", { feito: "papel", brilho: { emissive: "#d8541a", emissiveIntensity: 0.55 } });
    return r.rotation.x = a, r;
  }, g = junta(o, Array.from({ length: 10 }, (_, i) => raio(i * Math.PI / 5, i % 2 ? 0.035 : 0.065)));
  return g.position.x = 0.17, junta(g);
}
var nada2 = () => new THREE8.Group();
Object.assign(DAS_CRIATURAS, {
  foice: { nome: "Foice do Ceifador", faz: foice, chaves: PESADA, duas: !0, vira: "chapa", corre: !0, alcance: 1.6 },
  foicinha: { nome: "Foice Fria", faz: foicinha, chaves: CHAVES, alcance: 1.1 },
  remo: { nome: "Remo", faz: remo, chaves: CAJADO, duas: !0, vira: "chapa", corre: !0, alcance: 1.7 },
  lanca_de_gelo: { nome: "Lan\xE7a de Gelo", faz: lancaDeGelo, chaves: LANCA, duas: !0, vira: "chapa", corre: !0, alcance: 1.8 },
  ticao_da_carvoaria: { nome: "Ti\xE7\xE3o", faz: ticao2, chaves: CHAVES, muda: ARMAS.malho_de_ferrador.muda, alcance: 1 },
  punhos: { nome: "Punhos", faz: nada2, chaves: PUNHOS, duas: !0, alcance: 0.9 },
  ordem: { nome: "Uma ordem", faz: nada2, chaves: GESTOS, duas: !0, tiro: "arcano", luz: "estilhaco" },
  amanhecer: { nome: "O que sobrou de um amanhecer", faz: nada2, chaves: GESTOS, duas: !0, tiro: "arcano", luz: "aurora" },
  estilhaco: { nome: "Estilha\xE7o", faz: estilhaco },
  aurora: { nome: "Aurora", faz: aurora },
  gestos: { nome: "M\xE3os nuas", faz: nada2, chaves: GESTOS, duas: !0, tiro: "arcano" }
});

// pagina/criaturas.js
var V6 = (x = 0, y = 0, z = 0) => new THREE9.Vector3(x, y, z), Q5 = () => new THREE9.Quaternion();
ARMAS.machadinha_de_lenha ??= { nome: "Machadinha de Lenha", faz: machadinha2, chaves: ARMAS.machado_dentado.chaves, muda: ARMAS.machado_dentado.muda, alcance: 0.95 };
var gente = (alto, mais) => ({ alto, pes: 0.8, maos: 0.92, frente: 0.05, cabeca: 0.62, elmos: {}, armas: Math.max(1, alto / 1.55), ...mais }), dedos = (...v) => Object.assign(v, { said: !0 }), CRUZ = {
  pronto: { hr: [-58, 2, 6], k: [-46, 6, -14], rn: [-0.5, 1.26, 0.5], rd: [0, 1, 0.2], ln: [0.52, 1.46, -0.16], ld: [0.95, 0.1, -0.3], lb: [0, 1, 0] },
  arma: { hr: [-84, -6, 8], c: [-14, -8, 6], k: [-50, 0, 10], rn: [-0.62, 1.52, 0.1], rd: [0.1, 1, 0], ln: [0.6, 1.2, 0], ld: [1, -0.1, 0], lb: [0, 1, 0] },
  golpe: { hr: [2, 16, -8], c: [16, 18, -6], k: [-20, 4, -10], rn: [0.74, 1.12, 0.3], rd: [0.1, 1, 0.1], ln: [-0.5, 1.36, -0.4], ld: [-0.9, 0.2, -0.5], lb: [0, 1, 0] },
  fim: { hr: [-30, 10, -6], k: [-34, 8, -12], rn: [0.42, 0.82, 0.5], rd: [0.4, 0.9, 0], ln: [0.12, 1.4, -0.56], ld: [0.3, 0.1, -0.9], lb: [0, 1, 0] },
  gesto: { hp: [0.06, -0.08, 0], hr: [-44, 14, 0], c: [-2, 16, 0], k: [-40, 2, 12], rn: [0.06, 1.66, 0.66], rd: [-0.4, 0.8, 0.2], ln: [0.22, 1.7, -0.36], ld: [0.4, 0.9, -0.2], lb: [-0.8, 0.4, 0] },
  vence: { hr: [-64, 0, 0], k: [-54, 0, 16], rn: [-0.4, 1.4, 0.44], rd: [0, 1, 0], ln: [0.46, 1.4, -0.2], ld: [1, 0, -0.3], lb: [0, 1, 0] }
}, baixo = (hr, c, k, mais) => ({ duro: 1, hp: [0, 0, 0], hr, c, k, ...mais }), BAIXO = { pronto: baixo([-34, 0, 0], [0, 4, 0], [-34, 8, 0]), arma: baixo([-44, -6, 4], [0, -18, 4], [-44, -26, 4]), golpe: baixo([-42, 40, 0], [0, 6, 0], [-46, 36, 0], { voa: 0.1, rn: [-0.4, 0.9, 0.6], ln: [-0.2, 0.96, -0.36] }), fim: baixo([-26, 4, 0], [0, 14, 0], [-26, 24, 0]), defende: baixo([-36, 0, 0], [0, 10, 0], [-36, 22, 0]), gesto: baixo([-40, 0, 0], [0, -8, 0], [-40, -14, 0]), apanha: baixo([-40, -10, 8], [0, -14, 8], [-40, -20, 18]), vence: baixo([-44, 0, 0], [0, -2, 0], [-44, -4, -6]), cai: { duro: 1 } }, REDONDO2 = {
  pronto: baixo([-38, 2, 0], [0, 4, 0], [-36, 4, -4], { rn: [-0.06, 0.92, 0.72], ln: [0.42, 1.02, 0.02] }),
  arma: baixo([-46, -10, 5], [0, -10, 4], [-40, -8, 6], { rn: [-0.3, 1.66, 0.62], ln: [0.32, 1.7, -0.3] }),
  golpe: baixo([-34, 8, 0], [0, 26, 0], [-34, 48, 0], { deita: -66, salta: 0.1, rn: [0.42, 0.86, 0.46], ln: [0.46, 0.9, 0] }),
  fim: baixo([-30, 8, 0], [0, 12, 0], [-30, 10, 0], { rn: [0.5, 0.8, 0.5], ln: [0.54, 0.86, 0] }),
  defende: baixo([-36, 2, 0], [0, 10, 0], [-36, 10, 4], { rn: [0.4, 1.2, 0.46], ln: [0.5, 1.26, 0.1] }),
  gesto: baixo([-40, -4, 0], [0, -6, 0], [-38, -8, 0], { rn: [-0.3, 1.6, 0.7], ln: [0.36, 1.64, -0.3] }),
  apanha: baixo([-44, -14, 10], [0, -10, 8], [-44, -14, 14], { rn: [-0.4, 1.1, 0.66], ln: [0.3, 1.4, -0.1] }),
  vence: baixo([-46, 0, 0], [0, -2, 0], [-46, -4, 8], { rn: [-0.1, 0.9, 0.7], ln: [0.36, 1, -0.1] }),
  cai: { duro: 1 }
}, BRUMA = {
  pronto: { hr: [-50, 6, 0], rn: [0.16, 0.98, 0.5], ed: dedos(0.7, -0.5, 0.2), rd: [0.2, 0.2, -0.95], maoD: "garra", ln: [0.5, 1.06, 0.02], ld: [0.8, -0.5, 0], lb: [0.2, 0.2, 0.95], maoE: "garra", barra: [-0.06, 0, 0], gira: [-10, 0] },
  arma: { hp: [-0.1, 0.06, 0], hr: [-54, -16, 4], c: [-8, -14, 3], rn: [-0.4, 1.72, 0.56], ed: dedos(-0.1, 0.95, 0.2), rd: [0.1, 0, -0.95], maoD: "garra", ln: [0.36, 1.76, -0.26], ld: [0.3, 0.95, -0.1], lb: [0, 0, 1], maoE: "garra", barra: [0.24, 0, 0], gira: [22, 0] },
  golpe: { hp: [0.24, 0, 0], hr: [-28, 20, -2], c: [4, 4, -1], k: [-30, -8, -4], rn: [0.98, 1.44, 0.34], ed: dedos(0.97, -0.12, 0), rd: [0, 0.2, -1], maoD: "garra", ln: [0.94, 1.62, -0.12], ld: [0.98, 0.05, 0], lb: [0, 0.2, 1], maoE: "garra", barra: [-0.5, 0.16, 0], gira: [-46, 0] },
  fim: { hp: [0.08, 0, 0], hr: [-40, 18, 0], barra: [-0.26, 0.06, 0], gira: [-26, 0] },
  defende: { hr: [-48, 2, 0], barra: [0.1, 0, 0], gira: [12, 0] },
  gesto: { hp: [0, 0.08, 0], hr: [-50, -8, 0], rn: [-0.3, 1.5, 0.7], ed: dedos(-0.3, 0.7, 0.6), rd: [0.5, 0, -0.8], maoD: "aberta", ln: [0.56, 1.56, -0.2], ld: [0.7, 0.7, -0.1], lb: [-0.3, 0.1, 0.9], maoE: "aberta", barra: [0.08, 0, 0], gira: [10, 0] },
  apanha: { hp: [-0.14, 0, 0], hr: [-50, -26, 10], barra: [0.34, 0.1, 0], gira: [40, 0] },
  vence: { hr: [-50, 0, 0], barra: [-0.04, 0, 0] }
}, RAINHA = {
  pronto: { hp: [0, 0, 0], hr: [-54, 0, 0], c: [-6, -3, 0], k: [-42, -2, -2], rn: [-0.12, 0.98, 0.58], ed: dedos(0.7, -0.5, 0.5), rd: [0.3, 0.2, -0.9], maoD: "ordem", ln: [0.3, 1, 0.1], ld: [0.4, -0.1, 0.85], lb: [0.3, 0.9, 0], maoE: "calma" },
  arma: { hp: [-0.05, 0, 0], hr: [-66, -6, 3], c: [-10, -8, 3], k: [-46, -4, 4], rn: [-0.44, 1.8, 0.4], ed: dedos(0.05, 1, 0.1), rd: [0, 0, -1], maoD: "aberta", brilha: 1, ln: [0.36, 0.96, -0.04], ld: [0.7, -0.6, -0.1], lb: [0, 0.5, -0.8], maoE: "ordem" },
  golpe: { hp: [0.07, -0.05, 0], hr: [-34, 5, -2], c: [4, 6, -1], k: [-34, 4, -3], rn: [0.76, 1.12, 0.32], ed: dedos(0.97, -0.24, 0), rd: [0, 0.1, -1], maoD: "ordem", brilha: 1, ln: [-0.18, 0.92, -0.36], ld: [-0.5, -0.8, -0.2], lb: [0.7, -0.4, 0], maoE: "aberta" },
  fim: { hp: [0.03, -0.02, 0], hr: [-44, 2, -1], c: [0, 3, 0], k: [-38, 2, -2], rn: [0.42, 0.86, 0.5], ed: dedos(0.6, -0.75, 0.2), rd: [0.3, 0.1, -0.9], maoD: "ordem", ln: [0.1, 0.94, -0.2], ld: [0.3, -0.9, -0.1], lb: [0.7, 0.3, 0], maoE: "calma" },
  defende: { hp: [-0.04, -0.03, 0], hr: [-52, 0, 0], c: [-4, -2, 0], k: [-46, 4, 3], rn: [0.42, 1.36, 0.34], ed: dedos(0.12, 1, 0.05), rd: [0, 0, -1], maoD: "palma", ln: [0.26, 1.1, 0.1], ld: [0.2, 0.6, 0.7], lb: [-0.7, 0.6, 0], maoE: "calma" },
  gesto: { hp: [0, 0.01, 0], hr: [-54, -6, 0], c: [-6, -8, 0], k: [-44, -14, 0], rn: [-0.36, 1.62, 0.66], ed: dedos(-0.25, 0.9, 0.35), rd: [0.35, -0.1, -0.9], maoD: "aberta", ln: [0.52, 1.7, -0.22], ld: [0.45, 0.88, -0.1], lb: [-0.2, 0.1, 0.95], maoE: "aberta" },
  apanha: { maoD: "garra", maoE: "aberta" },
  vence: { hr: [-56, -2, 0], c: [-4, -4, 0], k: [-50, -8, 2], rn: [-0.1, 1, 0.56], ed: dedos(0.5, -0.7, 0.4), rd: [0.5, 0.2, -0.8], maoD: "ordem", ln: [0.3, 1.02, 0.1], ld: [0.4, -0.1, 0.85], lb: [0.3, 0.9, 0], maoE: "calma" },
  cai: { maoD: "calma", maoE: "calma" }
}, TORMENTA = {
  pronto: { hp: [0, -0.1, 0], hr: [-50, 12, 0], c: [-6, 14, 0], k: [-44, 4, -3], rn: [-0.1, 0.92, 0.62], ed: dedos(0.75, -0.1, 0.4), rd: [0.1, 0.5, -0.8], maoD: "garra", ln: [0.5, 1.02, -0.02], ld: [0.95, 0.1, -0.1], lb: [0, 0.5, 0.8], maoE: "garra" },
  arma: { hp: [-0.12, -0.17, 0.02], hr: [-96, 2, 5], c: [-22, 8, 5], k: [-54, 6, 6], rn: [-0.6, 0.86, 0.46], ed: dedos(-0.6, -0.35, 0.6), rd: [0.1, 0.9, 0.3], maoD: "garra", brilha: 1, ln: [-0.3, 0.98, 0.64], ld: [-0.6, -0.15, 0.75], lb: [0.1, 0.95, 0], maoE: "garra", lf: [0.4, 0.12, -30], rf: [-0.4, -0.06, -80] },
  golpe: { hp: [0.18, -0.15, 0], hr: [-8, 18, -7], c: [18, 16, -5], k: [-14, 0, -9], rn: [0.72, 1.36, 0.22], ed: dedos(0.9, 0.42, 0.05), rd: [0, 0.4, -0.9], maoD: "aberta", brilha: 1, ln: [0.6, 1.16, -0.3], ld: [0.95, 0.2, -0.2], lb: [0, 0.4, 0.9], maoE: "aberta", lf: [0.52, 0.1, -12], rf: [-0.54, -0.06, -58], rh: 30 },
  fim: { hp: [0.08, -0.14, 0], hr: [-30, 18, -3], c: [8, 18, -2], k: [-32, 8, -4], rn: [0.36, 0.84, 0.5], ed: dedos(0.7, -0.5, 0.2), rd: [0.2, 0.3, -0.9], maoD: "garra", ln: [0.42, 0.9, -0.24], ld: [0.7, -0.6, -0.1], lb: [0.2, 0.3, 0.9], maoE: "garra" },
  defende: { hp: [-0.06, -0.18, 0], hr: [-56, 14, 0], c: [-6, 16, 0], k: [-52, 12, 4], rn: [0.3, 1.34, 0.34], ed: dedos(-0.1, 0.9, -0.4), rd: [-0.4, 0.3, -0.8], maoD: "garra", ln: [0.34, 1.16, 0.02], ld: [0, 0.8, 0.55], lb: [-0.7, 0.4, 0.4], maoE: "garra" },
  gesto: { hp: [0.02, -0.06, 0], hr: [-46, -10, 0], c: [-2, -20, 0], k: [-40, -34, 0], rn: [-0.5, 1.04, 0.62], ed: dedos(-0.5, -0.4, 0.7), rd: [0.6, 0.4, 0.5], maoD: "aberta", ln: [0.34, 1.1, -0.44], ld: [0.4, -0.2, -0.85], lb: [0.6, 0.6, 0.2], maoE: "aberta", lf: [0.28, -0.12, -20], rf: [-0.26, 0.16, -78] },
  apanha: { maoD: "aberta", maoE: "garra" },
  vence: { hr: [-54, 2, 0], c: [-4, 2, 0], k: [-48, -6, 3], rn: [-0.12, 0.94, 0.56], ed: dedos(0.6, -0.4, 0.4), rd: [0.2, 0.4, -0.8], maoD: "garra", ln: [0.42, 0.98, -0.02], ld: [0.8, -0.3, -0.1], lb: [0, 0.5, 0.8], maoE: "garra" },
  cai: { maoD: "calma", maoE: "calma" }
}, PEITO_E = { ln: [0.3, 1.14, 0.1], ld: [0.1, 0.5, 0.8], lb: [0.3, 0.8, -0.4], maoE: "calma" }, ALVORADA = {
  pronto: { hp: [0, -0.03, 0], hr: [-52, 6, 0], c: [-6, 8, 0], k: [-44, 16, -5], rn: [0.2, 0.98, 0.42], ed: dedos(0.5, 0.2, -0.7), rd: [0.1, 0.9, 0.3], maoD: "calma", ...PEITO_E },
  arma: { hp: [-0.05, -0.04, 0], hr: [-58, 0, 2], c: [-8, 0, 2], k: [-46, 10, 4], rn: [-0.06, 1.3, 0.5], ed: dedos(0.7, 0.35, 0.35), rd: [-0.3, 0.2, 0.9], maoD: "pede", brilha: 1, ...PEITO_E },
  golpe: { hp: [0.13, -0.1, 0], hr: [-36, 16, -3], c: [2, 14, -2], k: [-32, 8, -10], rn: [0.74, 1.24, 0.26], ed: dedos(0.95, 0.22, 0), rd: [0, 0.62, 0.72], maoD: "pede", brilha: 1, ...PEITO_E, lf: [0.42, 0.06, -14], rf: [-0.4, -0.04, -62], rh: 20 },
  fim: { hp: [0.05, -0.06, 0], hr: [-44, 12, -1], c: [-2, 12, 0], k: [-38, 18, -8], rn: [0.46, 1, 0.42], ed: dedos(0.8, -0.4, 0.1), rd: [0, 0.5, 0.8], maoD: "pede", ...PEITO_E },
  defende: { hp: [-0.05, -0.08, 0], hr: [-50, 8, 0], c: [-4, 10, 0], k: [-50, 14, 6], rn: [0.42, 1.32, 0.34], ed: dedos(0.15, 1, 0), rd: [0, 0, -1], maoD: "palma", ...PEITO_E },
  gesto: { hp: [0.02, -0.02, 0], hr: [-50, 2, 0], c: [-4, 2, 0], k: [-42, 14, -4], rn: [0.42, 1.12, 0.46], ed: dedos(0.8, 0.4, -0.25), rd: [-0.15, 0.2, 0.95], maoD: "pede", brilha: 1, ln: [0.5, 1.14, 0.04], ld: [0.75, 0.35, 0.35], lb: [-0.1, 0.2, -0.95], maoE: "pede" },
  apanha: { maoD: "aberta", ...PEITO_E, ln: [0.3, 1.2, 0.06] },
  vence: { hr: [-54, 2, 0], c: [-4, 4, 0], k: [-50, 12, -4], rn: [0.2, 0.98, 0.42], ed: dedos(0.5, 0.2, -0.7), rd: [0.1, 0.9, 0.3], maoD: "calma", ...PEITO_E },
  cai: { maoD: "pede", maoE: "calma" }
}, MANGA = { ln: [0.16, 1.06, 0.26], ld: [-0.1, 0.05, 0.98], lb: [0.3, 0.9, 0], maoE: "calma" }, SILENCIO = {
  pronto: { hp: [0, 0, 0], hr: [-54, 0, 0], c: [-4, 0, 0], k: [-46, 8, 0], rn: [0.22, 1, 0.38], ed: dedos(0.4, 0.05, -0.85), rd: [0.1, 0.95, 0.1], maoD: "calma", ...MANGA },
  arma: { hp: [-0.03, 0, 0], hr: [-60, -2, 2], c: [-6, -2, 2], k: [-46, 4, 3], rn: [-0.02, 1.38, 0.5], ed: dedos(0.05, 1, 0.1), rd: [0, 0, -1], maoD: "palma", ...MANGA },
  golpe: { hp: [0.05, 0, 0], hr: [-36, 3, -1], c: [2, 4, 0], k: [-34, 8, -2], rn: [0.68, 1.3, 0.3], ed: dedos(0.3, 0.95, 0), rd: [0, 0, -1], maoD: "palma", ...MANGA },
  fim: { hp: [0.02, 0, 0], hr: [-44, 2, 0], c: [0, 2, 0], k: [-40, 8, 0], rn: [0.46, 1.14, 0.42], ed: dedos(0.8, 0.3, 0), rd: [0, 0.2, -0.95], maoD: "ordem", ...MANGA },
  defende: { hp: [-0.03, 0, 0], hr: [-50, 2, 0], c: [-2, 4, 0], k: [-50, 12, 4], rn: [0.4, 1.34, 0.36], ed: dedos(0.1, 1, 0), rd: [0, 0, -1], maoD: "palma", ...MANGA },
  gesto: { hp: [0, 0, 0], hr: [-62, 0, 0], c: [-6, 0, 0], k: [-56, 6, -4], rn: [0.27, 1.38, 0.35], ed: dedos(-0.12, 0.98, -0.1), rd: [-0.75, 0.1, -0.6], maoD: "aponta", ...MANGA },
  apanha: { maoD: "aberta", maoE: "aberta" },
  vence: { hr: [-62, 0, 0], c: [-6, 0, 0], k: [-58, 2, 4], rn: [0.27, 1.38, 0.35], ed: dedos(-0.12, 0.98, -0.1), rd: [-0.75, 0.1, -0.6], maoD: "aponta", ...MANGA },
  cai: { maoD: "calma", maoE: "calma" }
}, asa = (atras, sobe) => ({ AsaE: [atras, 0, sobe], AsaD: [-atras, 0, -sobe] }), ASAS = {
  pronto: { hp: [0, -0.14, 0], hr: [-68, 10, 0], c: [-8, 14, 0], k: [-46, 2, -3], rn: [-0.02, 1, 0.6], ed: dedos(0.8, 0.1, 0.3), rd: [0.1, 0.5, -0.8], maoD: [1, 1, 0], ln: [0.5, 1.12, 0.02], ld: [0.9, 0.3, 0], lb: [0, 0.4, 0.9], maoE: [1, 1, 0], ossos: asa(-16, 4) },
  arma: { hr: [-78, -4, 4], c: [-10, -4, 4], k: [-50, 2, 6], rn: [-0.44, 1.56, 0.46], ed: dedos(-0.1, 0.9, 0.3), rd: [-0.2, 0.2, -0.9], maoD: [1, 1, 0], ln: [0.46, 1.24, 0.04], ld: [0.9, 0.4, 0], lb: [0, 0.4, 0.9], maoE: [1, 1, 0], ossos: asa(-14, 26) },
  golpe: { hr: [-30, 18, -4], c: [8, 18, -2], k: [-28, 0, -6], rn: [0.76, 1.12, 0.22], ed: dedos(0.95, 0.2, 0), rd: [0, 0.3, -0.95], maoD: [1, 1, 0], ln: [0.42, 1.36, -0.16], ld: [0.8, 0.6, 0], lb: [0, 0.4, 0.9], maoE: [1, 1, 0], ossos: asa(34, -8) },
  fim: { hr: [-48, 14, -2], rn: [0.44, 0.76, 0.42], ed: dedos(0.7, -0.5, 0), rd: [0.2, 0.3, -0.9], maoD: [1, 1, 0], ln: [0.4, 1, 0], ld: [0.9, 0, 0], lb: [0, 0.4, 0.9], maoE: [1, 1, 0], ossos: asa(16, 0) },
  defende: { hr: [-60, 14, 0], rn: [0.3, 1.3, 0.34], ed: dedos(0, 0.95, -0.3), rd: [-0.3, 0.2, -0.9], maoD: [1, 1, 0], maoE: [1, 1, 0], ossos: asa(-46, 0) },
  gesto: { hr: [-70, -6, 0], k: [-50, -14, 0], rn: [-0.34, 1.6, 0.6], ed: dedos(-0.2, 0.9, 0.4), rd: [0.3, 0, -0.9], maoD: [1, 1, 0], ln: [0.44, 1.68, -0.2], ld: [0.4, 0.9, -0.1], lb: [-0.2, 0.1, 0.9], maoE: [1, 1, 0], ossos: asa(-14, 30) },
  apanha: { maoD: [1, 1, 0], maoE: [1, 1, 0], ossos: asa(24, 10) },
  vence: { hr: [-66, 0, 0], k: [-54, -6, 3], maoD: [0.6, 0.6, 0], maoE: [0.6, 0.6, 0], ossos: asa(-10, 18) },
  cai: { maoD: [0.7, 0.7, 0], maoE: [0.7, 0.7, 0], ossos: asa(0, 34) },
  voo: { face: 2, voa: 0.5, hp: [0, 0, 0], hr: [-62, 20, 0], c: [-6, 18, 0], k: [-46, 4, 0], rn: [0.5, 1.2, 0.42], ed: dedos(0.7, -0.5, 0), rd: [0, 0.2, -0.95], maoD: [1, 1, 0], ln: [0.52, 1.24, -0.1], ld: [0.8, -0.5, 0], lb: [0, 0.2, 0.95], maoE: [1, 1, 0], lf: [-0.2, -0.06, -20], rf: [-0.36, 0.1, -40], lu: 0.24, ru: 0.3, lh: 50, rh: 60, ossos: asa(-24, 34) }
}, ARREMESSO = {
  arma: { hp: [-0.14, -0.1, 0.02], hr: [-84, -8, 6], c: [-10, -12, 6], k: [-52, 0, 8], rn: [-0.5, 1.6, 0.42], rd: [0.97, 0.2, 0.06], rs: 0.95, ls: void 0, ln: [0.62, 1.36, -0.02], ld: [0.95, 0.25, 0], lb: [0, 0.9, 0.2] },
  golpe: { hp: [0.3, -0.3, 0], hr: [-26, 30, -5], c: [8, 28, -3], k: [-26, 4, -7], rn: [0.32, 0.98, 0.3], rd: [0.99, -0.1, 0.02], rs: 1.36, ls: 0.3, ld: [0.4, -0.1, 0.9], lf: [0.68, 0.1, -12], rf: [-0.74, -0.08, -58], rh: 36 }
}, BORDOADA = {
  arma: { hp: [-0.08, -0.03, 0], hr: [-70, -8, 5], c: [-10, -10, 5], k: [-50, 0, 7], rn: [-0.3, 1.66, 0.42], rd: [-0.55, 0.83, 0.04], rs: 0.98, ls: -0.32, ld: [0.4, 0.4, 0.75] },
  golpe: { hp: [0.18, -0.08, 0], hr: [-32, 16, -4], c: [6, 26, -3], k: [-32, 16, -6], rn: [0.56, 1.04, 0.34], rd: [0.9, -0.43, 0.04], rs: 1.04, ls: -0.28, ld: [0.5, -0.4, 0.75] },
  fim: { hp: [0.08, -0.06, 0], hr: [-42, 12, -2], c: [0, 20, 0], k: [-38, 14, 2], rn: [0.36, 0.84, 0.42], rd: [0.72, -0.69, 0.06], rs: 1, ls: -0.26, ld: [0.4, -0.5, 0.75] }
};
function chapeuVelho(v) {
  let r = Math.hypot(v.x, v.z), a = Math.atan2(v.z, v.x);
  if (v.y > 0.905 && r < 0.125) {
    let h = (v.y - 0.905) / 0.09, fino = 1 - 0.6 * Math.min(1, h);
    v.x = v.x * fino - 0.085 * h * h, v.z = v.z * fino + 0.03 * h * h, v.y = 0.905 + h * 0.235 - 0.05 * h * h * h;
  } else if (r > 0.105 && v.y > 0.77) {
    let longe = r - 0.105, roido = 0.84 + 0.15 * Math.sin(a * 3 + 0.9) + 0.09 * Math.sin(a * 7 + 2), k = (0.105 + longe * roido) / r;
    v.x *= k, v.z *= k;
    let frente = Math.max(0, Math.cos(a));
    v.y += longe * 0.22 * frente - (longe * (0.36 + 0.26 * Math.sin(a * 2 + 2.2)) + longe * longe * 1.4) * (1 - frente);
  }
}
function semRosto(v) {
  v.x > 0.056 && v.y > 0.768 && v.y < 0.888 && Math.abs(v.z) < 0.063 && (v.x = 0.056 - (0.063 - Math.abs(v.z)) * 0.5);
}
var CEIFA = {
  pronto: { hp: [0, -0.05, 0], hr: [-56, 4, 0], c: [-6, 6, 0], k: [-44, 12, -4], rn: [-0.38, 1.2, 0.56], rd: [0.05, 0.99, 0.03], planta: 1, ls: void 0, ln: [0.36, 0.96, 0.02], ld: [0.8, -0.4, 0.2], lb: [0.1, 0.8, 0.4] },
  arma: { hp: [-0.12, -0.08, 0.02], hr: [-78, -4, 6], c: [-10, -8, 6], k: [-50, 6, 8], rn: [-0.56, 1.44, 0.44], rd: [-0.55, 0.83, 0.05], ls: void 0, ln: [0.4, 1.24, 0.04], ld: [0.9, 0.3, 0], lb: [0, 0.9, 0.3] },
  golpe: { hp: [0.18, -0.24, 0], hr: [-24, 20, -6], c: [12, 24, -4], k: [-28, 4, -8], rn: [0.6, 0.9, 0.36], rd: [0.99, -0.06, 0.06] }
}, REMO = {
  pronto: { hp: [0, -0.03, 0], hr: [-56, 2, 0], c: [-6, 3, 0], k: [-46, 10, -3], rn: [-0.34, 1.16, 0.56], rd: [0.02, 1, 0.02], planta: 1, ls: void 0, ln: [0.3, 0.98, 0.08], ld: [0.6, -0.4, 0.5], lb: [0.2, 0.8, 0.2] },
  arma: { hp: [-0.1, -0.1, 0.02], hr: [-74, -4, 5], c: [-12, -6, 5], k: [-52, 4, 8], rn: [-0.44, 1.5, 0.4], rd: [-0.5, 0.86, 0.02], rs: 1, ls: -0.34, ld: [0.4, 0.4, 0.75] },
  golpe: { hp: [0.17, -0.2, 0], hr: [-30, 20, -5], c: [8, 22, -3], k: [-32, 4, -7], rn: [0.44, 1, 0.34], rd: [0.95, -0.3, 0.04], rs: 1.06, ls: -0.3, ld: [0.5, -0.4, 0.75], lf: [0.52, 0.1, -12], rf: [-0.56, -0.08, -58], rh: 30 },
  fim: { hp: [0.06, -0.16, 0], hr: [-42, 16, -2], c: [2, 18, 0], rn: [0.2, 0.8, 0.44], rd: [0.8, -0.58, 0.1], rs: 1, ls: -0.28, ld: [0.4, -0.5, 0.75] }
}, CRIATURAS = {
  // Campos de Trigal
  espantalho_torto: { nome: "Espantalho Torto", alto: 1.66, gente: gente(1.66, { roupa: {}, muda: CRUZ }), arma: "punhos" },
  corvo_do_restolho: { nome: "Corvo-do-Restolho", alto: 0.72, bicho: { forma: "corvo" } },
  raposa_gatuna: { nome: "Raposa Gatuna", alto: 0.86, bicho: { forma: "raposa", cresce: { Cabeca1: 1.12 } } },
  javali_ruivo: { nome: "Javali Ruivo", alto: 1.06, bicho: { forma: "javali" } },
  salteador: { nome: "Salteador", alto: 1.52, gente: gente(1.52, { roupa: {} }), arma: "machadinha_de_lenha" },
  ceifador_de_palha: { nome: "O Ceifador de Palha", alto: 2.6, gente: gente(2.6, { roupa: {}, molda: chapeuVelho, muda: CEIFA }), arma: "foice" },
  // Bosque de Cobre
  lobo_de_cobre: { nome: "Lobo-de-Cobre", alto: 1.22, bicho: { forma: "lobo" } },
  urso_sonolento: { nome: "Urso Sonolento", alto: 1.42, bicho: { forma: "urso" } },
  cogumelo_andante: { nome: "Cogumelo Andante", alto: 1.18, gente: gente(1.18, { roupa: {}, pes: 0.36, muda: BAIXO }), arma: "punhos" },
  tecela_de_folhas: { nome: "Tecel\xE3-de-Folhas", alto: 1.1, bicho: { forma: "tecela" } },
  carvoeiro_renegado: { nome: "Carvoeiro Renegado", alto: 1.62, gente: gente(1.62, { roupa: {} }), arma: "ticao_da_carvoaria" },
  lobo_claro: { nome: "Lobo de Pelo Claro", alto: 1.3, bicho: { forma: "lobo", arquivo: "lobo_de_cobre", pele: "lobo_claro" } },
  velha_galhada: { nome: "A Velha Galhada", alto: 2.75, bicho: { forma: "cervo", cresce: { Cabeca1: 1.18 } } },
  // Charneca das Brumas
  eco_da_bruma: { nome: "Eco da Bruma", alto: 1.6, gente: gente(1.6, { maos_: { unhas: !0, longos: 1.25 }, roupa: { pronta: !0 }, tunica: !0, flutua: 0.14, muda: BRUMA }), arma: "gestos" },
  sapo_boi: { nome: "Sapo-Boi do Charco", alto: 0.82, bicho: { forma: "sapo" } },
  grande_sapo: { nome: "O Grande Sapo Lend\xE1rio", alto: 1.8, bicho: { forma: "sapao" } },
  fogo_fatuo: { nome: "Fogo-F\xE1tuo", alto: 0.85, faz: fogoFatuo },
  cavaleiro_afogado: { nome: "Cavaleiro Afogado", alto: 1.74, gente: gente(1.74, { roupa: {} }), arma: "espada_longa_da_guarda", escudo: "broquel_de_tabua", tinge: { arma: "#b98a68", escudo: "#93a876" } },
  garca_cinzenta: { nome: "Gar\xE7a Cinzenta", alto: 1.5, bicho: { forma: "garca" } },
  barqueiro: { nome: "O Barqueiro", alto: 2.35, gente: gente(2.35, { roupa: {}, molda: semRosto, muda: REMO }), arma: "remo" },
  // Serra da Alvorada
  gelido: { nome: "G\xE9lido", alto: 2, gente: gente(2, { roupa: {}, muda: ARREMESSO, armas: 1.08 }), arma: "lanca_de_gelo" },
  lince_das_neves: { nome: "Lince-das-Neves", alto: 1.04, bicho: { forma: "lince" } },
  rola_neve: { nome: "Rola-Neve", alto: 1.72, gente: gente(1.72, { roupa: {}, muda: REDONDO2 }), arma: "punhos" },
  gargula_de_gelo: { nome: "G\xE1rgula de Gelo", alto: 1.9, gente: gente(1.9, { roupa: {}, cresce: { AsaE: 1.42, AsaD: 1.42 }, muda: ASAS, mais: ["voo"] }), arma: "punhos" },
  monge_oco: { nome: "Monge Oco", alto: 1.74, gente: gente(1.74, { roupa: { pronta: !0 }, tunica: !0, muda: BORDOADA }), arma: "bordao_de_peregrino" },
  // What waits at the tower
  nuno: { nome: "Nuno", alto: 1.64, gente: gente(1.64, { roupa: {} }), arma: "arco_de_nuno", gelo: { forca: 0.62, resto: 0.3 } },
  invernia: { nome: "A Invernia", alto: 2.5, gente: gente(2.5, { maos_: {}, muda: RAINHA, roupa: { pronta: !0 }, tunica: !0 }), arma: "ordem" },
  invernia_tormenta: { nome: "A Invernia", alto: 2.3, gente: gente(2.3, { maos_: { unhas: !0 }, muda: TORMENTA, roupa: { saia: 0.052, manga: 2.4, braco: 2.4 } }), arma: "ordem" },
  alvorada: { nome: "Alvorada", alto: 1.62, gente: gente(1.62, { maos_: {}, muda: ALVORADA, roupa: { saia: 0.052, manga: 1.8, braco: 1.6 } }), arma: "amanhecer" },
  coracao_da_invernia: { nome: "O Cora\xE7\xE3o da Invernia", alto: 1.5, faz: coracao },
  // The omens
  uivante: { nome: "O Uivante", alto: 1.62, bicho: { forma: "uivante", cresce: { Cabeca1: 1.12 } } },
  ceifeira_de_geada: { nome: "A Ceifeira de Geada", alto: 1.95, gente: gente(1.95, { roupa: { pronta: !0 }, tunica: !0 }), arma: "foicinha" },
  coruja_palida: { nome: "A Coruja P\xE1lida", alto: 1.75, bicho: { forma: "coruja" } },
  lobo_magro: { nome: "O Lobo Magro", alto: 1.42, bicho: { forma: "lobo", arquivo: "lobo_de_cobre", pele: "lobo_magro", magro: 0.5 } },
  dama_do_silencio: { nome: "A Dama do Sil\xEAncio", alto: 1.92, gente: gente(1.92, { maos_: {}, roupa: { pronta: !0 }, tunica: !0, muda: SILENCIO }), arma: "gestos" }
}, PEITO = { gente: "Spine2", Fera: "Coluna2", Ave: "Tronco", Sapo: "Tronco", Aranha: "Raiz" };
function tinge(o, cor) {
  o?.traverse((m) => m.isMesh && m.material.color.set(cor));
}
function quebra(o, sim, escudo) {
  if (!o) return;
  if (escudo) return void (o.visible = !sim);
  let caixa = new THREE9.Box3();
  for (let m of o.children)
    caixa.makeEmpty(), m.traverse((x) => x.geometry && (x.geometry.computeBoundingBox(), caixa.union(x.geometry.boundingBox.clone().applyMatrix4(x === m ? x.matrix : new THREE9.Matrix4().multiplyMatrices(m.matrix, x.matrix))))), m.visible = !sim || caixa.max.y < 0.26 || caixa.min.y < -0.3;
}
function espelho(b) {
  let root = new THREE9.Group(), vidro = new THREE9.Group();
  vidro.scale.z = -1, root.add(vidro.add(b.root));
  let quebrados = {};
  return {
    ...b,
    root,
    get poses() {
      return b.poses;
    },
    poe(P) {
      b.root.removeFromParent(), b.poe(P);
      for (let o of b.pendurados ?? []) o.quaternion.copy(o.parent.getWorldQuaternion(Q5()).invert().multiply(b.root.getWorldQuaternion(Q5())));
      vidro.add(b.root), root.updateMatrixWorld(!0);
    },
    arma(...a) {
      b.root.removeFromParent(), b.arma(...a), vidro.add(b.root);
    },
    /** qual: arma or escudo · sim: it broke, or it is whole again */
    quebra(qual2, sim = !0) {
      quebra(b.itens[qual2], quebrados[qual2] = sim, qual2 === "escudo");
    }
  };
}
function prende(b, osso, o, [x, y, z], giro3) {
  b.poe(b.poses.pronto), b.corpo.rested(), b.root.updateMatrixWorld(!0);
  let B = b.bones[osso];
  B.add(o), o.quaternion.copy(B.getWorldQuaternion(Q5()).invert()), giro3 && o.quaternion.multiply(giro3), o.scale.setScalar(1 / B.getWorldScale(V6()).x), o.position.copy(B.worldToLocal(b.root.localToWorld(V6(x, y, z))));
}
var ENFEITES = {
  barqueiro: (b) => {
    let l = lampiao();
    prende(b, "Hips", l, [0.115 * b.alto, 0.47 * b.alto, 0.1 * b.alto]), l.scale.multiplyScalar(1.6);
    for (let z of [-1, 1]) prende(b, "Head", brasa(75e-4 * b.alto, 0.034 * b.alto, "#ffb45a"), [0.05 * b.alto, 0.846 * b.alto, z * 0.029 * b.alto]);
    b.pendurados = [l];
  },
  ceifador_de_palha: (b) => {
    for (let [x, y, z, a, c, l] of [[-0.085, 1.075, 0.03, 0.9, 0.2, 0.09], [-0.09, 1.08, 0.022, 1.5, -0.3, 0.07], [-0.075, 1.085, 0.03, 0.3, 0.4, 0.08], [-0.03, 1, 0.05, -0.5, 0.8, 0.06]]) prende(b, "Head", galho([V6(0, 0), V6(0, l * 0.5 * b.alto), V6(0.01 * b.alto, l * b.alto)], (k) => 9e-3 * b.alto * (1 - k * 0.9), "#c9a75c", 4), [x * b.alto, y * b.alto, z * b.alto], Q5().setFromEuler(new THREE9.Euler(c, 0, a)));
  },
  monge_oco: (b) => {
    let s = sinoRachado();
    s.position.set(-0.05, 0.8, 0), b.itens.arma?.name === "bordao_de_peregrino" && (b.itens.arma.add(s, galho([V6(0, 0.78), V6(-0.03, 0.82), V6(-0.05, 0.8)], () => 7e-3, "#7a5638", 5)), b.pendurados = [s]);
  }
};
function cobre(b, como2 = {}) {
  gela(b.skin.material, { repouso: b.repouso, pescoco: como2.rosto ? 1e6 : b.corpo.at.Neck.y + 0.01 * b.alto, ...como2 }), b.pendurados = [...b.pendurados ?? [], ...crosta(b, { quantos: como2.forca ?? 1 })];
  for (let o of Object.values(b.itens)) o?.traverse((m) => m.isMesh && gela(m.material, { forca: (como2.forca ?? 1) * 0.6, resto: 0.3 }));
}
async function criatura(id, { arma: arma2, escudo } = {}) {
  let c = CRIATURAS[id], b;
  if (c.faz) b = c.faz(c.alto);
  else if (c.bicho) b = await bicho(id, { alto: c.alto, ...c.bicho });
  else {
    if (b = await pessoa(id, "unico", { nu: !0, me: { ...c.gente, nome: c.nome, trajes: { unico: { arquivo: id, ...c.gente.roupa } }, arma: arma2 ?? c.arma, escudo: escudo ?? (arma2 ? void 0 : c.escudo) } }), c.tinge) for (let [k, cor] of Object.entries(c.tinge)) tinge(b.itens[k], cor);
    ENFEITES[id]?.(b), c.gelo && cobre(b, c.gelo), b.poe(b.poses.pronto), b = espelho(b);
  }
  return { ...b, get poses() {
    return b.poses;
  }, quem: id, nome: c.nome, onde: b.bones?.[c.onde ?? (c.gente ? PEITO.gente : PEITO[b.corpo?.constructor.name])] ?? b.root };
}

// pagina/lobo.js
var lobo = async () => ({ ...await criatura("lobo_de_cobre"), quem: "lobo" });

// pagina/luz.js
import * as THREE10 from "three";
THREE10.ShaderChunk.tonemapping_pars_fragment = THREE10.ShaderChunk.tonemapping_pars_fragment.replace("vec3 CustomToneMapping( vec3 color ) { return color; }", "vec3 CustomToneMapping( vec3 color ) { vec3 y = max( 1.74 * pow( max( color * toneMappingExposure, vec3( 0. ) ), vec3( .82 ) ) - .008, vec3( 0. ) ); return y / ( 1. + .26 * y * y ); }");
var revela = (renderer2) => {
  renderer2.toneMapping = THREE10.CustomToneMapping, renderer2.toneMappingExposure = 1;
};
function luzes(scene2, { sombra = !1, tarde = !1 } = {}) {
  let sky = new THREE10.HemisphereLight("#fff6ea", "#a8a0b4", 2.15), sun = new THREE10.DirectionalLight("#fff0d8", 1.7), rim = new THREE10.DirectionalLight("#ffd9a8", 0.5);
  return sun.position.set(-1.2, 3.2, 3.4), rim.position.set(2.5, 2, -2.5), tarde && (sky.intensity = 1.7, sky.color.set("#fff1dd"), sky.groundColor.set("#9a8a92"), sun.color.set("#ffe9c8"), sun.position.set(-2.4, 3, 2.6), sun.intensity = 1.95, rim.color.set("#ffab5e"), rim.position.set(-2.6, 1.7, -2.2), rim.intensity = 3), scene2.add(sky, sun, rim, sun.target), sun.castShadow = sombra, { sky, sun, rim };
}

// pagina/minis.js
var FOLHA = [2016, 2420], MINIS = { "arma-alaude": [0, 0, 160, 160], "arma-alaude_de_festa": [168, 0, 160, 160], "arma-alfanje_gasto": [336, 0, 160, 160], "arma-arco_composto": [504, 0, 160, 160], "arma-arco_de_nuno": [672, 0, 160, 160], "arma-arco_de_teixo": [840, 0, 160, 160], "arma-besta_da_vigia": [1008, 0, 160, 160], "arma-besta_de_manivela": [1176, 0, 160, 160], "arma-besta_de_mateiro": [1344, 0, 160, 160], "arma-bordao_de_peregrino": [1512, 0, 160, 160], "arma-broquel_da_alda": [1680, 0, 160, 160], "arma-broquel_de_tabua": [1848, 0, 160, 160], "arma-cajado_de_ambar": [0, 220, 160, 160], "arma-cajado_de_gelo": [168, 220, 160, 160], "arma-cajado_de_hilda": [336, 220, 160, 160], "arma-cajado_de_vidro": [504, 220, 160, 160], "arma-cajado_nodoso": [672, 220, 160, 160], "arma-carrilhao_de_viagem": [840, 220, 160, 160], "arma-cartilha_de_feiticos": [1008, 220, 160, 160], "arma-cetro_da_romaria": [1176, 220, 160, 160], "arma-escudo_da_alvorada": [1344, 220, 160, 160], "arma-escudo_da_guarda": [1512, 220, 160, 160], "arma-escudo_da_serra": [1680, 220, 160, 160], "arma-espada_de_feira": [1848, 220, 160, 160], "arma-espada_longa_da_guarda": [0, 440, 160, 160], "arma-funda_de_pastor": [168, 440, 160, 160], "arma-grimorio_do_moleiro": [336, 440, 160, 160], "arma-lanca_da_promessa": [504, 440, 160, 160], "arma-lanca_de_caca": [672, 440, 160, 160], "arma-lanca_de_colheita": [840, 440, 160, 160], "arma-lanca_do_passo": [1008, 440, 160, 160], "arma-machadinha_de_lenha": [1176, 440, 160, 160], "arma-machado_de_alda": [1344, 440, 160, 160], "arma-machado_de_guerra": [1512, 440, 160, 160], "arma-machado_dentado": [1680, 440, 160, 160], "arma-malho_de_ferrador": [1848, 440, 160, 160], "arma-montante": [0, 660, 160, 160], "arma-montante_do_passo": [168, 660, 160, 160], "arma-par_de_adagas": [336, 660, 160, 160], "arma-sineta_de_capela": [504, 660, 160, 160], "arma-sineta_de_tobias": [672, 660, 160, 160], "arma-sino_de_bronze": [840, 660, 160, 160], "arma-ticao_de_baltazar": [1008, 660, 160, 160], "arma-turibulo": [1176, 660, 160, 160], "arma-varinha_de_aveleira": [1344, 660, 160, 160], "elmo-cacador-chapeu": [1512, 660, 160, 160], "elmo-cacador-gorro": [1680, 660, 160, 160], "elmo-cavaleira-diadema": [1848, 660, 160, 160], "elmo-cavaleira-elmo": [0, 880, 160, 160], "elmo-cavaleira-elmoSino": [168, 880, 160, 160], "elmo-cavaleiro-elmo": [336, 880, 160, 160], "elmo-cavaleiro-elmoSino": [504, 880, 160, 160], "elmo-cavaleiro-gorro": [672, 880, 160, 160], "elmo-curandeira-chapeu": [840, 880, 160, 160], "elmo-curandeira-coroa": [1008, 880, 160, 160], "elmo-feiticeira-chapeu": [1176, 880, 160, 160], "elmo-feiticeira-coroa": [1344, 880, 160, 160], "elmo-feiticeira-diadema": [1512, 880, 160, 160], "elmo-mago-chapeu": [1680, 880, 160, 160], "elmo-mago-diadema": [1848, 880, 160, 160], "elmo-monge-chapeu": [0, 1100, 160, 160], "elmo-monge-gorro": [168, 1100, 160, 160], "elmo-tanque-elmo": [336, 1100, 160, 160], "elmo-tanque-elmoSino": [504, 1100, 160, 160], "elmo-tanque-gorro": [672, 1100, 160, 160], "rosto-barda": [840, 1100, 160, 160], "rosto-besteiro": [1008, 1100, 160, 160], "rosto-cacador": [1176, 1100, 160, 160], "rosto-cavaleira": [1344, 1100, 160, 160], "rosto-cavaleiro": [1512, 1100, 160, 160], "rosto-curandeira": [1680, 1100, 160, 160], "rosto-feiticeira": [1848, 1100, 160, 160], "rosto-mago": [0, 1320, 160, 160], "rosto-monge": [168, 1320, 160, 160], "rosto-tanque": [336, 1320, 160, 160], "traje-barda": [504, 1320, 168, 220], "traje-barda-alvorada": [672, 1320, 168, 220], "traje-barda-festa": [840, 1320, 168, 220], "traje-barda-latao": [1008, 1320, 168, 220], "traje-barda-saltimbanco": [1176, 1320, 168, 220], "traje-besteiro": [1344, 1320, 168, 220], "traje-besteiro-cobre": [1512, 1320, 168, 220], "traje-besteiro-folhagem": [1680, 1320, 168, 220], "traje-besteiro-javali": [1848, 1320, 168, 220], "traje-besteiro-tronco": [0, 1540, 168, 220], "traje-cacador": [168, 1540, 168, 220], "traje-cacador-bruma": [336, 1540, 168, 220], "traje-cacador-carapaca": [504, 1540, 168, 220], "traje-cacador-enguia": [672, 1540, 168, 220], "traje-cacador-junco": [840, 1540, 168, 220], "traje-cavaleira": [1008, 1540, 168, 220], "traje-cavaleira-batedora": [1176, 1540, 168, 220], "traje-cavaleira-brigantina": [1344, 1540, 168, 220], "traje-cavaleira-meiodia": [1512, 1540, 168, 220], "traje-cavaleira-trigal": [1680, 1540, 168, 220], "traje-cavaleiro": [1848, 1540, 168, 220], "traje-cavaleiro-couro": [0, 1760, 168, 220], "traje-cavaleiro-escamas": [168, 1760, 168, 220], "traje-cavaleiro-placas": [336, 1760, 168, 220], "traje-cavaleiro-sino": [504, 1760, 168, 220], "traje-curandeira": [672, 1760, 168, 220], "traje-curandeira-boticaria": [840, 1760, 168, 220], "traje-curandeira-colheita": [1008, 1760, 168, 220], "traje-curandeira-misericordia": [1176, 1760, 168, 220], "traje-curandeira-prata": [1344, 1760, 168, 220], "traje-feiticeira": [1512, 1760, 168, 220], "traje-feiticeira-brasas": [1680, 1760, 168, 220], "traje-feiticeira-casca": [1848, 1760, 168, 220], "traje-feiticeira-geada": [0, 1980, 168, 220], "traje-feiticeira-viagem": [168, 1980, 168, 220], "traje-mago": [336, 1980, 168, 220], "traje-mago-astronomo": [504, 1980, 168, 220], "traje-mago-estudo": [672, 1980, 168, 220], "traje-mago-inverno": [840, 1980, 168, 220], "traje-mago-mare": [1008, 1980, 168, 220], "traje-monge": [1176, 1980, 168, 220], "traje-monge-bronze": [1344, 1980, 168, 220], "traje-monge-claustro": [1512, 1980, 168, 220], "traje-monge-coruja": [1680, 1980, 168, 220], "traje-monge-peregrino": [1848, 1980, 168, 220], "traje-tanque": [0, 2200, 168, 220], "traje-tanque-elos": [168, 2200, 168, 220], "traje-tanque-granito": [336, 2200, 168, 220], "traje-tanque-muralha": [504, 2200, 168, 220], "traje-tanque-peles": [672, 2200, 168, 220] };

// pagina/oficina.ts
var $ = (id) => document.getElementById(id), [palco, fundo, cena, efeitos] = [$("palco"), $("fundo"), $("cena"), $("efeitos")], quieto = matchMedia("(prefers-reduced-motion: reduce)").matches, busca = new URLSearchParams(location.search), PINTURA = { w: 2048, h: 1152, horizonte: 0.6, foco: 0.66 }, OLHO = 1, FOV = 30, LONGE = 1 / (2 * Math.tan(FOV * Math.PI / 360)), renderer = new THREE11.WebGLRenderer({ canvas: cena, antialias: !0, alpha: !0, preserveDrawingBuffer: !0, powerPreference: "low-power" });
revela(renderer);
renderer.autoClear = !1;
var scene = new THREE11.Scene(), sombras = new THREE11.Scene(), camera = new THREE11.PerspectiveCamera(FOV, 1, 0.1, 60);
luzes(scene, { tarde: !0 });
var malha = new Malha(efeitos), kit = utensilios(malha), anim = new Animador();
anim.on = !0;
var quadro = { W: 0, H: 0, fw: 0, fh: 0, ox: 0, oy: 0 };
function mede() {
  let [W, H] = [palco.clientWidth, palco.clientHeight], k = Math.max(W / PINTURA.w, H / PINTURA.h), [fw, fh] = [PINTURA.w * k, PINTURA.h * k];
  quadro = { W, H, fw, fh, ox: (fw - W) * PINTURA.foco, oy: (fh - H) * 0.8 }, Object.assign(fundo.style, { width: `${fw}px`, height: `${fh}px`, left: `${-quadro.ox}px`, top: `${-quadro.oy}px` }), renderer.setPixelRatio(Math.min(W < 600 ? 3 : 2, devicePixelRatio)), renderer.setSize(W, H, !1);
}
new ResizeObserver(mede).observe(palco);
var escala = (d) => quadro.fh * LONGE / d, chao = (d) => quadro.fh * PINTURA.horizonte - quadro.oy + OLHO * escala(d), estreito = () => quadro.W < 1.1 * quadro.H, recuo = (metros) => Math.min(1.9, Math.max(1, metros * escala(6.3) / quadro.W)), HEROIS = Object.keys(GENTE), arma = (k) => ARMAS[escolha[k].arma], escolha = Object.fromEntries(HEROIS.map((k) => [k, { traje: Object.keys(GENTE[k].trajes)[0], arma: GENTE[k].arma, escudo: GENTE[k].escudo ?? null, elmo: null }])), eu = HEROIS.find((k) => k === busca.get("quem")) ?? "feiticeira", mancha = (() => {
  let c = Object.assign(document.createElement("canvas"), { width: 64, height: 64 }), g = c.getContext("2d"), d = g.createRadialGradient(32, 32, 6, 32, 32, 31);
  for (let [k, a] of [[0, 0.85], [0.55, 0.6], [1, 0]]) d.addColorStop(k, `rgba(38,26,20,${a})`);
  return g.fillStyle = d, g.fillRect(0, 0, 64, 64), Object.assign(new THREE11.CanvasTexture(c), { colorSpace: THREE11.SRGBColorSpace });
})(), estado = /* @__PURE__ */ new Map(), onde = new THREE11.Vector3();
function entra(b) {
  let nova = () => new THREE11.Mesh(new THREE11.PlaneGeometry(1, 1).rotateX(-Math.PI / 2), new THREE11.MeshBasicMaterial({ map: mancha, transparent: !0, depthWrite: !1, toneMapped: !1 })), sombra = nova(), pes = (b.quem === "lobo" ? ["FrenteE3", "FrenteD3", "TrasE3", "TrasD3"] : ["LeftToeBase", "RightToeBase"]).map((n) => [b.bones[n], nova()]);
  return scene.add(b.root), sombras.add(sombra, ...pes.map(([, m]) => m)), estado.set(b, { de: b.poses.pronto, agora: b.poses.pronto, para: "pronto", desde: -1e9, poses: b.poses, sombra, pes }), b;
}
var vestidos = /* @__PURE__ */ new Map(), prontos = /* @__PURE__ */ new Map();
function veste(quem, traje) {
  let k = `${quem}/${traje}`;
  return vestidos.has(k) || vestidos.set(k, pessoa(quem, traje).then(async (b) => (equipa(b), renderer.initTexture(b.skin.material.map), await renderer.compileAsync(b.root, camera, scene), prontos.set(k, b), entra(b)))), vestidos.get(k);
}
function equipa(b) {
  let e = escolha[b.quem];
  b.arma(e.arma, e.escudo), b.usa("elmo", e.elmo);
  let s = estado.get(b);
  s && Object.assign(s, { poses: b.poses, de: b.poses[s.para], agora: b.poses[s.para], desde: -1e9 });
}
var heroi = (k) => prontos.get(`${k}/${escolha[k].traje}`), fera = entra(await lobo()), LUGAR = { fundo: [6.8, -0.41], meio: [7.5, -0.245], frente: [6.2, -0.03], lobo: [6, 0.23] }, POSTO = { Cavaleiro: "frente", Tanque: "frente", Ca\u00E7ador: "fundo", Bardo: "fundo", Mago: "meio", Curandeiro: "meio" }, posto = (k) => POSTO[GENTE[k].classe], TRIO = { frente: "cavaleiro", fundo: "cacador", meio: "feiticeira" }, ATRAS = 0.42, trio = () => ({ ...TRIO, [posto(eu)]: eu }), turma = () => estreito() ? [eu] : Object.values(trio()), lugar = (k) => estreito() ? [(k === "lobo" ? 6 : 6.2) * recuo(2.9), k === "lobo" ? 0.1 : -0.24] : [LUGAR[k === "lobo" ? k : posto(k)][0] * recuo(5.7), LUGAR[k === "lobo" ? k : posto(k)][1]], jeito = "passagem", fila = [], relogio = 0, passo = 1, depois = (ms, f) => fila.push([relogio + ms, f]), bate = (a, b, at, nome, como2, forte = !1) => {
  depois(at, () => anim.play(a, nome, b)), depois(at + CHEGA[nome], () => (anim.play(b, como2), anim.land(b, forte ? 1 : 0.5, forte, como2 === "segura" ? "" : "corte")));
};
function ataca(a, at, como2 = "dano", forte = !1) {
  let tiro = arma(a).tiro;
  if (!tiro) return bate(a, "lobo", at, "golpe", como2, forte);
  depois(at, () => (anim.play(a, "tiro", "lobo"), anim.shoot(tiro, a, "lobo", 190, CHEGA.tiro - 190))), depois(at + CHEGA.tiro, () => (anim.play("lobo", como2), anim.land("lobo", forte ? 1 : 0.5, forte, tiro)));
}
var CENAS = {
  atacar: ["Atacar", () => ataca(eu, 0)],
  defender: ["Defender", () => {
    anim.play("lobo", "prepara"), depois(250, () => anim.play(eu, "guarda")), bate("lobo", eu, 750, "bote", "segura");
  }],
  apanhar: ["Apanhar", () => {
    anim.play("lobo", "prepara"), bate("lobo", eu, 700, "bote", "perfeito", !0);
  }],
  chamar: ["Chamar", () => anim.play(eu, "gesto")],
  vencer: ["Vencer", () => {
    for (let q of turma()) anim.play(q, "vence");
    depois(2600, () => {
      for (let q of turma()) anim.play(q, "desiste");
    });
  }]
};
function zera() {
  fila = [], anim.clear();
}
var faz = (k) => {
  zera(), CENAS[k][1]();
};
function luta() {
  zera();
  let t = turma(), { frente, fundo: a, meio: b } = t.length > 1 ? trio() : { frente: eu, fundo: eu, meio: eu };
  ataca(frente, 200), depois(1500, () => anim.play("lobo", "prepara")), depois(1900, () => anim.play(frente, "guarda")), bate("lobo", frente, 2350, "bote", "segura"), ataca(a, 3600), depois(4900, () => anim.play("lobo", "prepara")), bate("lobo", b, 5800, "bote", "perfeito", !0), ataca(b, 7200), depois(8300, () => anim.play(frente, "gesto")), ataca(eu, 9400, "some", !0), depois(10700, () => {
    for (let q of t) anim.play(q, "vence");
  }), depois(13400, () => {
    for (let q of t) anim.play(q, "desiste");
    anim.play("lobo", "surge");
  });
}
var modo = busca.get("modo") ?? "provador", pose = busca.get("pose") ?? "pronto", giro2 = Number(busca.get("giro") ?? -0.2), puxa = null, sabe = !1, aprende = () => {
  sabe = !0, $("dica").hidden = !0;
};
palco.addEventListener("pointerdown", (e) => {
  modo !== "luta" && e.target === cena && (puxa = e.clientX, cena.setPointerCapture(e.pointerId));
});
palco.addEventListener("pointermove", (e) => {
  puxa !== null && (giro2 += (e.clientX - puxa) * 0.011, puxa = e.clientX, aprende());
});
for (let n of ["pointerup", "pointercancel"]) palco.addEventListener(n, () => puxa = null);
cena.addEventListener("keydown", (e) => {
  (e.key === "ArrowLeft" || e.key === "ArrowRight") && (giro2 += e.key === "ArrowLeft" ? -0.2 : 0.2, e.preventDefault());
});
var ultimo = 0, tranco = null, OITO = 1e3 / 24;
function caminho(ms) {
  if (jeito === "chave") return 1;
  if (jeito === "continuo")
    return 1 - (1 - Math.min(1, ms / 170)) ** 3;
  let n = Math.floor(ms / OITO);
  return n === 0 ? 0.58 : n === 1 ? 1.07 : 1;
}
function pisa(pes, alpha, largo) {
  for (let [osso, m] of pes) {
    osso.getWorldPosition(onde);
    let alto = Math.max(0, onde.y - 0.06);
    m.position.set(onde.x, 6e-3, onde.z), m.scale.set(largo, 1, largo * 0.8), m.material.opacity = alpha * Math.max(0, 1 - alto / 0.22);
  }
}
function posa(b, want) {
  let e = estado.get(b);
  b.poses[want] || (want = "pronto"), want !== e.para && (e.de = e.agora, e.para = want, e.desde = relogio);
  let c = caminho(relogio - e.desde);
  return e.agora = c === 1 ? b.poses[want] : b.mix(e.de, b.poses[want], c), b.root.scale.setScalar(1), b.root.rotation.set(0, 0, 0), b.root.position.set(0, 0, 0), b.poe(e.agora), e;
}
var brilha = (b) => {
  let pedra3 = b.itens.arma?.getObjectByName("pedra");
  pedra3 && (pedra3.material.emissiveIntensity = ["arma", "golpe", "gesto"].includes(estado.get(b).para) ? 1.5 : 0.5);
};
function pinta2(agora) {
  let dt = Math.min(agora - ultimo, 50) * passo;
  ultimo = agora, relogio += dt;
  let vez = fila.filter(([at]) => at <= relogio);
  fila = fila.filter(([at]) => at > relogio);
  for (let [, f] of vez) f();
  anim.tick(dt);
  let { W, H, fw, fh, ox, oy } = quadro;
  if (!W) return;
  for (let [b, e] of estado) {
    b.root.visible = e.sombra.visible = !1;
    for (let [, m] of e.pes) m.visible = !1;
  }
  let aparece = (b) => {
    let e = estado.get(b);
    b.root.visible = e.sombra.visible = !0;
    for (let [, m] of e.pes) m.visible = !0;
    e.sombra.material.opacity = 1, brilha(b);
  };
  if (modo === "luta") briga(agora);
  else {
    let trajes = modo === "lado" ? Object.keys(GENTE[eu].trajes) : [escolha[eu].traje], vao = 1.18;
    trajes.forEach((t, i) => {
      let b = prontos.get(`${eu}/${t}`);
      if (!b) return;
      let e = posa(b, pose);
      b.root.rotation.y = giro2, b.root.position.x = (i - (trajes.length - 1) / 2) * vao, b.root.updateMatrixWorld(!0), e.sombra.position.set(b.root.position.x, 4e-3, 0), e.sombra.scale.set(1.1, 1, 0.8), pisa(e.pes, 1, 0.36), aparece(b);
    }), camera.clearViewOffset(), camera.aspect = W / H;
    let alto = GENTE[eu].alto, r = Math.max(alto * 1.62, (modo === "lado" ? vao * trajes.length + 0.6 : 1.9) * H / W) / (2 * Math.tan(FOV * Math.PI / 360));
    camera.position.set(0, alto * 0.7, r), camera.lookAt(0, alto * 0.56, 0);
  }
  camera.updateProjectionMatrix(), renderer.clear(), renderer.render(sombras, camera), renderer.clearDepth(), renderer.render(scene, camera);
  let voo = anim;
  efeitos.style.zIndex = voo.flying.some((f) => voo.clock < f.at + f.ms * 0.8) ? "0" : "2", malha.begin(W, H), modo === "luta" && anim.drawRest(malha, kit);
  let j = anim.jolted();
  j && (tranco = { at: agora, k: j.shake });
  let q = tranco ? (agora - tranco.at) / 380 : 1;
  palco.style.translate = q < 1 && !quieto ? `${Math.sin(q * 34) * tranco.k * (1 - q) ** 2}px ${Math.cos(q * 27) * tranco.k * 0.6 * (1 - q) ** 2}px` : "";
  function briga(agora2) {
    let t = quieto ? 0 : agora2 / 1e3, todos = [...turma().map((k) => [k, heroi(k)]), ["lobo", fera]];
    anim.places.clear();
    for (let [k, b] of todos) {
      if (!b) continue;
      let [d, x] = lugar(k), s = escala(d), h = b.alto * s;
      anim.places.set(k, { x: W / 2 + x * Math.min(W, s * 7), y: chao(d), w: h * (k === "lobo" ? 1.3 : 0.62), h, dir: k === "lobo" ? -1 : 1, reach: k === "lobo" ? h * 0.97 : (arma(k).alcance ?? 1.1) * s / 0.88, colors: k === "lobo" ? [[0.93, 0.89, 0.82], [0.7, 0.68, 0.72]] : [[0.75, 0.3, 0.25], [0.62, 0.64, 0.66]] });
    }
    for (let [k, b] of todos) {
      if (!b) continue;
      let [at, p] = [anim.places.get(k), anim.pose(k)], perto = lugar(k)[0], d = perto - Math.max(0.75, perto - lugar("lobo")[0] + 0.3) * (k === "lobo" ? THREE11.MathUtils.smoothstep(Math.abs(p.dx) / escala(perto), 0.5, 1.1) : THREE11.MathUtils.smoothstep(Math.abs(p.dx) / escala(perto), 0.1, 0.5)), s = escala(d), quer = p.quadro ?? "pronto", e = posa(b, quer === "mira" ? "arma" : quer);
      aparece(b);
      let respira = Math.sin(t * 2 * Math.PI / (k === "lobo" ? 2.8 : 3.6) + k.length) * 8e-3, alto = p.sy + (jeito === "chave" ? 0 : respira);
      b.root.scale.set(2 - alto, alto, 2 - alto), b.root.rotation.set(0, at.dir < 0 ? Math.PI : 0, -p.lean * 0.8);
      let mx = (at.x - W / 2 + p.dx + Math.sin(agora2 * 0.095) * p.shake * 1.6 + (ox + W / 2 - fw / 2)) / s + (k === "lobo" ? ATRAS : 0);
      b.root.position.set(mx, Math.max(0, p.up - p.dy) / s, -d), e.sombra.position.set(mx + 0.03, 4e-3, -d), e.sombra.scale.set((k === "lobo" ? 1.75 : 1.1) * Math.max(0.55, 1 - p.up / (at.h * 0.5)), 1, k === "lobo" ? 1 : 0.95), e.sombra.material.opacity = p.alpha, b.root.updateMatrixWorld(!0), pisa(e.pes, p.alpha, k === "lobo" ? 0.3 : 0.4);
      let m = b.skin.material;
      m.emissive.setRGB(1, 0.96, 0.9).multiplyScalar(p.flash * 0.012), m.transparent !== p.alpha < 1 && (m.transparent = p.alpha < 1, m.needsUpdate = !0), m.opacity = p.alpha;
    }
    camera.aspect = fw / fh, camera.position.set(0, OLHO, 0), camera.rotation.set(0, 0, 0), camera.setViewOffset(fw, fh, ox, oy - (PINTURA.horizonte - 0.5) * fh, W, H);
  }
}
function roda2(agora) {
  requestAnimationFrame(roda2), pinta2(agora);
}
var MODOS = [["provador", "Provador"], ["lado", "Lado a lado"], ["luta", "Luta"]], POSES2 = { pronto: "Em guarda", arma: "Preparar", golpe: "Golpe", fim: "Depois do golpe", defende: "Defesa", gesto: "Chamado", apanha: "Apanhar", vence: "Vit\xF3ria" }, botao = (t, id, f, on, c = "") => {
  let e = Object.assign(document.createElement("button"), { textContent: t, onclick: f, className: c, id });
  return on !== void 0 && (e.ariaPressed = String(on)), e;
}, mini = (t, id, foto, f, on, c = "") => {
  let e = botao(t, id, f, on, `mini ${c}`), [x, y, w, h] = MINIS[foto], k = (h > w ? 84 : 64) / h, quadro2 = Object.assign(document.createElement("span"), { className: "foto" });
  return Object.assign(quadro2.style, { width: `${w * k}px`, height: `${h * k}px`, backgroundSize: `${FOLHA[0] * k}px auto`, backgroundPosition: `${-x * k}px ${-y * k}px` }), e.prepend(quadro2), e;
}, grupo = (titulo, ...x) => {
  let nome = titulo.split(":")[0], f = document.createElement("fieldset"), d = Object.assign(document.createElement("div"), { className: "fila" });
  return d.dataset.fila = nome, d.append(...x), titulo ? f.append(Object.assign(document.createElement("legend"), { textContent: titulo })) : (f.ariaLabel = prateleira, d.dataset.fila = prateleira), f.append(d), f;
}, estante = (k) => Object.entries(GRUPOS).find(([, l]) => l.includes(k))[0], prateleira = "", GUARDA = 9;
function arruma(precisa) {
  for (let [q, t] of precisa) {
    let k = `${q}/${t}`, b = prontos.get(k);
    b && (prontos.delete(k), prontos.set(k, b));
  }
  for (let [k, b] of prontos) {
    if (prontos.size <= Math.max(GUARDA, precisa.length)) break;
    let e = estado.get(b);
    sombras.remove(e.sombra, ...e.pes.map(([, m]) => m)), estado.delete(b), prontos.delete(k), vestidos.delete(k), b.larga();
  }
}
var TIPO = { partida: "a que j\xE1 vem com a pessoa", leve: "leve", media: "m\xE9dia", pesada: "pesada", reliquia: "rel\xEDquia" }, pedido = 0;
async function muda(f) {
  f?.();
  let vez = ++pedido, precisa = modo === "luta" ? Object.values(trio()).map((k) => [k, escolha[k].traje]) : modo === "lado" ? Object.keys(GENTE[eu].trajes).map((t) => [eu, t]) : [[eu, escolha[eu].traje]];
  precisa.some(([q, t]) => !prontos.has(`${q}/${t}`)) && ($("aviso").hidden = !1), barra();
  let veio = await Promise.allSettled(precisa.map(([q, t]) => veste(q, t)));
  if (veio.forEach((v, i) => v.status === "fulfilled" ? equipa(v.value) : vestidos.delete(precisa[i].join("/"))), vez !== pedido) return;
  arruma(precisa);
  let falhou = veio.some((v) => v.status === "rejected");
  $("aviso").textContent = falhou ? "N\xE3o deu para carregar. Toque de novo para tentar." : "Vestindo", $("aviso").hidden = !falhou, $("dica").hidden = sabe || modo !== "provador" || falhou;
}
var mostra = !0;
function barra() {
  let foco = document.activeElement?.id, rolado = new Map([...document.querySelectorAll("[data-fila], #acoes, #painel")].map((e2) => [e2.dataset.fila ?? e2.id, [e2.scrollLeft, e2.scrollTop]])), e = escolha[eu], g = GENTE[eu], duas = !!arma(eu).duas;
  $("modos").replaceChildren(...MODOS.map(([k, n]) => botao(n, `modo-${k}`, () => muda(() => {
    modo = k, zera();
  }), modo === k))), $("painel").replaceChildren(
    grupo(`Personagem: ${g.classe}, do povo dos ${g.povo}`, ...HEROIS.map((k) => mini(GENTE[k].nome, `quem-${k}`, `rosto-${k}`, () => muda(() => {
      eu = k, prateleira = estante(escolha[k].arma), mostra = !0, zera();
    }), eu === k))),
    grupo(`Armadura: ${TIPO[g.trajes[e.traje].tipo]}`, ...Object.entries(g.trajes).map(([k, t]) => mini(t.nome, `traje-${k}`, `traje-${t.arquivo}`, () => muda(() => e.traje = k), e.traje === k, "alto"))),
    grupo(`Arma: ${arma(eu).nome}${arma(eu).novo ? ", ideia nova para o jogo" : ""}`, ...Object.keys(GRUPOS).map((n) => botao(n, `grupo-${n}`, () => {
      prateleira = n, barra();
    }, prateleira === n, "aba"))),
    grupo("", ...GRUPOS[prateleira].map((k) => mini(ARMAS[k].nome, `arma-${k}`, `arma-${k}`, () => muda(() => e.arma = k), e.arma === k))),
    grupo(duas ? "Escudo (s\xF3 com arma de uma m\xE3o)" : "Escudo", botao("Nenhum", "escudo-nada", () => muda(() => e.escudo = null), duas || !e.escudo, "mini nada"), ...Object.entries(ESCUDOS).map(([k, x]) => Object.assign(mini(x.nome, `escudo-${k}`, `arma-${k}`, () => muda(() => e.escudo = k), !duas && e.escudo === k), { disabled: duas }))),
    grupo("Cabe\xE7a", botao("Nada", "elmo-nada", () => muda(() => e.elmo = null), !e.elmo, "mini nada"), ...Object.entries(g.elmos).map(([k, n]) => mini(n, `elmo-${k}`, `elmo-${eu}-${k}`, () => muda(() => e.elmo = k), e.elmo === k))),
    ...modo === "luta" ? [grupo("Movimento", ...[["chave", "S\xF3 as poses"], ["passagem", "Com passagem"], ["continuo", "Cont\xEDnuo"]].map(([k, n]) => botao(n, `jeito-${k}`, () => {
      jeito = k, barra();
    }, jeito === k)))] : []
  ), $("acoes").replaceChildren(...modo === "luta" ? [botao("Luta inteira", "luta-toda", luta, void 0, "forte"), ...Object.entries(CENAS).map(([k, [n]]) => botao(n, `cena-${k}`, () => faz(k))), Object.assign(botao(passo === 1 ? "1\xD7" : passo === 0.5 ? "\xBD\xD7" : "\u2155\xD7", "ritmo", () => {
    passo = passo === 1 ? 0.5 : passo === 0.5 ? 0.2 : 1, barra();
  }), { ariaLabel: "Velocidade", title: "Velocidade" })] : NOMES.map((k) => botao(POSES2[k], `pose-${k}`, () => {
    pose = k, barra();
  }, pose === k))), $("dica").hidden = sabe || modo !== "provador" || !$("aviso").hidden, fundo.style.filter = modo === "luta" ? "" : "blur(5px) brightness(0.8)";
  for (let e2 of document.querySelectorAll("[data-fila], #acoes, #painel")) [e2.scrollLeft, e2.scrollTop] = rolado.get(e2.dataset.fila ?? e2.id) ?? [0, 0];
  if (mostra) for (let f of document.querySelectorAll("[data-fila]")) {
    let b = f.querySelector("[aria-pressed=true]");
    b && (f.scrollLeft = b.offsetLeft + b.offsetWidth / 2 - f.clientWidth / 2);
  }
  mostra = !1, foco && document.getElementById(foco)?.focus({ preventScroll: !0 });
}
function folha(qual2, de, cada, n, colunas, largura) {
  let { W, H, fw, fh, ox, oy } = quadro, alto = largura * H / W, c = Object.assign(document.createElement("canvas"), { width: colunas * largura, height: Math.ceil(n / colunas) * alto, id: "folha" }), g = c.getContext("2d"), t = performance.now(), anda = (ms) => {
    for (let x = 0; x < ms; x += 1e3 / 60) pinta2(t += 1e3 / 60);
  };
  qual2 === "luta" ? luta() : CENAS[qual2] && faz(qual2), anda(de + 17);
  for (let i = 0; i < n; i++) {
    g.save(), g.translate(i % colunas * largura, Math.floor(i / colunas) * alto), g.beginPath(), g.rect(0, 0, largura, alto), g.clip(), g.scale(largura / W, largura / W), g.filter = fundo.style.filter || "none", g.drawImage(fundo, -ox, -oy, fw, fh), g.filter = "none";
    for (let c2 of efeitos.style.zIndex === "0" ? [efeitos, cena] : [cena, efeitos]) g.drawImage(c2, 0, 0, W, H);
    n > 1 && (g.fillStyle = "#fff", g.font = "600 24px system-ui", g.fillText(`${Math.round(de + i * cada)} ms`, 14, 32)), g.restore(), anda(cada);
  }
  return document.getElementById("folha")?.remove(), c.style.cssText = "position:fixed;inset:0;width:100vw;height:auto;z-index:9;background:#000", document.body.append(c), c;
}
for (let k of HEROIS) for (let [slot, lista2] of [["traje", GENTE[k].trajes], ["arma", ARMAS], ["escudo", ESCUDOS], ["elmo", GENTE[k].elmos]]) {
  let v = busca.get(k === eu ? slot : `${k}-${slot}`);
  v && v in lista2 && (escolha[k][slot] = v);
}
prateleira = estante(escolha[eu].arma);
busca.has("jeito") && (jeito = busca.get("jeito"));
mede();
await muda();
Object.assign(window, { oficina: { folha, anim, faz, luta, pinta: pinta2, estado, escolha, muda, triangulos: () => renderer.info.render.triangles } });
var lista = busca.get("folha")?.split(",");
if (lista) {
  await fundo.decode();
  let c = folha(lista[0], ...lista.slice(1).map(Number));
  busca.has("nome") && c.toBlob(async (b) => {
    await fetch(`/${busca.get("nome")}`, { method: "POST", body: b }), await fetch("/_fim", { method: "POST" });
  }, "image/jpeg", 0.92);
}
document.documentElement.dataset.pronto = "1";
setTimeout(aprende, 4e3);
requestAnimationFrame(roda2);
