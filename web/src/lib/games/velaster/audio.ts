// Vel Aster's sound, all made in the browser (no audio files):
// - music: one short looping piece per mood (calma, misterio, tensao, batalha, triste,
//   vitoria, epico) plus the title, in medieval modes, for harp, flute, strings, bells and drum;
// - voices: wordless exclamations at the start of a line (a "hah!", a "hm", an "oh!"),
//   shaped from each character's pitch and vowel filters, the way handheld RPGs do it.
// Light on the phone: few voices at a time, every note's nodes disconnected when it ends.

type Note = [beat: number, deg: number, len: number];

interface Piece {
  bpm: number;
  root: number; // MIDI note of the scale's first degree
  mode: number[]; // semitone steps from the root, 7 notes
  bars: number; // loop length in 4/4 bars
  chords: number[]; // one scale degree per bar (bass and pad)
  melody: Note[]; // [beat from the loop start, scale degree, beats]
  lead: "flauta" | "harpa" | "sino";
  arp?: number[]; // degrees above the chord, played in eighths
  drum?: "marcha" | "batalha" | "leve";
  pad?: boolean;
}

const DORIAN = [0, 2, 3, 5, 7, 9, 10];
const AEOLIAN = [0, 2, 3, 5, 7, 8, 10];
const MIXO = [0, 2, 4, 5, 7, 9, 10];
const IONIAN = [0, 2, 4, 5, 7, 9, 11];
const PHRYGIAN = [0, 1, 3, 5, 7, 8, 10];

