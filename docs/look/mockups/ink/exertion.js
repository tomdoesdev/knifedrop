// Four ways to show exertion. Each is painted over a picture of the real game, in exertion/, and the numbers are
// what the rules gave for that fight.
const BAR = 10
const WHEN = {
  rest: { used: 6, max: 10, next: 9, says: 'Your turn', more: '6 used, so 4 left' },
  safe: { used: 6, max: 10, cost: 3, next: 5, says: 'Aiming a card you can afford', more: 'Hammer Fist costs 3' },
  over: { used: 6, max: 10, cost: 4, next: 5, locks: 3, says: 'Aiming a card that’s too much', more: 'Haymaker costs all 4 you have left' },
  locked: { used: 3, max: 8, next: 10, says: 'The turn after you overexert', more: '2 are locked until next turn' },
}
const at = (x, y, size, html, cls = '', style = '') => `<div class="l ${cls}" style="left:${x}px;top:${y}px;font-size:${size}px;${style}">${html}</div>`
const big = (x, y, size, html, cls = '') => at(x, y, size, html, cls, 'font-family:Title')
const load = src => new Promise((done, no) => { const i = new Image(); i.onload = () => done(i); i.onerror = no; i.src = src })
const box = (g, x, y, w, h, c) => { g.fillStyle = c; g.fillRect(x, y, w, h) }
const AMBER = '#e0a236', DEEP = '#8a5a17', PALE = '#ffe2a0', RED = '#d23a26', BLOOD = '#8c2317', IRON = '#5b554b', NIGHT = '#0b090c', EMPTY = '#1d1a1c'

// What's left, before and after the card you're holding.
const sums = s => ({ ...s, left: s.max - s.used, then: s.max - s.used - (s.cost ?? 0), over: s.locks > 0, locked: BAR - s.max })
const nextTurn = s => s.over ? `Next turn <b class="bone">5</b> left, 2 locked` : `Next turn <b class="bone">${s.next}</b> left`
const OVER = `${sign('twice', 'cream')}Twice<span style="width:.2em"></span>${sign('endturn', 'cream')}Ends turn<span style="width:.2em"></span>${sign('lock', 'cream')}3`

// The one big number, or what it is now and what it would be. The words stay on its line.
const leftNow = (x, y, size, s) => {
  const n = s.cost ? `<span class="fog">${s.left}</span><span class="fog" style="font-size:.5em">▸</span><span class="${s.over ? 'red' : 'amber'}">${s.then}</span>` : `<span class="amber">${s.left}</span>`
  return big(x, y, size, `${n}<span class="${s.over ? 'red' : 'bone'}" style="font:${size * .36}px Words;align-self:flex-end;margin-bottom:.45em;margin-left:-.2em">left</span>`)
}
const title = (x, y, size, s) => big(x, y, s.over ? size * .92 : size, s.over ? 'You overexert' : 'Marta', s.over ? 'red' : 'bone')

// A torn strip of red for what overexerting does.
const warning = (g, x, y, w, h) => { const r = random(9), p = [[x, y]]; for (let i = 1; i < 14; i++) p.push([x + w * i / 14, y - r() * 4]); p.push([x + w, y], [x + w + 5, y + h / 2], [x + w, y + h]); for (let i = 13; i > 0; i--) p.push([x + w * i / 14, y + h + r() * 4]); p.push([x, y + h], [x - 5, y + h / 2]); poly(g, p, BLOOD) }
const face = (g, x, y, size) => { box(g, x - 3, y - 3, size + 6, size + 6, IRON); g.drawImage(facePicture('marta', size * 2), x, y, size, size) }
// Your items, moved along or made smaller, from the picture of the game.
const items = (g, img, x, y = 966) => { for (const [i, from] of [54, 126, 318].entries()) g.drawImage(img, from - 1, 965, 70, 70, x + i * 76, y, 70, 70) }

