// Atelier : test GPU WebGL2 avec vérification du rendu, test de décharge de
// la batterie, tests de périphériques notés par l'opérateur. Module autonome
// rendu dans #atl ; son état survit aux re-rendus de main.ts.
import { lang } from './i18n';
import * as App from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

const D: Record<string, [string, string, string]> = {
  'title': ['Atelier', 'Werkplaats', 'Workshop'],
  'intro': ['Tests guidés : carte graphique, batterie et périphériques. Le résultat est enregistré comme un rapport Rodage.', 'Begeleide tests: grafische kaart, batterij en randapparatuur. Het resultaat wordt als Rodage-rapport opgeslagen.', 'Guided tests: graphics, battery and peripherals. The result is saved as a Rodage report.'],
  'gpu': ['Carte graphique (WebGL2)', 'Grafische kaart (WebGL2)', 'Graphics (WebGL2)'],
  'gpu.d': ['Charge le GPU et vérifie l’image calculée chaque seconde.', 'Belast de GPU en controleert elke seconde het berekende beeld.', 'Loads the GPU and checks the computed image every second.'],
  'gpu.start': ['Lancer', 'Starten', 'Start'],
  'gpu.stop': ['Arrêter', 'Stoppen', 'Stop'],
  'gpu.nowebgl': ['WebGL2 indisponible dans cette fenêtre', 'WebGL2 niet beschikbaar in dit venster', 'WebGL2 unavailable in this window'],
  'gpu.stat': ['{s} s · {fps} images/s · {c} vérifications · {b} en erreur', '{s} s · {fps} beelden/s · {c} controles · {b} fout', '{s} s · {fps} fps · {c} checks · {b} failed'],
  'gpu.lost': ['Contexte graphique perdu (pilote réinitialisé)', 'Grafische context verloren (stuurprogramma hersteld)', 'Graphics context lost (driver reset)'],
  'bat': ['Batterie : décharge mesurée', 'Batterij: gemeten ontlading', 'Battery: measured discharge'],
  'bat.d': ['Sur batterie (secteur débranché). Mesure toutes les 30 s.', 'Op batterij (netstroom losgekoppeld). Meting elke 30 s.', 'On battery (AC unplugged). Reading every 30 s.'],
  'bat.none': ['Pas de batterie lisible', 'Geen leesbare batterij', 'No readable battery'],
  'bat.now': ['Charge {p} % · pleine charge {f} Wh · d’origine {d} Wh · {ac}', 'Lading {p} % · volle lading {f} Wh · oorspronkelijk {d} Wh · {ac}', 'Charge {p}% · full {f} Wh · design {d} Wh · {ac}'],
  'bat.ac': ['sur secteur', 'op netstroom', 'on AC'],
  'bat.dc': ['sur batterie', 'op batterij', 'on battery'],
  'bat.min': ['Durée max. (min)', 'Max. duur (min)', 'Max. duration (min)'],
  'bat.stop': ['Arrêt sous (%)', 'Stoppen onder (%)', 'Stop below (%)'],
  'bat.load': ['Charge processeur (moitié des cœurs)', 'Processorbelasting (helft van de kernen)', 'CPU load (half the cores)'],
  'bat.run': ['{m} min · {e} Wh consommés · {w} W · autonomie estimée {r} min', '{m} min · {e} Wh verbruikt · {w} W · geschatte autonomie {r} min', '{m} min · {e} Wh used · {w} W · estimated runtime {r} min'],
  'dev': ['Périphériques', 'Randapparatuur', 'Peripherals'],
  'dev.webcam': ['Webcam', 'Webcam', 'Webcam'],
  'dev.mic': ['Microphone', 'Microfoon', 'Microphone'],
  'dev.speakers': ['Haut-parleurs', 'Luidsprekers', 'Speakers'],
  'dev.keyboard': ['Clavier', 'Toetsenbord', 'Keyboard'],
  'dev.pixels': ['Écran (pixels morts)', 'Scherm (dode pixels)', 'Display (dead pixels)'],
  'try': ['Essayer', 'Proberen', 'Try'],
  'left': ['Gauche', 'Links', 'Left'],
  'right': ['Droite', 'Rechts', 'Right'],
  'keys': ['Touches pressées : {n}', 'Ingedrukte toetsen: {n}', 'Keys pressed: {n}'],
  'pixels.help': ['Plein écran : clic = couleur suivante, Échap = quitter', 'Volledig scherm: klik = volgende kleur, Esc = stoppen', 'Full screen: click = next colour, Esc = quit'],
  'ok': ['Fonctionne', 'Werkt', 'Works'],
  'ko': ['Défaillant', 'Defect', 'Faulty'],
  'note': ['remarque', 'opmerking', 'note'],
  'save': ['Enregistrer le rapport d’atelier', 'Werkplaatsrapport opslaan', 'Save workshop report'],
  'stop': ['Arrêter', 'Stoppen', 'Stop'],
  'start': ['Démarrer', 'Starten', 'Start'],
};
const DE: Record<string, string> = {
  "title": "Werkstatt",
  "intro": "Geführte Tests: Grafikkarte, Akku und Peripherie. Das Ergebnis wird als Rodage-Bericht gespeichert.",
  "gpu": "Grafikkarte (WebGL2)",
  "gpu.d": "Belastet die GPU und prüft jede Sekunde das berechnete Bild.",
  "gpu.start": "Starten",
  "gpu.stop": "Anhalten",
  "gpu.nowebgl": "WebGL2 in diesem Fenster nicht verfügbar",
  "gpu.stat": "{s} s · {fps} fps · {c} Prüfungen · {b} fehlgeschlagen",
  "gpu.lost": "Grafikkontext verloren (Treiberzurücksetzung)",
  "bat": "Akku: gemessene Entladung",
  "bat.d": "Im Akkubetrieb (Netzteil abgezogen). Messung alle 30 s.",
  "bat.none": "Kein lesbarer Akku",
  "bat.now": "Ladung {p} % · voll {f} Wh · Nennwert {d} Wh · {ac}",
  "bat.ac": "am Netz",
  "bat.dc": "im Akkubetrieb",
  "bat.min": "Höchstdauer (min)",
  "bat.stop": "Anhalten unter (%)",
  "bat.load": "CPU-Last (die Hälfte der Kerne)",
  "bat.run": "{m} min · {e} Wh verbraucht · {w} W · geschätzte Laufzeit {r} min",
  "dev": "Peripherie",
  "dev.webcam": "Webcam",
  "dev.mic": "Mikrofon",
  "dev.speakers": "Lautsprecher",
  "dev.keyboard": "Tastatur",
  "dev.pixels": "Bildschirm (tote Pixel)",
  "try": "Ausprobieren",
  "left": "Links",
  "right": "Rechts",
  "keys": "Gedrückte Tasten: {n}",
  "pixels.help": "Vollbild: Klick = nächste Farbe, Esc = beenden",
  "ok": "Funktioniert",
  "ko": "Defekt",
  "note": "Anmerkung",
  "save": "Werkstattbericht speichern",
  "stop": "Anhalten",
  "start": "Starten",
};
function tr(k: string, v: Record<string, unknown> = {}): string {
  const i = lang() === 'nl' ? 1 : lang() === 'en' || lang() === 'de' ? 2 : 0;
  return ((lang() === 'de' ? DE[k] : undefined) ?? D[k]?.[i] ?? k).replace(/\{(\w+)\}/g, (_, n) => String(v[n] ?? ''));
}
const esc = (s: unknown) => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]!));