// Original melodies, written for this game.
export const PIECES: Record<string, Piece> = {
  titulo: {
    bpm: 84,
    root: 62,
    mode: DORIAN,
    bars: 8,
    chords: [0, 6, 3, 4, 0, 6, 2, 4],
    lead: "flauta",
    pad: true,
    arp: [0, 2, 4, 7],
    melody: [
      [0, 4, 1.5],
      [1.5, 5, 0.5],
      [2, 4, 1],
      [3, 2, 1],
      [4, 3, 2],
      [6, 1, 2],
      [8, 2, 1.5],
      [9.5, 3, 0.5],
      [10, 4, 1],
      [11, 6, 1],
      [12, 7, 3],
      [16, 7, 1],
      [17, 6, 1],
      [18, 4, 2],
      [20, 5, 1.5],
      [21.5, 4, 0.5],
      [22, 3, 2],
      [24, 2, 1],
      [25, 3, 1],
      [26, 4, 1],
      [27, 2, 1],
      [28, 0, 4],
    ],
  },
  calma: {
    bpm: 76,
    root: 65,
    mode: IONIAN,
    bars: 8,
    chords: [0, 3, 5, 4, 0, 3, 1, 4],
    lead: "harpa",
    arp: [0, 2, 4, 2],
    melody: [
      [0, 2, 1],
      [1, 4, 1],
      [2, 5, 2],
      [4, 4, 1],
      [5, 3, 1],
      [6, 2, 2],
      [8, 5, 1],
      [9, 7, 1],
      [10, 6, 1],
      [11, 5, 1],
      [12, 4, 4],
      [16, 2, 1],
      [17, 3, 1],
      [18, 4, 1.5],
      [19.5, 3, 0.5],
      [20, 2, 2],
      [22, 1, 2],
      [24, 0, 1],
      [25, 1, 1],
      [26, 2, 2],
      [28, 0, 4],
    ],
  },
  misterio: {
    bpm: 66,
    root: 57,
    mode: PHRYGIAN,
    bars: 8,
    chords: [0, 1, 0, 6, 0, 1, 5, 4],
    lead: "sino",
    pad: true,
    arp: [0, 4, 7, 4],
    melody: [
      [0, 7, 2],
      [3, 8, 1],
      [4, 7, 3],
      [8, 5, 2],
      [11, 4, 1],
      [12, 3, 4],
      [16, 7, 1],
      [17, 8, 1],
      [18, 9, 2],
      [20, 8, 2],
      [22, 7, 2],
      [24, 4, 3],
      [27, 5, 1],
      [28, 4, 4],
    ],
  },
  tensao: {
    bpm: 104,
    root: 59,
    mode: AEOLIAN,
    bars: 4,
    chords: [0, 5, 3, 4],
    lead: "harpa",
    drum: "marcha",
    arp: [0, 2, 4, 7, 4, 2, 0, 2],
    melody: [
      [0, 7, 0.5],
      [0.5, 6, 0.5],
      [1, 7, 1],
      [3, 4, 1],
      [4, 5, 0.5],
      [4.5, 4, 0.5],
      [5, 5, 1],
      [7, 2, 1],
      [8, 3, 1],
      [9, 4, 1],
      [10, 5, 1],
      [11, 6, 1],
      [12, 7, 2],
      [14, 4, 2],
    ],
  },
  batalha: {
    bpm: 132,
    root: 62,
    mode: DORIAN,
    bars: 4,
    chords: [0, 6, 5, 4],
    lead: "flauta",
    drum: "batalha",
    arp: [0, 4, 7, 4, 0, 4, 7, 9],
    pad: true,
    melody: [
      [0, 7, 0.5],
      [0.5, 7, 0.5],
      [1, 9, 1],
      [2, 8, 0.5],
      [2.5, 7, 0.5],
      [3, 6, 1],
      [4, 7, 1.5],
      [5.5, 6, 0.5],
      [6, 4, 2],
      [8, 5, 0.5],
      [8.5, 6, 0.5],
      [9, 7, 1],
      [10, 9, 1],
      [11, 10, 1],
      [12, 9, 1.5],
      [13.5, 7, 0.5],
      [14, 7, 2],
    ],
  },
  triste: {
    bpm: 60,
    root: 60,
    mode: AEOLIAN,
    bars: 8,
    chords: [0, 5, 2, 6, 0, 3, 4, 0],
    lead: "flauta",
    pad: true,
    melody: [
      [0, 4, 2],
      [2, 3, 1],
      [3, 2, 1],
      [4, 0, 3],
      [8, 2, 2],
      [10, 3, 1],
      [11, 4, 1],
      [12, 5, 4],
      [16, 5, 2],
      [18, 4, 1],
      [19, 3, 1],
      [20, 2, 3],
      [24, 1, 2],
      [26, 2, 1],
      [27, -1, 1],
      [28, 0, 4],
    ],
  },
  vitoria: {
    bpm: 112,
    root: 67,
    mode: IONIAN,
    bars: 4,
    chords: [0, 3, 4, 0],
    lead: "flauta",
    drum: "leve",
    arp: [0, 2, 4, 7],
    pad: true,
    melody: [
      [0, 4, 1],
      [1, 4, 0.5],
      [1.5, 5, 0.5],
      [2, 7, 2],
      [4, 6, 1],
      [5, 5, 1],
      [6, 4, 2],
      [8, 5, 1],
      [9, 6, 1],
      [10, 7, 1],
      [11, 8, 1],
      [12, 7, 4],
    ],
  },
  epico: {
    bpm: 92,
    root: 57,
    mode: MIXO,
    bars: 8,
    chords: [0, 6, 3, 0, 0, 6, 4, 4],
    lead: "flauta",
    drum: "marcha",
    pad: true,
    arp: [0, 4, 7, 4],
    melody: [
      [0, 4, 2],
      [2, 7, 2],
      [4, 6, 1],
      [5, 5, 1],
      [6, 4, 2],
      [8, 3, 2],
      [10, 4, 1],
      [11, 5, 1],
      [12, 6, 4],
      [16, 7, 2],
      [18, 9, 2],
      [20, 8, 1],
      [21, 7, 1],
      [22, 6, 2],
      [24, 7, 1.5],
      [25.5, 6, 0.5],
      [26, 5, 2],
      [28, 4, 4],
    ],
  },
};

const midiHz = (m: number) => 440 * Math.pow(2, (m - 69) / 12);
function degHz(p: Piece, deg: number, octave = 0) {
  const o = Math.floor(deg / 7);
  const d = ((deg % 7) + 7) % 7;
  return midiHz(p.root + 12 * (o + octave) + p.mode[d]);
}

class Sound {
  ac: AudioContext | null = null;
  out: GainNode | null = null;
  musicBus: GainNode | null = null;
  voiceBus: GainNode | null = null;
  verb: ConvolverNode | null = null;
  noise: AudioBuffer | null = null;
  private piece: Piece | null = null;
  private wanted = "";
  private start = 0;
  private next = 0; // next beat to schedule, counted from start
  private timer: ReturnType<typeof setInterval> | undefined;
  private keepAwake: HTMLAudioElement | null = null;
  music = true;
  voices = true;