const IDEAS = {
  // 1. Only numbers. What's left is the biggest thing in the panel.
  numbers(g, img, s) {
    box(g, 44, 800, 352, 162, NIGHT); face(g, 54, 810, 100)
    if (s.over) warning(g, 54, 926, 332, 34)
    return title(174, 824, 30, s) + leftNow(174, 878, 74, s)
      + (s.over ? at(220, 943, 23, OVER, 'c cream') : at(54, 940, 23, nextTurn(s), 'fog') + at(386, 940, 23, s.locked ? `${sign('lock', '')}<b class="bone">${s.locked}</b> locked` : `<b class="bone">${s.used + (s.cost ?? 0)}</b> used`, 'r fog'))
  },

  // 2. One solid bar, and a wall at the end of it. A step is a line, not a shape of its own.
  bar(g, img, s) {
    box(g, 44, 800, 352, 162, NIGHT); face(g, 54, 810, 68)
    const x = 56, y = 892, w = 328, h = 48, step = w / BAR, wall = x + s.max * step, used = s.used * step, card = Math.min(s.cost ?? 0, s.left) * step
    box(g, x - 4, y - 4, w + 8, h + 8, IRON); box(g, x - 1, y - 1, w + 2, h + 2, NIGHT); box(g, x, y, w, h, EMPTY)
    box(g, x, y, used, h, DEEP); box(g, x, y, used, h * .38, '#a8701f')
    if (card) { box(g, x + used, y, card, h, s.over ? RED : AMBER); box(g, x + used, y, card, h * .3, s.over ? '#ee6a50' : PALE); box(g, x + used - 1.5, y, 3, h, NIGHT) }
    for (let i = 1; i < BAR; i++) box(g, x + i * step - .75, y + h - 9, 1.5, 9, 'rgba(230,217,184,.34)')
    if (s.locked) { for (let i = 0; i < s.locked; i++) { const a = wall + i * step; box(g, a + 2, y, step - 3, h, '#34302f'); for (const b of [y + 7, y + h - 7]) { g.fillStyle = '#77705f'; g.beginPath(); g.arc(a + step / 2, b, 3, 0, 7); g.fill() } } }
    // The wall, with teeth on the side you'd run into.
    const teeth = [[wall + 5, y - 9], [wall - 4, y - 9]]; for (let i = 0; i < 5; i++) teeth.push([wall - 4, y - 4 + i * 11.2], [wall - 13, y + 1.600 + i * 11.2]); teeth.push([wall - 4, y + h + 9], [wall + 5, y + h + 9]); poly(g, teeth, NIGHT); poly(g, teeth.map(([a, b]) => [a + 1.5, b]), RED)
    if (s.over) { burst(g, wall - 6, y + h / 2, 27, 5) }
    const back = x + (s.over ? 3 : s.max === 8 ? 0 : 10 - s.next) * step
    if (!s.over) poly(g, [[back, y + h + 6], [back + 8, y + h + 18], [back - 8, y + h + 18]], '#e6d9b8')
    const middle = (a, b) => x + (a + b) / 2 * step, end = s.max - .4
    return title(140, 826, 30, s)
      + (s.over ? at(140, 862, 19, OVER, 'cream') : at(140, 860, 22, s.locked ? `${s.locked} locked until next turn` : s.cost ? `<b class="amber">${s.then}</b> left after this` : 'Exertion', 'fog'))
      + big(middle(0, s.used), y + h / 2 + 1, 26, `${s.used} used`.replace(/ used/, s.used > 4 ? ' used' : ''), 'c cream')
      + (s.cost ? big(middle(s.used, s.used + s.cost) - (s.over ? 16 : 0), y + h / 2 + 1, 30, `+${s.cost}`, s.over ? 'c cream' : 'c ink') : '')
      + (s.cost ? '' : big(middle(s.used, end), y + h / 2 + 1, 30, s.left > 3 ? `${s.left} left` : s.left, 'c bone'))
      + (s.over ? at(56, 953, 18, 'next turn: 5 left, 2 locked', 'fog') : at(Math.max(back + 14, 70), 953, 18, 'next turn', 'fog'))
  },

  // 3. Oil in a lamp. It burns down as you work, and it's topped up between turns. Run dry, and you're in the dark.
  lamp(g, img, s) {
    box(g, 44, 800, 352, 244, NIGHT); items(g, img, 158)
    const x = 58, w = 76, top = 842, h = 188, step = h / BAR, level = n => top + h - n * step, lit = !s.over
    if (lit) { const f = g.createRadialGradient(x + w / 2, 794, 4, x + w / 2, 794, 120); f.addColorStop(0, 'rgba(255,190,90,.5)'); f.addColorStop(1, 'rgba(255,170,70,0)'); g.fillStyle = f; g.fillRect(x - 100, 670, 280, 250) }
    box(g, x - 6, top - 6, w + 12, h + 12, NIGHT); box(g, x - 4, top - 4, w + 8, h + 8, IRON); box(g, x, top, w, h, '#17141a')
    const oil = (n, from, c, light) => { if (n <= from) return; const a = level(n), p = [[x, level(from)], [x, a]]; for (let i = 1; i <= 8; i++) p.push([x + w * i / 8, a + (from || n > 0 ? Math.sin(i * 1.7) * 1.6 : 0)]); p.push([x + w, level(from)]); poly(g, p, c); g.save(); g.globalAlpha = .5; box(g, x + 9, a + 5, 8, Math.max(0, level(from) - a - 9), light); g.restore() }
    oil(s.then, 0, '#c98419', PALE)
    if (s.cost) { oil(s.left, s.then, s.over ? BLOOD : '#5d3f16', s.over ? '#ff8a73' : AMBER); g.save(); g.beginPath(); g.rect(x, level(s.left), w, s.cost * step); g.clip(); g.strokeStyle = s.over ? '#ff8a73' : PALE; g.lineWidth = 4; for (let i = -8; i < 14; i++) { g.beginPath(); g.moveTo(x + i * 14, level(s.left) + 90); g.lineTo(x + i * 14 + 90, level(s.left)); g.stroke() } g.restore() }
    for (let i = 1; i < BAR; i++) box(g, x + w - (i === 5 ? 24 : 13), level(i) - 1, i === 5 ? 24 : 13, 2, 'rgba(230,217,184,.5)')
    if (s.locked) { box(g, x - 9, top - 4, w + 18, s.locked * step + 4, NIGHT); box(g, x - 7, top - 2, w + 14, s.locked * step, '#4a4540'); box(g, x - 7, top - 2, w + 14, 5, '#77705f'); for (const a of [x + 1, x + w - 1]) { g.fillStyle = '#0b090c'; g.beginPath(); g.arc(a, top + s.locked * step / 2, 3.500, 0, 7); g.fill() } }
    // The burner, and the flame. It stands up out of the panel, over the edge.
    poly(g, [[x - 8, top - 4], [x + 6, top - 20], [x + w - 6, top - 20], [x + w + 8, top - 4]], NIGHT); poly(g, [[x - 2, top - 6], [x + 9, top - 18], [x + w - 9, top - 18], [x + w + 2, top - 6]], IRON); box(g, x + w / 2 - 11, top - 32, 22, 14, NIGHT); box(g, x + w / 2 - 8, top - 30, 16, 12, '#77705f')
    const c = x + w / 2, k = lit ? .62 + .5 * s.then / 10 : 0, fl = (z, col) => { g.fillStyle = col; g.beginPath(); g.moveTo(c, top - 30); g.bezierCurveTo(c - 26 * z, top - 40, c - 19 * z, top - 62 * z - 10, c + 3 * z, top - 92 * z - 6); g.bezierCurveTo(c + 5 * z, top - 66 * z - 8, c + 27 * z, top - 48 * z - 6, c, top - 30); g.fill() }
    if (lit) { fl(k * 1.16, NIGHT); fl(k, '#e07a1e'); fl(k * .68, '#ffc65a'); fl(k * .36, '#fff3d0') } else { g.strokeStyle = '#8f8875'; g.lineWidth = 5; g.lineCap = 'round'; g.beginPath(); g.moveTo(c, top - 36); g.bezierCurveTo(c - 22, top - 58, c + 20, top - 72, c - 2, top - 96); g.stroke() }
    if (!s.over) { const y = level(Math.min(s.next, 10)); poly(g, [[x + w + 6, y], [x + w + 18, y - 7], [x + w + 18, y + 7]], '#e6d9b8') }
    if (s.over) warning(g, 156, 926, 232, 32)
    return title(168, 824, 28, s) + leftNow(168, 876, 64, s)
      + (s.over ? at(272, 942, 17.5, OVER, 'c cream') : at(168, 938, 21, nextTurn(s), 'fog')) + (s.locked ? at(386, 888, 21, `${sign('lock', '')}${s.locked} locked`, 'r fog') : s.cost ? '' : at(386, 888, 21, `<b class="bone">${s.used}</b> used`, 'r fog'))
  },

  // 4. Your own picture. The colour drains out of it from the bottom as you tire.
  face(g, img, s) {
    box(g, 44, 800, 352, 162, NIGHT)
    const x = 54, y = 808, z = 150, step = z / BAR, pic = facePicture('marta', z * 2), level = n => y + z - n * step
    box(g, x - 3, y - 3, z + 6, z + 6, IRON); g.drawImage(pic, x, y, z, z)
    const tide = (n, how) => { const r = random(4), p = [[x, y + z], [x, level(n)]]; for (let i = 1; i < 11; i++) p.push([x + z * i / 11, level(n) + (n >= BAR ? 0 : (i % 2 ? -5 : 5) * (.5 + r()))]); p.push([x + z, level(n)], [x + z, y + z]); g.save(); g.beginPath(); p.forEach(([a, b], i) => i ? g.lineTo(a, b) : g.moveTo(a, b)); g.clip(); how(); g.restore(); return p.slice(1, -1) }
    const edge = (p, c) => { g.strokeStyle = c; g.lineWidth = 4; g.lineJoin = 'miter'; g.beginPath(); p.forEach(([a, b], i) => i ? g.lineTo(a, b) : g.moveTo(a, b)); g.stroke() }
    const drained = tint => () => { g.filter = 'grayscale(1) brightness(.8) contrast(.85)'; g.drawImage(pic, x, y, z, z); g.filter = 'none'; g.globalAlpha = .56; box(g, x, y, z, z, tint); g.globalAlpha = 1 }
    if (s.cost) edge(tide(s.used + s.cost, drained(s.over ? '#b3200f' : '#b06f10')), s.over ? '#ff8a73' : PALE)
    edge(tide(s.used, drained('#17131f')), AMBER)
    if (s.locked) for (let i = 0; i < s.locked; i++) { const b = y + i * step; box(g, x, b, z, step, NIGHT); box(g, x, b + 2, z, step - 3, '#4a4540'); for (const a of [x + 8, x + z - 8]) { g.fillStyle = NIGHT; g.beginPath(); g.arc(a, b + step / 2, 3, 0, 7); g.fill() } }
    for (let i = 1; i < BAR; i++) box(g, x + z - (i === 5 ? 16 : 9), level(i) - 1, i === 5 ? 16 : 9, 2, 'rgba(230,217,184,.6)')
    if (s.over) warning(g, 220, 926, 166, 32)
    return title(218, 824, 27, s) + leftNow(218, 876, 62, s)
      + (s.over ? at(303, 942, 20, `${sign('twice', 'cream')}${sign('endturn', 'cream')}${sign('lock', 'cream')}3`, 'c cream') : at(222, 938, 20, s.locked ? `${sign('lock', '')}${s.locked} locked` : nextTurn(s), 'fog'))
  },
}

