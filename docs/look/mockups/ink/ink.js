// Inks a drawing. Give it flat shapes and where the light is, and it works out which parts
// are lost in black, and how heavy each line should be.
//
// Shapes are written as "x,y x,y". A point is part of a curve unless it ends in "*", which makes
// it a corner. Everything's random in the same way every time, so a drawing never changes.
const BLACK = '#0b090c'

function random(seed) {
  let a = seed >>> 0
  return () => { a = (a + 0x6d2b79f5) | 0; let t = Math.imul(a ^ (a >>> 15), 1 | a); t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t; return ((t ^ (t >>> 14)) >>> 0) / 4294967296 }
}
const hash = (x, y) => { let h = Math.imul(x, 374761393) + Math.imul(y, 668265263); h = Math.imul(h ^ (h >>> 13), 1274126177); return ((h ^ (h >>> 16)) >>> 0) / 4294967296 }
// Smooth noise from 0 to 1.
function noise(x, y) {
  const i = Math.floor(x), j = Math.floor(y), u = x - i, v = y - j, a = u * u * (3 - 2 * u), b = v * v * (3 - 2 * v)
  const p = hash(i, j), q = hash(i + 1, j), r = hash(i, j + 1), s = hash(i + 1, j + 1)
  return p + (q - p) * a + (r - p) * b + (p - q - r + s) * a * b
}
const mix = (a, b, t) => a + (b - a) * t
const clamp = (v, a = 0, b = 1) => v < a ? a : v > b ? b : v
const rgb = hex => [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16))

const parse = text => Array.isArray(text) ? text : text.trim().split(/\s+/).map(p => { const [x, y] = p.replace('*', '').split(',').map(Number); return { x, y, sharp: p.endsWith('*') } })

// Turns points into a lot of points along a curve.
function curve(text, closed = true, step = 4) {
  const p = parse(text), n = p.length, out = [], at = i => closed ? p[(i + n) % n] : p[clamp(i, 0, n - 1)]
  for (let i = 0; i < (closed ? n : n - 1); i++) {
    const a = at(i - 1), b = at(i), c = at(i + 1), d = at(i + 2), k = 1 / 15
    const x1 = b.sharp ? b.x + (c.x - b.x) * .3 : b.x + (c.x - a.x) * k, y1 = b.sharp ? b.y + (c.y - b.y) * .3 : b.y + (c.y - a.y) * k
    const x2 = c.sharp ? c.x - (c.x - b.x) * .3 : c.x - (d.x - b.x) * k, y2 = c.sharp ? c.y - (c.y - b.y) * .3 : c.y - (d.y - b.y) * k
    const steps = Math.max(2, Math.ceil(Math.hypot(c.x - b.x, c.y - b.y) / step))
    for (let s = 0; s < steps; s++) {
      const t = s / steps, m = 1 - t
      out.push({ x: m * m * m * b.x + 3 * m * m * t * x1 + 3 * m * t * t * x2 + t * t * t * c.x, y: m * m * m * b.y + 3 * m * m * t * y1 + 3 * m * t * t * y2 + t * t * t * c.y })
    }
  }
  if (!closed) out.push({ x: p[n - 1].x, y: p[n - 1].y })
  return out
}
const shaky = (pts, amount, seed) => pts.map(p => ({ x: p.x + (noise(p.x / 23 + seed, p.y / 23) - .5) * amount * 2, y: p.y + (noise(p.x / 23, p.y / 23 + seed + 40) - .5) * amount * 2 }))
const path = (pts, closed = true) => { const d = new Path2D(); pts.forEach((p, i) => i ? d.lineTo(p.x, p.y) : d.moveTo(p.x, p.y)); if (closed) d.closePath(); return d }
const canvas = (w, h) => { const c = document.createElement('canvas'); c.width = Math.ceil(w); c.height = Math.ceil(h); return c }
const bounds = pts => pts.reduce((b, p) => [Math.min(b[0], p.x), Math.min(b[1], p.y), Math.max(b[2], p.x), Math.max(b[3], p.y)], [1e9, 1e9, -1e9, -1e9])

class Drawing {
  // k is how many dots there are for each unit. light points towards the light.
  constructor(w, h, { k = 1, top = 0, cut, light = [-.6, -.8], lit = '#ffab5c', cold = '#23202c', line = 6, seed = 1, grain = 1, warmth = 1 } = {}) {
    const l = Math.hypot(...light)
    Object.assign(this, { w, h, k, light: [light[0] / l, light[1] / l], lit: rgb(lit), cold: rgb(cold), line, seed, grain, warmth, cut, layers: [], n: 0 })
    this.at = p => ({ ...p, y: p.y + top }); this.h = h + top
    this.c = canvas(w * k, this.h * k); this.g = this.c.getContext('2d', { willReadFrequently: true }); this.g.scale(k, k); this.g.lineJoin = 'round'
  }