interface GPURes { ran: boolean; seconds: number; frames: number; fps: number; checks: number; bad_checks: number; bad_pixels: number; context_lost: boolean; renderer: string; error: string }
const A = {
  gpu: null as GPURes | null, gpuRunning: false, gpuSecs: 30,
  bat: null as any, batNow: null as any, batRunning: false, batMin: 60, batStop: 20, batLoad: true, batUsed: false,
  dev: {} as Record<string, { status: string; note: string }>,
  keys: new Set<string>(),
  msg: '',
};
const devices = ['webcam', 'mic', 'speakers', 'keyboard', 'pixels'];

// ---------- GPU ----------
const VS = `#version 300 es
in vec2 p; void main(){ gl_Position = vec4(p, 0.0, 1.0); }`;
const FS_LOAD = `#version 300 es
precision highp float; uniform float t; uniform vec2 res; out vec4 o;
void main(){ vec2 uv = gl_FragCoord.xy / res; vec3 c = vec3(0.0); float a = t;
  for (int i = 0; i < 160; i++) { float f = float(i); c += 0.5 + 0.5 * cos(a + uv.xyx * (3.0 + f * 0.01) + vec3(0, 2, 4)); a += sin(dot(uv, vec2(f, 1.3))) * 0.05; }
  o = vec4(c / 160.0, 1.0); }`;