async function screen_(idea, when) {
  await Promise.all([document.fonts.load('30px Title'), document.fonts.load('30px Words')])
  const img = await load(`exertion/${when}.jpg`), c = canvas(3840, 2160), g = c.getContext('2d'), el = document.createElement('div')
  g.scale(2, 2); g.drawImage(img, 0, 0, 1920, 1080)
  const html = idea === 'now' ? '' : IDEAS[idea](g, img, sums(WHEN[when])); el.className = 'game'; el.append(c); el.insertAdjacentHTML('beforeend', html); return el
}

// One whole screen, with every moment under it.
async function sheet(idea) {
  document.body.append(await screen_(idea, 'safe'))
  for (const [i, when] of Object.keys(WHEN).entries()) {
    const k = 1.06, w = 430, h = 330, clip = document.createElement('div'), s = await screen_(idea, when)
    clip.className = 'clip'; clip.style = `left:${8 + i * 478}px;top:1180px;width:${w * k}px;height:${h * k}px`; s.style.transform = `scale(${k}) translate(${-10}px, ${-745}px)`; clip.append(s)
    document.body.append(clip); document.body.insertAdjacentHTML('beforeend', `<div class="cap" style="left:${10 + i * 478}px;top:1104px">${WHEN[when].says}<small>${WHEN[when].more}</small></div>`)
  }
}