  private unlock = () => {
    if (!this.ac) return;
    this.loud(true);
    if (this.ac.state === "suspended" && !document.hidden)
      this.ac.resume().catch(() => {});
  };
  private visibility = () => {
    if (!this.ac) return;
    if (document.hidden) this.ac.suspend().catch(() => {});
    else this.ac.resume().catch(() => {});
  };

  // iPhones mute web sound with the silent switch unless the page says it plays media.
  private loud(on: boolean) {
    const session = (
      navigator as unknown as { audioSession?: { type: string } }
    ).audioSession;
    if (session) {
      try {
        session.type = on ? "playback" : "auto";
      } catch {
        // an older browser: the switch keeps muting
      }
      return;
    }
    if (!on) return void this.keepAwake?.pause();
    this.keepAwake ??= silentLoop();
    this.keepAwake.play().catch(() => {});
  }

  private init(): boolean {
    if (this.ac) return true;
    const AC =
      window.AudioContext ??
      (window as unknown as { webkitAudioContext?: typeof AudioContext })
        .webkitAudioContext;
    if (!AC) return false;
    const ac = (this.ac = new AC());
    this.out = ac.createGain();
    this.out.gain.value = 0.8;
    const comp = ac.createDynamicsCompressor();
    comp.threshold.value = -16;
    comp.ratio.value = 3;
    this.out.connect(comp).connect(ac.destination);
    this.musicBus = ac.createGain();
    this.musicBus.gain.value = 0.42;
    this.musicBus.connect(this.out);
    this.voiceBus = ac.createGain();
    this.voiceBus.gain.value = 0.9;
    this.voiceBus.connect(this.out);
    this.verb = ac.createConvolver();
    this.verb.buffer = impulse(ac, 1.8, 2.6);
    const wet = ac.createGain();
    wet.gain.value = 0.32;
    this.verb.connect(wet).connect(this.out);
    this.noise = noiseBuffer(ac);
    document.addEventListener("pointerdown", this.unlock, true);
    document.addEventListener("keydown", this.unlock, true);
    document.addEventListener("visibilitychange", this.visibility);
    this.loud(true);
    return true;
  }

  /** Plays the piece for a mood (crossfading), or nothing. */
  play(mood: string) {
    this.wanted = mood;
    if (!this.music || !mood || !PIECES[mood]) return this.stopMusic();
    if (!this.init()) return;
    this.unlock();
    const ac = this.ac!;
    if (this.piece === PIECES[mood] && this.timer) return;
    const fadeAt = ac.currentTime;
    this.musicBus!.gain.cancelScheduledValues(fadeAt);
    this.musicBus!.gain.setValueAtTime(this.musicBus!.gain.value, fadeAt);
    this.musicBus!.gain.linearRampToValueAtTime(0.0001, fadeAt + 0.6);
    this.musicBus!.gain.linearRampToValueAtTime(0.42, fadeAt + 1.4);
    this.piece = PIECES[mood];
    this.start = fadeAt + 0.7;
    this.next = 0;
    clearInterval(this.timer);
    this.timer = setInterval(() => this.pump(), 120);
    this.pump();
  }

  stopMusic() {
    clearInterval(this.timer);
    this.timer = undefined;
    this.piece = null;
    if (this.ac && this.musicBus) {
      const t = this.ac.currentTime;
      this.musicBus.gain.cancelScheduledValues(t);
      this.musicBus.gain.setTargetAtTime(0.0001, t, 0.3);
      setTimeout(
        () => this.musicBus && this.ac && (this.musicBus.gain.value = 0.42),
        1500,
      );
    }
  }

  setMusic(on: boolean) {
    this.music = on;
    if (on) this.play(this.wanted);
    else this.stopMusic();
  }