// Motif de vérification : même formule que internal/gpu.Pattern.
const FS_CHECK = `#version 300 es
precision highp float; precision highp int; uniform int frame; out vec4 o;
void main(){ ivec2 q = ivec2(gl_FragCoord.xy);
  int r = (q.x * 7 + q.y * 13 + frame * 3) & 255; int g = (q.x * 11 + q.y * 5 + frame * 7) & 255; int b = (q.x * 3 + q.y * 17 + frame) & 255;
  o = vec4(float(r), float(g), float(b), 255.0) / 255.0; }`;

function prog(gl: WebGL2RenderingContext, fs: string): WebGLProgram {
  const mk = (type: number, src: string) => { const s = gl.createShader(type)!; gl.shaderSource(s, src); gl.compileShader(s); if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(s) || 'shader'); return s; };
  const p = gl.createProgram()!; gl.attachShader(p, mk(gl.VERTEX_SHADER, VS)); gl.attachShader(p, mk(gl.FRAGMENT_SHADER, fs)); gl.bindAttribLocation(p, 0, 'p'); gl.linkProgram(p);
  if (!gl.getProgramParameter(p, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(p) || 'link');
  return p;
}

let stopGPU = () => {};
function b64(u: Uint8Array): string { let s = ''; for (let i = 0; i < u.length; i += 0x8000) s += String.fromCharCode(...u.subarray(i, i + 0x8000)); return btoa(s); }