// Every idea in every moment, with the diamonds it would take the place of at the top.
async function compare() {
  const rows = { now: ['Now', 'Diamonds'], numbers: ['1. Numbers', 'What’s left'], bar: ['2. Bar', 'Don’t hit the wall'], lamp: ['3. Lamp', 'Don’t run dry'], face: ['4. Face', 'You drain'] }
  for (const [i, when] of Object.keys(WHEN).entries()) document.body.insertAdjacentHTML('beforeend', `<div class="cap" style="left:${246 + i * 418}px;top:22px;font-size:24px">${WHEN[when].says}<small style="font-size:19px">${WHEN[when].more}</small></div>`)
  for (const [j, [idea, [name, why]]] of Object.entries(rows).entries()) {
    const top = 100 + j * 316
    document.body.insertAdjacentHTML('beforeend', `<div class="cap" style="left:24px;top:${top + 110}px;font-size:32px">${name}<small>${why}</small></div>`)
    for (const [i, when] of Object.keys(WHEN).entries()) {
      const k = .95, clip = document.createElement('div'), s = await screen_(idea, when)
      clip.className = 'clip'; clip.style = `left:${244 + i * 418}px;top:${top}px;width:408px;height:304px`; s.style.transform = `scale(${k}) translate(-5px, -752px)`; clip.append(s); document.body.append(clip)
    }
  }
}