  private pump() {
    const ac = this.ac;
    const p = this.piece;
    if (!ac || !p || ac.state !== "running") return;
    const spb = 60 / p.bpm;
    const loop = p.bars * 4;
    while (this.start + this.next * spb < ac.currentTime + 0.6) {
      const b = this.next;
      const t = this.start + b * spb;
      const inLoop = b % loop;
      const bar = Math.floor(inLoop / 4);
      const chord = p.chords[bar];
      if (inLoop % 4 === 0) {
        this.bass(degHz(p, chord, -2), t, spb * 3.6);
        if (p.pad)
          [0, 2, 4].forEach((d) =>
            this.pad(degHz(p, chord + d, 0), t, spb * 4),
          );
      }
      if (p.arp) {
        for (let e = 0; e < 2; e++) {
          const i = (inLoop * 2 + e) % p.arp.length;
          this.pluck(
            degHz(p, chord + p.arp[i], 0),
            t + e * spb * 0.5,
            spb * 0.9,
            0.09,
          );
        }
      }
      for (const [at, deg, len] of p.melody) {
        if (at >= inLoop && at < inLoop + 1)
          this.lead(
            p.lead,
            degHz(p, deg, 1),
            t + (at - inLoop) * spb,
            len * spb,
          );
      }
      if (p.drum) this.drum(p.drum, inLoop % 4, t, spb);
      this.next++;
    }
  }

  // ---- instruments ----
  private env(
    g: GainNode,
    t: number,
    peak: number,
    attack: number,
    dur: number,
  ) {
    g.gain.setValueAtTime(0.0001, t);
    g.gain.exponentialRampToValueAtTime(peak, t + attack);
    g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
  }
  private voice(
    type: OscillatorType,
    f: number,
    t: number,
    dur: number,
    peak: number,
    attack: number,
    cutoff: number,
    wet = true,
    bus = this.musicBus!,
  ) {
    const ac = this.ac!;
    const o = ac.createOscillator();
    o.type = type;
    o.frequency.value = f;
    const lp = ac.createBiquadFilter();
    lp.type = "lowpass";
    lp.frequency.value = cutoff;
    const g = ac.createGain();
    this.env(g, t, peak, attack, dur);
    o.connect(lp).connect(g).connect(bus);
    if (wet) g.connect(this.verb!);
    o.start(t);
    o.stop(t + dur + 0.05);
    o.onended = () => [o, lp, g].forEach((n) => n.disconnect());
    return o;
  }
  private pluck(f: number, t: number, dur: number, peak: number) {
    this.voice("triangle", f, t, Math.max(0.4, dur * 1.6), peak, 0.004, 2600);
  }
  private bass(f: number, t: number, dur: number) {
    this.voice("triangle", f, t, dur, 0.22, 0.02, 600, false);
  }
  private pad(f: number, t: number, dur: number) {
    this.voice("sawtooth", f, t, dur, 0.025, dur * 0.35, 900);
  }
  private lead(kind: Piece["lead"], f: number, t: number, dur: number) {
    if (kind === "harpa") return this.pluck(f, t, dur, 0.16);
    if (kind === "sino") {
      this.voice("sine", f, t, dur + 1.4, 0.12, 0.003, 4000);
      this.voice("sine", f * 2.76, t, dur + 0.5, 0.03, 0.003, 6000);
      return;
    }
    const o = this.voice("sine", f, t, dur + 0.15, 0.13, 0.06, 3200);
    const lfo = this.ac!.createOscillator();
    const depth = this.ac!.createGain();
    lfo.frequency.value = 5.2;
    depth.gain.value = f * 0.006;
    lfo.connect(depth).connect(o.frequency);
    lfo.start(t + 0.15);
    lfo.stop(t + dur + 0.2);
    lfo.onended = () => [lfo, depth].forEach((n) => n.disconnect());
  }
  private hit(
    t: number,
    f0: number,
    f1: number,
    dur: number,
    peak: number,
    noise = 0,
  ) {
    const ac = this.ac!;
    const o = ac.createOscillator();
    o.frequency.setValueAtTime(f0, t);
    o.frequency.exponentialRampToValueAtTime(f1, t + dur);
    const g = ac.createGain();
    this.env(g, t, peak, 0.003, dur);
    o.connect(g).connect(this.musicBus!);
    o.start(t);
    o.stop(t + dur + 0.02);
    o.onended = () => [o, g].forEach((n) => n.disconnect());
    if (noise) {
      const n = ac.createBufferSource();
      n.buffer = this.noise;
      const hp = ac.createBiquadFilter();
      hp.type = "highpass";
      hp.frequency.value = 2000;
      const ng = ac.createGain();
      this.env(ng, t, noise, 0.002, 0.12);
      n.connect(hp).connect(ng).connect(this.musicBus!);
      n.start(t, Math.random());
      n.stop(t + 0.15);
      n.onended = () => [n, hp, ng].forEach((x) => x.disconnect());
    }
  }
  private drum(
    kind: NonNullable<Piece["drum"]>,
    beat: number,
    t: number,
    spb: number,
  ) {
    if (kind === "leve") {
      if (beat === 0) this.hit(t, 120, 60, 0.25, 0.3);
      if (beat === 2) this.hit(t, 200, 120, 0.12, 0.08, 0.05);
      return;
    }
    if (kind === "marcha") {
      this.hit(t, 110, 55, 0.3, beat % 2 === 0 ? 0.35 : 0.18);
      if (beat === 3) this.hit(t + spb * 0.5, 110, 55, 0.2, 0.2);
      return;
    }
    this.hit(t, 130, 50, 0.22, 0.45);
    this.hit(t + spb * 0.5, 240, 150, 0.08, 0.06, 0.08);
    if (beat % 2 === 1) this.hit(t, 180, 90, 0.14, 0.2, 0.12);
  }