async function runGPU() {
  const cv = document.getElementById('atl-gpu') as HTMLCanvasElement | null;
  const res: GPURes = { ran: true, seconds: 0, frames: 0, fps: 0, checks: 0, bad_checks: 0, bad_pixels: 0, context_lost: false, renderer: '', error: '' };
  A.gpu = res;
  const gl = cv?.getContext('webgl2', { preserveDrawingBuffer: false, antialias: false }) as WebGL2RenderingContext | null;
  if (!cv || !gl) { res.error = tr('gpu.nowebgl'); res.ran = false; draw(); return; }
  const ext = gl.getExtension('WEBGL_debug_renderer_info');
  res.renderer = ext ? String(gl.getParameter(ext.UNMASKED_RENDERER_WEBGL)) : String(gl.getParameter(gl.RENDERER));
  cv.addEventListener('webglcontextlost', e => { e.preventDefault(); res.context_lost = true; stopGPU(); }, { once: true });
  let pl: WebGLProgram, pc: WebGLProgram;
  try { pl = prog(gl, FS_LOAD); pc = prog(gl, FS_CHECK); } catch (e) { res.error = String(e); res.ran = false; draw(); return; }
  const buf = gl.createBuffer(); gl.bindBuffer(gl.ARRAY_BUFFER, buf);
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), gl.STATIC_DRAW);
  gl.enableVertexAttribArray(0); gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
  const N = 64, tex = gl.createTexture(), fb = gl.createFramebuffer();
  gl.bindTexture(gl.TEXTURE_2D, tex); gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, N, N, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
  gl.bindFramebuffer(gl.FRAMEBUFFER, fb); gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, tex, 0);
  gl.bindFramebuffer(gl.FRAMEBUFFER, null);
  const px = new Uint8Array(N * N * 4);
  const t0 = performance.now(); let lastCheck = t0, running = true, raf = 0;
  A.gpuRunning = true; draw();
  stopGPU = () => { running = false; cancelAnimationFrame(raf); A.gpuRunning = false; draw(); };
  const frame = async (now: number) => {
    if (!running) return;
    const el = (now - t0) / 1000;
    gl.useProgram(pl); gl.viewport(0, 0, cv.width, cv.height);
    gl.uniform1f(gl.getUniformLocation(pl, 't'), el); gl.uniform2f(gl.getUniformLocation(pl, 'res'), cv.width, cv.height);
    gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
    res.frames++; res.seconds = Math.round(el); res.fps = Math.round(res.frames / Math.max(el, 0.001) * 10) / 10;
    if (now - lastCheck >= 1000) {
      lastCheck = now;
      const f = res.checks % 256;
      gl.bindFramebuffer(gl.FRAMEBUFFER, fb); gl.viewport(0, 0, N, N); gl.useProgram(pc);
      gl.uniform1i(gl.getUniformLocation(pc, 'frame'), f); gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
      gl.readPixels(0, 0, N, N, gl.RGBA, gl.UNSIGNED_BYTE, px); gl.bindFramebuffer(gl.FRAMEBUFFER, null);
      res.checks++;
      const bad = await App.GPUVerify(f, N, N, b64(px));
      if (bad > 0) { res.bad_checks++; res.bad_pixels += bad; }
      const st = document.getElementById('atl-gpu-stat'); if (st) st.textContent = tr('gpu.stat', { s: res.seconds, fps: res.fps, c: res.checks, b: res.bad_checks });
    }
    if (el >= A.gpuSecs) { stopGPU(); return; }
    raf = requestAnimationFrame(frame);
  };
  raf = requestAnimationFrame(frame);
}

// ---------- Batterie ----------
async function readBat() { try { A.batNow = await App.BatteryRead(); } catch { A.batNow = null; } draw(); }
EventsOn('rodage:battery', (r: any) => { A.bat = r; draw(); });
EventsOn('rodage:battery:done', (r: any) => { A.bat = r; A.batRunning = false; A.batUsed = true; draw(); });

// ---------- Périphériques ----------
let media: MediaStream | null = null, audioCtx: AudioContext | null = null, meterRaf = 0;
function stopMedia() { media?.getTracks().forEach(t => t.stop()); media = null; cancelAnimationFrame(meterRaf); }