  // Draw some of it smaller, turned, or somewhere else. x and y are what it turns around.
  moved({ x = 0, y = 0, scale = 1, turn = 0, dx = 0, dy = 0 }, draw) {
    const was = this.at, c = Math.cos(turn) * scale, s = Math.sin(turn) * scale
    this.at = p => was({ ...p, x: x + dx + (p.x - x) * c - (p.y - y) * s, y: y + dy + (p.x - x) * s + (p.y - y) * c })
    draw(this); this.at = was; return this
  }
  points(text) { return parse(text).map(this.at) }

  // Everything from here on belongs to a bone. It makes no difference to a drawing that's kept whole.
  // For the game, cut says how big the pictures are, and how each bone has moved from where it's drawn.
  on(bone) {
    if (!this.cut) return this
    const c = canvas(this.cut.w, this.cut.h), g = this.g = c.getContext('2d', { willReadFrequently: true })
    g.lineJoin = 'round'; g.setTransform(this.cut.moved(bone)); this.last = null; this.layers.push({ bone, c, glows: this.glows = [] }); return this
  }
  // A picture for each run of shapes on the same bone, from the back. Each has its own black edge, so an arm
  // stands out from the body behind it.
  pieces({ edge = this.line * .55, fall = .5 } = {}) {
    return this.layers.map(({ bone, c, glows }) => {
      const m = this.cut.moved(bone), k = Math.hypot(m.a, m.b), out = edged(c, edge * k), g = out.getContext('2d')
      g.setTransform(m); darker(g, this.h, fall, [-2000, -2000, 5000, 5000]); this.shine(g, glows)
      return { bone, c: out }
    })
  }

  // One solid part, in flat colour. A jagged line cuts across it, and everything past the line is black.
  //   black: how much of it is lost, from 0 to 1    line: the outline, 0 for none
  //   shade: which way the shadow lies, if it shouldn't be worked out    teeth: how ragged its edge is
  //   lost: how much of the colour is left in the black, for something on a background that's black already
  part(text, colour, { black = .5, line = this.line, shaky: by = 1.2, shade, teeth = 1, lost = 0, light = this.light, shine = 1 } = {}) {
    const { g } = this, seed = this.seed * 31 + this.n++ * 7, pts = shaky(curve(this.points(text)), by, seed), d = path(pts), c = rgb(colour)
    const flat = (k, to = [0, 0, 0], t = 0) => `rgb(${c.map((v, i) => Math.round(clamp(mix(v * k, to[i], t), 0, 255))).join()})`
    // Along an arm or a leg, the shadow runs the length of it.
    let mx = 0, my = 0, xx = 0, yy = 0, xy = 0; for (const p of pts) { mx += p.x / pts.length; my += p.y / pts.length }
    for (const p of pts) { xx += (p.x - mx) ** 2; yy += (p.y - my) ** 2; xy += (p.x - mx) * (p.y - my) }
    const turn = .5 * Math.atan2(2 * xy, xx - yy), gap = Math.hypot(xx - yy, 2 * xy) / (xx + yy)
    let sx = -light[0], sy = -light[1] * .55
    if (gap > .35) { const px = -Math.sin(turn), py = Math.cos(turn), way = px * sx + py * sy < 0 ? -1 : 1; sx = mix(sx, px * way, .8); sy = mix(sy, py * way, .8) }
    if (shade) [sx, sy] = shade
    const l = Math.hypot(sx, sy) || 1; sx /= l; sy /= l
    let u0 = 1e9, u1 = -1e9, v0 = 1e9, v1 = -1e9; for (const p of pts) { const u = p.x * sx + p.y * sy, v = -p.x * sy + p.y * sx; u0 = Math.min(u0, u); u1 = Math.max(u1, u); v0 = Math.min(v0, v); v1 = Math.max(v1, v) }
    const wide = u1 - u0, long = v1 - v0
    const past = (f, bite, which) => {
      const r = random(seed + which), at = (u, v) => ({ x: u * sx - v * sy, y: u * sy + v * sx }), o = [], base = u0 + wide * f
      for (let v = v0 - 10; v < v1 + 10;) { const step = clamp(long * (.07 + r() * .24), 9, 90), bow = (noise(v / 75 + seed, which) - .5) * wide * .34, deep = r() < .45 ? 0 : r() ** 1.6 * 1.7; o.push(at(base + bow, v), at(base + bow - wide * bite * deep, v + step * (.55 + r() * .4))); v += step }
      return path([...o, at(u1 + 20, v1 + 20), at(u1 + 20, v0 - 20)])
    }
    g.save(); g.clip(d)
    g.fillStyle = flat(1.04, [246, 222, 176], .26 * shine); g.fill(d)
    if (black > 0) {
      const f = 1 - black * .72
      g.fillStyle = flat(.86); g.fill(past(f * .42, .05 * teeth, 1)); g.fillStyle = flat(.5); g.fill(past(f * .8, .08 * teeth, 2)); g.fillStyle = lost ? flat(lost) : BLACK; g.fill(past(f, .17 * teeth, 3))
    }
    g.restore(); this.last = d
    if (line) this.outline(pts, line, seed, [-sx, -sy])
    return this
  }