  // ---- voices ----
  /** A wordless exclamation for a line said in this mood. */
  grunt(
    v:
      | { tom: number; tipo: string; idade?: string; especial?: string }
      | undefined,
    estado: string,
  ) {
    if (!this.voices || !v || !this.init()) return;
    this.unlock();
    const ac = this.ac!;
    const t = ac.currentTime + 0.02;
    const base =
      (v.tipo === "f" ? 215 : 118) *
      (v.tom || 1) *
      (v.idade === "velho" ? 0.92 : 1);
    const fmt = v.tipo === "f" ? 1.16 : 1;
    const kind = GRUNTS[estado] ?? GRUNTS.neutro;
    for (const s of kind) this.syllable(t + s.at, base, fmt, s, v.especial);
  }

  /** A short pain sound (lost vigor). */
  ouch(v: { tom: number; tipo: string; especial?: string } | undefined) {
    if (!this.voices || !v || !this.init()) return;
    const t = this.ac!.currentTime + 0.02;
    const base = (v.tipo === "f" ? 215 : 118) * (v.tom || 1);
    this.syllable(
      t,
      base,
      v.tipo === "f" ? 1.16 : 1,
      { at: 0, vowel: "u", len: 0.22, p0: 1.3, p1: 0.8, breath: 0.4 },
      v.especial,
    );
  }