async function tryDevice(id: string, arg = '') {
  stopMedia();
  const box = document.getElementById('atl-dev-' + id);
  try {
    switch (id) {
      case 'webcam': {
        media = await navigator.mediaDevices.getUserMedia({ video: true });
        const v = document.createElement('video'); v.autoplay = true; v.muted = true; v.srcObject = media; v.style.maxWidth = '320px';
        box?.replaceChildren(v); break;
      }
      case 'mic': {
        media = await navigator.mediaDevices.getUserMedia({ audio: true });
        audioCtx = audioCtx ?? new AudioContext();
        const an = audioCtx.createAnalyser(); an.fftSize = 512; audioCtx.createMediaStreamSource(media).connect(an);
        const bar = document.createElement('div'); bar.className = 'atl-meter'; const fill = document.createElement('i'); bar.append(fill); box?.replaceChildren(bar);
        const data = new Uint8Array(an.fftSize);
        const loop = () => { an.getByteTimeDomainData(data); let m = 0; for (const x of data) m = Math.max(m, Math.abs(x - 128)); fill.style.width = Math.min(100, m / 1.28) + '%'; meterRaf = requestAnimationFrame(loop); };
        loop(); break;
      }
      case 'speakers': {
        audioCtx = audioCtx ?? new AudioContext();
        const o = audioCtx.createOscillator(), g = audioCtx.createGain(), p = audioCtx.createStereoPanner();
        o.frequency.value = 660; g.gain.value = 0.2; p.pan.value = arg === 'left' ? -1 : 1;
        o.connect(g).connect(p).connect(audioCtx.destination); o.start(); o.stop(audioCtx.currentTime + 1); break;
      }
      case 'pixels': {
        const colors = ['#ff0000', '#00ff00', '#0000ff', '#ffffff', '#000000'];
        let i = 0; const ov = document.createElement('div'); ov.className = 'atl-full'; ov.style.background = colors[0];
        ov.title = tr('pixels.help');
        const quit = () => { ov.remove(); document.removeEventListener('keydown', onKey); if (document.fullscreenElement) document.exitFullscreen(); };
        const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') quit(); };
        ov.addEventListener('click', () => { i++; if (i >= colors.length) quit(); else ov.style.background = colors[i]; });
        document.addEventListener('keydown', onKey); document.body.append(ov); ov.requestFullscreen?.().catch(() => {}); break;
      }
    }
  } catch (e) { A.msg = String(e); draw(); }
}
document.addEventListener('keydown', e => {
  if (!document.getElementById('atl-keys')) return;
  A.keys.add(e.code); const k = document.getElementById('atl-keys'); if (k) k.textContent = tr('keys', { n: A.keys.size }) + ' — ' + [...A.keys].slice(-12).join(' ');
});

// ---------- Vue ----------
export function atelierView(): string { return '<div id="atl"></div>'; }

export function atelierMount() { draw(); if (!A.batNow) readBat(); }
export function atelierLeave() { stopMedia(); stopGPU(); }