  // Goes round a shape. It's thin on the lit side, and thick on the other.
  outline(pts, w, seed = 1, light = this.light) {
    const { g } = this, n = pts.length, area = pts.reduce((s, p, i) => { const q = pts[(i + 1) % n]; return s + p.x * q.y - q.x * p.y }, 0), turn = area > 0 ? 1 : -1, out = [], inn = []
    pts.forEach((p, i) => {
      const a = pts[(i - 2 + n) % n], b = pts[(i + 2) % n], l = Math.hypot(b.x - a.x, b.y - a.y) || 1, nx = (b.y - a.y) / l * turn, ny = -(b.x - a.x) / l * turn
      const v = w * (.34 + .7 * clamp(-(nx * light[0] + ny * light[1])) + .5 * (noise(p.x / 26 + seed, p.y / 26) - .35))
      out.push({ x: p.x + nx * v * .35, y: p.y + ny * v * .35 }); inn.push({ x: p.x - nx * v * .65, y: p.y - ny * v * .65 })
    })
    const d = path(out); d.addPath(path(inn.reverse())); g.fillStyle = BLACK; g.fill(d, 'evenodd')
    g.strokeStyle = BLACK; g.lineWidth = w * .3; g.stroke(path(pts)); return this
  }

  inside(free, draw) { const { g } = this; g.save(); if (!free && this.last) g.clip(this.last); draw(g); g.restore(); return this }

  // A brush stroke that starts and ends in a point. fine makes every stroke thinner, in a drawing that's been made smaller.
  // Strokes stay inside the last part unless they're free.
  ink(text, w = 5, { free = false, colour = BLACK, from = 0, to = 0 } = {}) {
    for (const one of text.split('|')) {
      const seed = this.seed + this.n++ * 3, pts = shaky(curve(this.points(one), false, 3), .9, seed), n = pts.length, a = [], b = []
      pts.forEach((p, i) => {
        const q = pts[Math.max(0, i - 1)], r = pts[Math.min(n - 1, i + 1)], l = Math.hypot(r.x - q.x, r.y - q.y) || 1, t = i / (n - 1)
        const v = w * (this.fine ?? 1) * .72 * Math.max(Math.min(1, t * 7) * (1 - t) ** .8, t < .5 ? from * .7 : 0, t > .5 ? to * .7 : 0) * (.85 + .3 * noise(p.x / 17 + seed, p.y / 17))
        a.push({ x: p.x - (r.y - q.y) / l * v, y: p.y + (r.x - q.x) / l * v }); b.push({ x: p.x + (r.y - q.y) / l * v, y: p.y - (r.x - q.x) / l * v })
      })
      this.inside(free, g => { g.fillStyle = colour; g.fill(path(a.concat(b.reverse()))) })
    }
    return this
  }

  // Solid black, or a flat patch of another colour.
  blot(text, { free = false, colour = BLACK, shaky: by = 1.6 } = {}) {
    for (const one of text.split('|')) this.inside(free, g => { g.fillStyle = colour; g.fill(path(shaky(curve(this.points(one), true, 3), by, this.seed + this.n++))) })
    return this
  }