  private syllable(
    t: number,
    f0: number,
    fmt: number,
    s: Syllable,
    especial?: string,
  ) {
    const ac = this.ac!;
    const nodes: AudioNode[] = [];
    const o = ac.createOscillator();
    o.type = "sawtooth";
    const low = especial === "fera" ? 0.55 : 1;
    o.frequency.setValueAtTime(f0 * s.p0 * low, t);
    o.frequency.linearRampToValueAtTime(
      f0 * (s.pMid ?? (s.p0 + s.p1) / 2) * low,
      t + s.len * 0.4,
    );
    o.frequency.exponentialRampToValueAtTime(f0 * s.p1 * low, t + s.len);
    const src = ac.createGain();
    src.gain.value = 1;
    o.connect(src);
    nodes.push(o, src);
    // breath: noise mixed in (an "h" at the start, then air)
    const n = ac.createBufferSource();
    n.buffer = this.noise;
    const ng = ac.createGain();
    ng.gain.setValueAtTime(s.breath ?? 0.25, t);
    ng.gain.exponentialRampToValueAtTime(0.03, t + s.len * 0.5);
    n.connect(ng).connect(src);
    nodes.push(n, ng);
    if (s.trem || especial === "fera") {
      const lfo = ac.createOscillator();
      const d = ac.createGain();
      lfo.frequency.value = especial === "fera" ? 38 : (s.trem ?? 24);
      d.gain.value = 0.55;
      lfo.connect(d).connect(src.gain);
      lfo.start(t);
      lfo.stop(t + s.len + 0.05);
      nodes.push(lfo, d);
    }
    const g = ac.createGain();
    g.gain.setValueAtTime(0.0001, t);
    g.gain.exponentialRampToValueAtTime(0.5, t + 0.025);
    g.gain.setValueAtTime(0.5, t + s.len * 0.6);
    g.gain.exponentialRampToValueAtTime(0.0001, t + s.len);
    nodes.push(g);
    const [f1, f2, f3] = VOWELS[s.vowel];
    for (const [f, q, amp] of [
      [f1, 9, 1],
      [f2, 11, 0.55],
      [f3, 13, 0.25],
    ] as const) {
      const bp = ac.createBiquadFilter();
      bp.type = "bandpass";
      bp.frequency.value = f * fmt;
      bp.Q.value = q;
      const a = ac.createGain();
      a.gain.value = amp * 3.2;
      src.connect(bp).connect(a).connect(g);
      nodes.push(bp, a);
    }
    let tail: AudioNode = g;
    if (especial === "elmo" || especial === "mascara") {
      const lp = ac.createBiquadFilter();
      lp.type = especial === "elmo" ? "lowpass" : "peaking";
      lp.frequency.value = especial === "elmo" ? 900 : 1400;
      if (especial === "mascara") lp.gain.value = 10;
      const dl = ac.createDelay(0.05);
      dl.delayTime.value = especial === "elmo" ? 0.011 : 0.006;
      const fb = ac.createGain();
      fb.gain.value = 0.55;
      g.connect(lp);
      lp.connect(dl).connect(fb).connect(dl);
      const mix = ac.createGain();
      lp.connect(mix);
      dl.connect(mix);
      tail = mix;
      nodes.push(lp, dl, fb, mix);
    }
    tail.connect(this.voiceBus!);
    o.start(t);
    n.start(t, Math.random());
    o.stop(t + s.len + 0.05);
    n.stop(t + s.len + 0.05);
    o.onended = () =>
      setTimeout(() => nodes.forEach((x) => x.disconnect()), 200);
  }

  /** A dice rattle, then a chime that tells the result. */
  dice(resultado: string) {
    if (!this.voices || !this.init()) return;
    this.unlock();
    const ac = this.ac!;
    const t = ac.currentTime + 0.02;
    for (let i = 0; i < 7; i++) {
      const n = ac.createBufferSource();
      n.buffer = this.noise;
      const bp = ac.createBiquadFilter();
      bp.type = "bandpass";
      bp.frequency.value = 1800 + Math.random() * 1600;
      bp.Q.value = 3;
      const g = ac.createGain();
      const at = t + i * 0.07 + Math.random() * 0.03;
      this.env(g, at, 0.25, 0.002, 0.05);
      n.connect(bp).connect(g).connect(this.voiceBus!);
      n.start(at, Math.random());
      n.stop(at + 0.06);
      n.onended = () => [n, bp, g].forEach((x) => x.disconnect());
    }
    const notes =
      resultado === "sucesso"
        ? [72, 76, 79, 84]
        : resultado === "parcial"
          ? [72, 76, 74]
          : [64, 60, 55];
    notes.forEach((m, i) =>
      this.voice(
        "triangle",
        midiHz(m),
        t + 0.62 + i * 0.11,
        0.5,
        0.18,
        0.004,
        4000,
        true,
        this.voiceBus!,
      ),
    );
  }

  /** A soft whoosh or crash for a stage effect. */
  fx(efeito: string) {
    if (!this.voices || !this.init()) return;
    const ac = this.ac!;
    const t = ac.currentTime + 0.01;
    const n = ac.createBufferSource();
    n.buffer = this.noise;
    const f = ac.createBiquadFilter();
    f.type = efeito === "gelo" || efeito === "runas" ? "highpass" : "lowpass";
    f.frequency.setValueAtTime(
      efeito === "tremer" || efeito === "golpe" ? 300 : 1200,
      t,
    );
    f.frequency.exponentialRampToValueAtTime(
      efeito === "cura" ? 5000 : 120,
      t + 0.6,
    );
    const g = ac.createGain();
    this.env(g, t, efeito === "tremer" ? 0.6 : 0.3, 0.01, 0.7);
    n.connect(f).connect(g).connect(this.voiceBus!);
    n.start(t, Math.random());
    n.stop(t + 0.75);
    n.onended = () => [n, f, g].forEach((x) => x.disconnect());
  }

