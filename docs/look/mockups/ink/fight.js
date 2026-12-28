// A fight. The brightest things are the people and what's about to hurt you. The rest sinks back.
const RANK = [0, 700, 915, 1130, 1345, 1560, 1770], GROUND = 668
// The top of an enemy's plan. It comes down a step each turn, as it does in the game.
const DROP = [0, 214, 164, 128, 100]
// Ways to show which turn an attack lands on, and how much every turn adds up to.
//   across: a line for each turn, all the way over, as in the game now. People are smaller, to make room.
//   column: only the red line goes across. The other turns are marks over your head, with their totals.
//   row: no lines. This turn and the next ones are side by side over your head.
const LINES = {
  across: { tall: 296, at: [0, 300, 240, 186, 136] },
  column: { tall: 344, at: [0, 236, 182, 136, 94] },
  row: { tall: 356, at: DROP },
}
// aim is a card you're holding over someone: { card, at, deal }. It shows what would happen if you let go.
function fight({ foes, you, threat, cards, aim, lines, tall = LINES[lines]?.tall ?? 356, mood = '#8d6a3a' }) {
  const rung = LINES[lines]?.at ?? DROP, sums = [0, you.lose, 0, 0, 0]; for (const { plan } of foes) if (plan.in > 1) sums[plan.in] += plan.n
  const target = aim && foes.find(f => f.at === aim.at), dies = aim && aim.deal >= target.health, breaks = aim && !dies && aim.deal >= target.plan.breaks
  const then = [...sums]; if (dies || breaks) then[target.plan.in] -= target.plan.n
  const from = aim ? 960 + (aim.card - (cards.length - 1) / 2) * 216 : 0, way = aim && from > RANK[aim.at] ? -1 : 1 // which side the arrow comes from
  const loses = then[1], cost = aim ? cards[aim.card][2] : 0
  const all = canvas(W, H), g = all.getContext('2d')
  vault(g, { feet: GROUND, mood })
  if (lines === 'across' || lines === 'column') {
    const [, now, ...later] = rung, fade = g.createLinearGradient(170, 0, 1890, 0); for (const [s, a] of [[0, .9], [.8, .8], [1, 0]]) fade.addColorStop(s, `rgba(190,46,30,${a})`)
    g.fillStyle = fade; g.fillRect(170, now - 2, 1720, 4)
    later.forEach((y, i) => {
      if (lines === 'across') { g.fillStyle = 'rgba(230,217,184,.2)'; for (let x = 180; x < 1880; x += 12) g.fillRect(x, y - 1, 4, 2) } else { g.fillStyle = 'rgba(230,217,184,.28)'; g.fillRect(230, y + 22, 200, 2) }
      for (let n = 0; n <= i; n++) gem(g, (lines === 'across' ? 150 : 218) - n * 20, y, 9, '#8cc6c6')
    })
    for (const f of foes) { g.fillStyle = 'rgba(230,217,184,.26)'; const top = Math.abs(RANK[f.at] - 960) < 390 ? 74 : 0; g.fillRect(RANK[f.at] - 1, top, 2, Math.max(0, rung[f.plan.in] - 24 - top)) }
  }
  const hang = new Drawing(W, H, { k: 1, line: 6, light: [0, -1] }); lantern(hang, 510, 250, .84); g.drawImage(hang.c, 0, 0); hang.shine(g)

  if (aim) { g.save(); g.globalCompositeOperation = 'lighter'; wash(g, RANK[aim.at], 500, 230, [[0, 'rgba(224,162,54,.42)'], [.5, 'rgba(190,120,50,.16)'], [1, 'rgba(0,0,0,0)']]); g.restore() }
  person(g, 'marta', 330, GROUND + 4, tall)
  for (const f of [...foes].reverse()) person(g, f.id, RANK[f.at] + (f.dx ?? 0), GROUND + 4, f.tall ?? tall, { tint: aim ? f !== target ? '#8f8a8c' : dies ? '#a05a50' : '#ffffff' : f.at > 4 ? '#c9c2c4' : '#ffffff' })
  poly(g, [[0, 728], [240, 736], [620, 726], [980, 738], [1400, 727], [W, 736], [W, H], [0, H]], '#0b090c')

  let words = ''
  const at = (x, y, size, inside, cls = '', more = '') => { words += `<div class="at ${cls}" style="left:${x}px;top:${y}px;font-size:${size}px;${more}">${inside}</div>` }
  const bar = (x, y, w, now, max, lose, colour) => { g.fillStyle = '#0b090c'; g.fillRect(x - w / 2 - 4, y - 4, w + 8, 22); g.fillStyle = '#1b1412'; g.fillRect(x - w / 2, y, w, 14); g.fillStyle = colour; g.fillRect(x - w / 2, y, w * now / max, 14); g.fillStyle = 'rgba(0,0,0,.3)'; g.fillRect(x - w / 2, y + 8, w * now / max, 6); if (lose) { g.fillStyle = '#f0e4c4'; g.fillRect(x - w / 2 + w * (now - lose) / max, y, w * lose / max, 14) } }
  // Someone's health, with the number on it, and a dot on the floor for their rank.
  const health = (x, w, now, max, lose, colour, side = 1) => {
    const y = 688, in_ = n => (w - 8) * Math.max(0, n) / max
    g.fillStyle = '#0b090c'; g.fillRect(x - w / 2, y, w, 30); g.fillStyle = '#2a1c19'; g.fillRect(x - w / 2 + 4, y + 4, w - 8, 22); g.fillStyle = colour; g.fillRect(x - w / 2 + 4, y + 4, in_(now), 22); g.fillStyle = 'rgba(0,0,0,.25)'; g.fillRect(x - w / 2 + 4, y + 16, in_(now), 10)
    lose = Math.min(lose, now); if (lose) { g.fillStyle = '#f0e4c4'; g.fillRect(x - w / 2 + 4 + in_(now - lose), y + 4, in_(lose), 22); g.fillStyle = '#b32a1b'; for (let s = 6; s < in_(lose) - 2; s += 12) poly(g, [[x - w / 2 + 4 + in_(now - lose) + s, y + 4], [x - w / 2 + 8 + in_(now - lose) + s, y + 4], [x - w / 2 + 4 + in_(now - lose) + s - 5, y + 26], [x - w / 2 + in_(now - lose) + s - 5, y + 26]], '#c9553f') }
    at(x, y + 15, 28, now, 't carved'); if (lose) at(x + side * (w / 2 + 32), y + 15, 30, `−${lose}`, 't carved', 'color:#ff7a62')
  }
  const wide = n => n > 9 ? 80 : 66, flag = (x, y, w, fill = '#b32a1b') => { poly(g, [[x - w, y - 38], [x + w, y - 38], [x + w, y + 26], [x, y + 52], [x - w, y + 26]], '#0b090c'); poly(g, [[x - w + 6, y - 32], [x + w - 6, y - 32], [x + w - 6, y + 22], [x, y + 44], [x - w + 6, y + 22]], fill) }
  if (lines) {
    const row = lines === 'row', x = row ? 190 : 330, y = row ? 232 : rung[1]
    if (row) { g.fillStyle = 'rgba(11,9,12,.8)'; g.fillRect(190, y - 32, 252, 58) }
    flag(x, y, wide(loses), loses ? '#b32a1b' : '#37332f'); at(x, y, 54, `<span class="t">${loses}</span>${sign('knife', '')}`, '', loses ? 'color:#fff3d8;--cut:#b32a1b' : 'color:#a89e86;--cut:#37332f')
    if (loses !== you.lose) at(x - 100, y, 34, you.lose, 't was')
    if (!row) at(lines === 'across' ? 146 : 190, y, 30, sign('endturn', 'hurt'))
    for (let i = 2; i < 5; i++) {
      const cx = row ? 300 + (i - 2) * 56 : 330, cy = row ? y - 6 : rung[i]
      if (then[i] !== sums[i]) at(cx - 82, cy, 28, sums[i], 't was')
      if (then[i]) at(cx, cy, row ? 32 : 34, `<span class="t">${then[i]}</span>${row ? '' : sign('knife', '')}`, '', 'color:#e58a76'); else if (row) at(cx, cy, 32, '–', 'dim')
      if (row) for (let n = 0; n < i - 1; n++) gem(g, cx + (n - (i - 2) / 2) * 14, y + 18, 7, '#8cc6c6')
    }
  }
  for (const f of foes) {
    const x = RANK[f.at], p = f.plan, now = p.in === 1, top = f.top ?? rung[p.in]
    const stopped = f === target && (dies || breaks); g.globalAlpha = stopped ? .3 : 1
    if (now) flag(x, top, wide(p.n))
    g.globalAlpha = 1
    at(x, top, now ? 54 : 40, `<span class="t">${p.n}</span>${sign(p.sign, '')}`, stopped ? 'gone' : '', now ? 'color:#fff3d8;--cut:#b32a1b' : 'color:#d8cba8')
    if (p.also) at(x, top + (now ? 66 : lines === 'row' ? 64 : 34), 28, p.also.map(([id, tone]) => sign(id, tone)).join(''), '', now ? 'background:#0b090c;padding:3px 8px' : '')
    if (!now && lines !== 'across' && lines !== 'column') { for (let i = 0; i < p.in - 1; i++) gem(g, x + (i - (p.in - 2) / 2) * 24, top + 38, 10, '#8cc6c6') }
    if (aim && p.breaks && !stopped) at(x, top - (now ? 60 : 42), 27, `${sign('snap')}<span class="t">${f === target ? `${aim.deal}/${p.breaks}` : p.breaks}</span>`, f === target ? 'chip now' : 'chip')
    if (breaks && f === target) at(x, top, 84, sign('snap'), 'edged')
    if (dies && f === target) at(x, 492, 100, sign('skull', 'hurt'), 'edged')
    if (lines) health(x, f.bar ?? 138, f.health, f.max, f === target ? aim.deal : 0, '#d2402c', way)
    else { bar(x, 700, f.bar ?? 124, f.health, f.max, 0, '#d2402c'); at(x, 736, 28, f.health, 't') }
  }
  if (lines) {
    health(330, 236, you.health, you.max, loses, '#6f9148')
    const reach = aim ? cards[aim.card][5] : 0
    for (let i = 1; i < 7; i++) {
      const x = RANK[i], ring = (r, c) => { g.fillStyle = c; g.beginPath(); g.ellipse(x, 734, r, r * .8, 0, 0, 7); g.fill() }
      if (target?.at === i) { ring(17, '#f0e4c4'); ring(14, '#0b090c') }
      ring(11, '#0b090c'); ring(8, i <= reach ? '#c5a0ff' : '#57524a'); if (i > reach) ring(5, '#0b090c')
    }
  } else bar(330, 700, 220, you.health, you.max, you.lose, '#6f9148'); if (!lines) at(330, 736, 30, `<span>${you.health}</span>${you.lose ? `<span class="hurt" style="margin-left:12px">−${you.lose}</span>` : ''}`, 't')

  // you
  frame(g, 34, 778, 372, 272)
  const face = canvas(232, 232), q = face.getContext('2d'); q.fillStyle = '#2a1512'; q.fillRect(0, 0, 232, 232); const m = WHO.marta({ k: 1.5 }).finish({ fall: 0 }); q.drawImage(m, -690, -582); g.drawImage(face, 54, 798, 116, 116); g.strokeStyle = '#8b7d60'; g.lineWidth = 3; g.strokeRect(54, 798, 116, 116)
  words += `<div class="abs t" style="left:190px;top:804px;font-size:36px">Marta</div><div class="abs dim" style="left:190px;top:850px;font-size:22px">Pugilist</div><div class="abs" style="left:190px;top:884px;font-size:22px">Exertion <span class="t breath" style="font-size:26px">${you.used}</span>${cost ? `<span class="t" style="font-size:26px;color:#f6e6b4"> +${cost}</span>` : ''}<span class="dim">/10</span></div>`
  for (let i = 0; i < 10; i++) gem(g, 71 + i * 33.200, 942, 17, i < you.used ? '#e0a236' : i < you.used + cost ? '#f6e6b4' : i === 9 ? '#7c1e14' : '#3a3632', i === 9 ? '#b32a1b' : '#6d6656')
  you.worn.forEach((id, i) => { g.strokeStyle = id ? '#8b7d60' : '#3a3632'; g.lineWidth = 2; g.strokeRect(54 + i * 70, 974, 58, 58); if (id) at(83 + i * 70, 1003, 40, sign(id), '', 'color:#cbbd98') })
  g.fillStyle = '#e0a236'; g.fillRect(328, 974, 58, 58); at(357, 1003, 42, sign('breath'), '', 'color:#0b090c;--cut:#e0a236')

  // end your turn
  const red = g.createLinearGradient(1560, 0, 1890, 0); red.addColorStop(0, 'rgba(140,30,20,0)'); red.addColorStop(.5, 'rgba(140,30,20,.6)'); red.addColorStop(1, 'rgba(140,30,20,0)'); g.fillStyle = red; g.fillRect(1560, 886, 330, 92)
  for (const y of [886, 978]) { poly(g, [[1560, y], [1725, y - 3], [1890, y], [1725, y + 3]], '#d43f2c'); gem(g, 1725, y, 11, '#d43f2c') }
  at(1725, 932, 44, 'End turn', 't', 'color:#fff3d8'); if (loses) at(1725, 1014, 30, `<span class="t">−${loses}</span>${sign('heart', 'hurt')}`, 'hurt'); else if (you.lose) at(1725, 1014, 30, `<span class="t">0</span>${sign('heart', '')}`, 'dim')
  at(1660, 836, 28, `${sign('draw')}<span class="t">6</span>`, 'dim'); at(1790, 836, 28, `${sign('drop')}<span class="t">4</span>`, 'dim')

  // the Keeper's eye, and how close he is
  const open = threat / 100, X = 960, Y = 50
  g.fillStyle = '#4a463e'; g.fillRect(X - 330, Y - 2, 660, 4); g.fillStyle = '#c274e6'; g.fillRect(X - 330, Y - 3, 660 * open, 6); for (const t of [-1, 1]) gem(g, X + t * 330, Y, 9, '#8b7d60')
  for (let i = 0; i < 16; i++) { const a = i / 16 * 6.283, l = i % 2 ? 50 : 60; poly(g, [[X + Math.cos(a - .1) * 38, Y + Math.sin(a - .1) * 38], [X + Math.cos(a) * l, Y + Math.sin(a) * l], [X + Math.cos(a + .1) * 38, Y + Math.sin(a + .1) * 38]], '#8b7d60') }
  g.fillStyle = '#8b7d60'; g.beginPath(); g.arc(X, Y, 43, 0, 7); g.fill(); g.fillStyle = '#0b090c'; g.beginPath(); g.arc(X, Y, 38, 0, 7); g.fill()
  const o = 4 + 17 * open; poly(g, [[X - 33, Y], [X - 14, Y - o], [X + 12, Y - o], [X + 33, Y], [X + 13, Y + o * .8], [X - 12, Y + o * .8]], '#e6d9b8'); g.fillStyle = '#9a3fc4'; g.beginPath(); g.ellipse(X, Y - o * .1, 11, Math.min(13, o * .92), 0, 0, 7); g.fill(); poly(g, [[X, Y - o], [X + 4, Y], [X, Y + o * .8], [X - 4, Y]], '#0b090c')
  at(1330, Y, 32, `${threat}`, 't threat')
  at(86, 48, 30, `${sign('stairs')}<span class="t" style="margin-left:6px">1/2</span>`, 'dim'); at(1782, 48, 30, `${sign('card')}<span class="t" style="margin-left:4px">17</span>`, 'dim'); at(1868, 48, 34, `<svg class="i" viewBox="0 0 64 64">${ink('M6 12H58V20H6ZM6 28H58V36H6ZM6 44H58V52H6Z')}</svg>`, 'dim')
  if (aim) {
    // from the card, up and over to them
    const x = RANK[aim.at] - way * 74, y = 548, over = Math.abs(from - x) < 80 ? x - way * 90 : from
    const pts = Array.from({ length: 40 }, (_, i) => { const t = i / 39, m = 1 - t; return [m * m * from + 2 * m * t * over + t * t * x, m * m * 776 + 2 * m * t * y + t * t * y] })
    const stroke = (w, c, head) => {
      const a = [], b = []; pts.forEach(([u, v], i) => { const [p, q] = pts[Math.max(0, i - 1)], [r, s] = pts[Math.min(39, i + 1)], l = Math.hypot(r - p, s - q) || 1, k = w + i / 39 * 5; a.push([u - (s - q) / l * k, v + (r - p) / l * k]); b.unshift([u + (s - q) / l * k, v - (r - p) / l * k]) })
      poly(g, [...a, ...b], c); poly(g, [[x - way * head * .3, y - head], [x + way * head * 1.25, y], [x - way * head * .3, y + head], [x, y]], c)
    }
    stroke(9, '#0b090c', 38); stroke(4, '#e0a236', 26)
  }
  show([all], words + hand(cards, aim?.card))
}