  // A row of spikes along a line, such as fur, torn cloth, or a shadow that's been brushed out.
  spikes(text, { long = 26, way = [0, 1], every = 9, w = 6, free = false, colour = BLACK, vary = .6 } = {}) {
    const r = random(this.seed * 100 + this.n++), pts = curve(this.points(text), false, every), l = Math.hypot(...way)
    return this.inside(free, g => {
      g.fillStyle = colour
      for (const p of pts) {
        const s = long * (1 - vary * r()), ax = way[0] / l + (r() - .5) * .22, ay = way[1] / l + (r() - .5) * .22, x = p.x + (r() - .5) * every * .6, y = p.y + (r() - .5) * 3, v = w * (.5 + r() * .7)
        g.beginPath(); g.moveTo(x - ay * v * .5, y + ax * v * .5); g.quadraticCurveTo(x + ax * s * .5 + ay * 2, y + ay * s * .5, x + ax * s, y + ay * s); g.quadraticCurveTo(x + ax * s * .5, y + ay * s * .5 - ax, x + ay * v * .5, y - ax * v * .5); g.fill()
      }
    })
  }

  // Something bright enough to glow, such as eyes. In a person, it goes on after their black edge does.
  glow(x, y, r, colour, strength = 1) { const p = this.at({ x, y }); (this.glows ??= []).push([p.x, p.y, r, rgb(colour).join(), strength]); return this }
  shine(g, glows = this.glows ?? []) {
    g.save(); g.globalCompositeOperation = 'lighter'
    for (const [x, y, r, c, v] of glows) { const f = g.createRadialGradient(x, y, 0, x, y, r); f.addColorStop(0, `rgba(${c},${.6 * v})`); f.addColorStop(.35, `rgba(${c},${.2 * v})`); f.addColorStop(1, `rgba(${c},0)`); g.fillStyle = f; g.fillRect(x - r, y - r, r * 2, r * 2) }
    g.restore()
  }

  dot(x0, y0, r, colour) { const { g } = this, { x, y } = this.at({ x: x0, y: y0 }); g.fillStyle = colour; g.beginPath(); g.arc(x, y, r, 0, 7); g.fill(); return this }

  // Put another drawing in this one.
  add(other, x, y, scale = 1, flip = false) { const { g } = this; g.save(); g.translate(x, y); if (flip) g.scale(-1, 1); g.drawImage(other, 0, 0, other.width * scale / this.k, other.height * scale / this.k); g.restore(); return this }

  // Everything drawn so far, with a black edge so it stands clear of what's behind it.
  finish({ edge = this.line * .4, fall = .5 } = {}) {
    const out = edged(this.c, edge * this.k), g = out.getContext('2d')
    g.scale(this.k, this.k); darker(g, this.h, fall, [0, 0, this.w, this.h]); this.shine(g)
    return out
  }
}

// A drawing with black all round it.
function edged(c, by) {
  const out = canvas(c.width, c.height), g = out.getContext('2d'), s = canvas(c.width, c.height), q = s.getContext('2d')
  q.drawImage(c, 0, 0); q.globalCompositeOperation = 'source-in'; q.fillStyle = BLACK; q.fillRect(0, 0, c.width, c.height)
  if (by) for (let i = 0; i < 16; i++) { const a = i / 16 * Math.PI * 2; g.drawImage(s, Math.cos(a) * by, Math.sin(a) * by) }
  g.drawImage(c, 0, 0); return out
}
// The light's above them, so their legs are darker than their faces. high is from the top of the box to their feet.
function darker(g, high, by, box) {
  const f = g.createLinearGradient(0, high * .42, 0, high); f.addColorStop(0, 'rgba(11,9,12,0)'); f.addColorStop(1, `rgba(11,9,12,${by})`)
  g.globalCompositeOperation = 'source-atop'; g.fillStyle = f; g.fillRect(...box); g.globalCompositeOperation = 'source-over'
}

// Light falling on a finished drawing. Each lamp is [x, y, radius, colour]. dark is what's left without one.
function relight(c, dark, lamps) {
  const out = canvas(c.width, c.height), g = out.getContext('2d'), l = canvas(c.width, c.height), q = l.getContext('2d')
  q.fillStyle = dark; q.fillRect(0, 0, l.width, l.height); q.globalCompositeOperation = 'lighter'
  for (const [x, y, r, colour] of lamps) { const f = q.createRadialGradient(x, y, 0, x, y, r), v = rgb(colour).join(); f.addColorStop(0, `rgba(${v},1)`); f.addColorStop(.35, `rgba(${v},.62)`); f.addColorStop(.7, `rgba(${v},.18)`); f.addColorStop(1, `rgba(${v},0)`); q.fillStyle = f; q.fillRect(0, 0, l.width, l.height) }
  g.drawImage(c, 0, 0); g.globalCompositeOperation = 'multiply'; g.drawImage(l, 0, 0); g.globalCompositeOperation = 'destination-in'; g.drawImage(c, 0, 0)
  return out
}