function draw() {
  const root = document.getElementById('atl');
  if (!root) return;
  const g = A.gpu, bn = A.batNow, b = A.bat;
  const devRow = (id: string) => {
    const st = A.dev[id] ?? { status: '', note: '' };
    const extra = id === 'speakers' ? `<button data-atl="try" data-dev="speakers" data-arg="left">${tr('left')}</button><button data-atl="try" data-dev="speakers" data-arg="right">${tr('right')}</button>`
      : id === 'keyboard' ? `<span id="atl-keys">${esc(tr('keys', { n: A.keys.size }))}</span>` : `<button data-atl="try" data-dev="${id}">${tr('try')}</button>`;
    return `<div class="atl-dev"><b>${tr('dev.' + id)}</b> ${extra}
      <button class="${st.status === 'ok' ? 'primary' : ''}" data-atl="mark" data-dev="${id}" data-st="ok">${tr('ok')}</button>
      <button class="${st.status === 'fail' ? 'danger' : ''}" data-atl="mark" data-dev="${id}" data-st="fail">${tr('ko')}</button>
      <input data-atl-note="${id}" placeholder="${tr('note')}" value="${esc(st.note)}"><div id="atl-dev-${id}"></div></div>`;
  };
  root.innerHTML = `<h1>${tr('title')}</h1><p class="note">${tr('intro')}</p>${A.msg ? `<div class="banner fail">${esc(A.msg)}</div>` : ''}
  <section><h2>${tr('gpu')}</h2><p class="note">${tr('gpu.d')}</p>
    <canvas id="atl-gpu" width="640" height="360" style="max-width:100%;background:#000"></canvas>
    <div><select data-atl-secs>${[30, 60, 300].map(s => `<option value="${s}" ${A.gpuSecs === s ? 'selected' : ''}>${s} s</option>`).join('')}</select>
    ${A.gpuRunning ? `<button data-atl="gpustop">${tr('gpu.stop')}</button>` : `<button class="primary" data-atl="gpu">${tr('gpu.start')}</button>`}
    <span id="atl-gpu-stat">${g ? esc(g.error || tr('gpu.stat', { s: g.seconds, fps: g.fps, c: g.checks, b: g.bad_checks })) : ''}</span>
    ${g?.context_lost ? `<b class="bad">${tr('gpu.lost')}</b>` : ''} ${g?.renderer ? `<small>${esc(g.renderer)}</small>` : ''}</div></section>
  <section><h2>${tr('bat')}</h2><p class="note">${tr('bat.d')}</p>
    <p>${bn ? esc(tr('bat.now', { p: bn.full_mwh ? Math.round(100 * bn.remaining_mwh / bn.full_mwh) : '?', f: (bn.full_mwh / 1000).toFixed(1), d: (bn.design_mwh / 1000).toFixed(1), ac: tr(bn.on_ac ? 'bat.ac' : 'bat.dc') })) : tr('bat.none')}</p>
    <label>${tr('bat.min')} <input type="number" min="5" max="240" value="${A.batMin}" data-atl-f="batMin"></label>
    <label>${tr('bat.stop')} <input type="number" min="5" max="90" value="${A.batStop}" data-atl-f="batStop"></label>
    <label><input type="checkbox" ${A.batLoad ? 'checked' : ''} data-atl-f="batLoad"> ${tr('bat.load')}</label>
    ${A.batRunning ? `<button data-atl="batstop">${tr('stop')}</button>` : `<button class="primary" data-atl="bat" ${bn ? '' : 'disabled'}>${tr('start')}</button>`}
    ${b ? `<p>${esc(tr('bat.run', { m: b.minutes, e: (b.energy_mwh / 1000).toFixed(1), w: b.avg_w, r: b.runtime_min }))}</p>` : ''}</section>
  <section><h2>${tr('dev')}</h2>${devices.map(devRow).join('')}</section>
  <button class="primary" data-atl="save">${tr('save')}</button>`;
}

document.addEventListener('click', async e => {
  const el = (e.target as HTMLElement).closest('[data-atl]') as HTMLElement | null;
  if (!el) return;
  A.msg = '';
  try {
    switch (el.dataset.atl) {
      case 'gpu': await runGPU(); break;
      case 'gpustop': stopGPU(); break;
      case 'bat': await App.StartBatteryTest(A.batMin, A.batStop, A.batLoad); A.batRunning = true; A.bat = null; draw(); break;
      case 'batstop': await App.StopBatteryTest(); break;
      case 'try': await tryDevice(el.dataset.dev!, el.dataset.arg); break;
      case 'mark': { const id = el.dataset.dev!; A.dev[id] = { status: el.dataset.st!, note: A.dev[id]?.note ?? '' }; stopMedia(); draw(); break; }
      case 'save': {
        const devs = Object.entries(A.dev).map(([id, v]) => ({ id, status: v.status, note: v.note }));
        const v = await App.SaveWorkshop({ gpu: A.gpu?.ran ? A.gpu : null, battery: A.batUsed, devices: devs } as any);
        window.dispatchEvent(new CustomEvent('rodage:show', { detail: v }));
        break;
      }
    }
  } catch (err) { A.msg = String(err); draw(); }
});
document.addEventListener('change', e => {
  const el = e.target as HTMLInputElement;
  if (el.dataset.atlSecs !== undefined) A.gpuSecs = Number(el.value) || 30;
  const f = el.dataset.atlF;
  if (f === 'batMin') A.batMin = Number(el.value) || 60;
  if (f === 'batStop') A.batStop = Number(el.value) || 20;
  if (f === 'batLoad') A.batLoad = el.checked;
  const n = el.dataset.atlNote;
  if (n) A.dev[n] = { status: A.dev[n]?.status ?? '', note: el.value };
});