  destroy() {
    clearInterval(this.timer);
    document.removeEventListener("pointerdown", this.unlock, true);
    document.removeEventListener("keydown", this.unlock, true);
    document.removeEventListener("visibilitychange", this.visibility);
    this.loud(false);
    this.ac?.close().catch(() => {});
    this.ac = null;
    this.piece = null;
  }
}

interface Syllable {
  at: number;
  vowel: keyof typeof VOWELS;
  len: number;
  p0: number;
  p1: number;
  pMid?: number;
  breath?: number;
  trem?: number;
}

// Formants (Hz) of an adult male voice; a female voice scales them up.
const VOWELS = {
  a: [730, 1090, 2440],
  e: [530, 1840, 2480],
  i: [300, 2200, 2950],
  o: [570, 840, 2410],
  u: [320, 870, 2240],
  m: [260, 1000, 2200],
} as const;

// What each mood sounds like, as syllables: a "hah!", an "oh!", a sigh…
const GRUNTS: Record<string, Syllable[]> = {
  neutro: [{ at: 0, vowel: "m", len: 0.2, p0: 1, p1: 1.08, breath: 0.08 }],
  sorriso: [
    { at: 0, vowel: "e", len: 0.09, p0: 1.15, p1: 1.2, breath: 0.5 },
    { at: 0.12, vowel: "e", len: 0.11, p0: 1.22, p1: 1.1, breath: 0.5 },
  ],
  bravo: [
    { at: 0, vowel: "a", len: 0.3, p0: 0.9, p1: 0.82, breath: 0.35, trem: 26 },
  ],
  triste: [
    { at: 0, vowel: "a", len: 0.48, p0: 1.08, p1: 0.72, pMid: 1, breath: 0.55 },
  ],
  surpreso: [
    { at: 0, vowel: "o", len: 0.26, p0: 1, p1: 1.45, pMid: 1.1, breath: 0.15 },
  ],
  determinado: [
    { at: 0, vowel: "a", len: 0.2, p0: 1.05, p1: 0.92, pMid: 1.3, breath: 0.7 },
  ],
  desperta: [
    { at: 0, vowel: "a", len: 0.5, p0: 1.4, p1: 1.6, breath: 0.2 },
    { at: 0.02, vowel: "i", len: 0.5, p0: 2.1, p1: 2.4, breath: 0.1 },
  ],
};

function impulse(ac: AudioContext, seconds: number, decay: number) {
  const len = Math.floor(ac.sampleRate * seconds);
  const buf = ac.createBuffer(1, len, ac.sampleRate);
  const d = buf.getChannelData(0);
  for (let i = 0; i < len; i++)
    d[i] = (Math.random() * 2 - 1) * Math.pow(1 - i / len, decay);
  return buf;
}
function noiseBuffer(ac: AudioContext) {
  const len = ac.sampleRate * 2;
  const buf = ac.createBuffer(1, len, ac.sampleRate);
  const d = buf.getChannelData(0);
  for (let i = 0; i < len; i++) d[i] = Math.random() * 2 - 1;
  return buf;
}
// Half a second of silence as a WAV, looped by an <audio> element (older iPhones).
function silentLoop() {
  const n = 4000;
  const wav = new DataView(new ArrayBuffer(44 + n));
  const text = (at: number, str: string) =>
    [...str].forEach((c, k) => wav.setUint8(at + k, c.charCodeAt(0)));
  text(0, "RIFF");
  wav.setUint32(4, 36 + n, true);
  text(8, "WAVEfmt ");
  wav.setUint32(16, 16, true);
  wav.setUint16(20, 1, true);
  wav.setUint16(22, 1, true);
  wav.setUint32(24, 8000, true);
  wav.setUint32(28, 8000, true);
  wav.setUint16(32, 1, true);
  wav.setUint16(34, 8, true);
  text(36, "data");
  wav.setUint32(40, n, true);
  for (let i = 0; i < n; i++) wav.setUint8(44 + i, 128);
  const a = new Audio(
    URL.createObjectURL(new Blob([wav], { type: "audio/wav" })),
  );
  a.loop = true;
  a.setAttribute("playsinline", "");
  return a;
}

export function createSound() {
  return new Sound();
}
export type { Sound };
