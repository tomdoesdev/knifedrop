// Puts a room, people, words and cards together. Words and symbols stay separate from the drawings,
// as they do in the game.
const W = 1920, H = 1080
const tones = { knife: 'hurt', bow: 'hurt', shield: 'guard', snap: 'breath' }
const sign = (id, tone = tones[id] ?? '') => `<svg class="i ${tone}" viewBox="0 0 64 64">${ICONS[id]}</svg>`
function fit() { const k = Math.min(innerWidth / W, innerHeight / H), g = document.getElementById('game'); g.style.transform = `translate(${(innerWidth - W * k) / 2}px, ${(innerHeight - H * k) / 2}px) scale(${k})` }
const show = (canvases, html) => { const g = document.getElementById('game'); g.innerHTML = ''; for (const c of canvases) g.append(c); g.insertAdjacentHTML('beforeend', html); document.querySelectorAll('.card').forEach(c => c.prepend(cardFrame(c.dataset.kind, c.dataset.art))); addEventListener('resize', fit); fit() }

// Someone, standing with their feet at x and y. tall is the height of a grown-up in dots.
// tint is the colour of the light that reaches them.
function person(g, id, x, y, tall, { tint = '#ffffff', middle = 500, fall, edge } = {}) {
  const k = tall / 860, c = WHO[id]({ k: k * 2 }).finish({ fall, edge }), done = relight(c, tint, [])
  g.fillStyle = 'rgba(8,6,9,.72)'; g.beginPath(); g.ellipse(x + 8, y + 2, tall * .3, tall * .035, 0, 0, 7); g.fill()
  g.drawImage(done, x - middle * k, y - (960 + 220) * k, done.width / 2, done.height / 2)
}
// Two thin lines round a black panel, with thorns along the top.
function frame(g, x, y, w, h, { thorns = true, fill = '#0b090c', line = '#5b554b' } = {}) {
  g.fillStyle = fill; g.fillRect(x, y, w, h); g.strokeStyle = line; g.lineWidth = 3; g.strokeRect(x, y, w, h); g.strokeStyle = '#322f2b'; g.lineWidth = 2; g.strokeRect(x + 8, y + 8, w - 16, h - 16)
  for (const [a, b] of [[x, y], [x + w, y], [x, y + h], [x + w, y + h]]) { poly(g, [[a, b - 11], [a + 11, b], [a, b + 11], [a - 11, b]], line); poly(g, [[a, b - 5], [a + 5, b], [a, b + 5], [a - 5, b]], '#0b090c') }
  if (thorns) for (let i = 1, n = Math.round(w / 74); i < n; i++) { const a = x + w * i / n, t = i % 2 ? 15 : 8; poly(g, [[a - 6, y], [a + (i % 3 - 1) * 3, y - t], [a + 6, y]], line) }
}
const gem = (g, x, y, r, colour, edge = '#0b090c') => { poly(g, [[x, y - r], [x + r, y], [x, y + r], [x - r, y]], edge); r -= 4; poly(g, [[x, y - r], [x + r, y], [x, y + r], [x - r, y]], colour); poly(g, [[x, y + r], [x + r, y], [x, y]], 'rgba(0,0,0,.34)'); poly(g, [[x, y + r], [x - r, y], [x, y]], 'rgba(0,0,0,.16)') }

// Card frames. The outline still says what kind of card it is: a point on top to attack, a point below to defend.
const KIND = { attack: { hue: '#8c2317', deep: '#3a100c', top: 16, low: 0 }, defend: { hue: '#285a84', deep: '#10263a', top: 0, low: 24 } }
function cardFrame(kind, art) {
  const { hue, deep, top, low } = KIND[kind], d = new Drawing(240, 340, { k: 2, line: 7, seed: art.length, light: RIGHT }), g = d.g
  const edge = n => [[16 + n, 26 + n], [120, 26 + n - top], [224 - n, 26 + n], [224 - n, 326 - n - low], [120, 326 - n], [16 + n, 326 - n - low]]
  poly(g, edge(-5), '#0b090c'); poly(g, edge(0), '#8b7d60'); poly(g, edge(3), '#14110f')
  g.save(); g.beginPath(); for (const [i, [x, y]] of [[23, 33], [120, 33 - top], [217, 33], [217, 182], [23, 182]].entries()) i ? g.lineTo(x, y) : g.moveTo(x, y); g.closePath(); g.clip()
  g.fillStyle = deep; g.fillRect(0, 0, 240, 340)
  const r = random(art.length * 7); for (let i = 0; i < 11; i++) { const a = i / 11 * 6.283 + r() * .3, w = .1 + r() * .1; poly(g, [[132, 104], [132 + Math.cos(a - w) * 240, 104 + Math.sin(a - w) * 240], [132 + Math.cos(a + w) * 240, 104 + Math.sin(a + w) * 240]], hue) }
  ART[art](d); g.restore()
  poly(g, [[20, 182], [220, 182], [220, 218], [20, 218]], hue); g.fillStyle = '#0b090c'; g.fillRect(20, 179, 200, 4); g.fillRect(20, 217, 200, 4)
  gem(g, 36, 42, 33, '#e0a236'); return d.c
}
const fist = (d, x, y, scale, turn) => d.moved({ dx: x, dy: y, scale, turn }, () => {
  const skin = '#c07f50', wrap = '#d8c8a0'
  d.part('-250,-36* -130,-50* -60,-40* -56,46* -130,56* -250,46*', skin, { black: .46, shade: [0, 1] }).ink('-90,-20 -150,-10 -230,-14', 9)
  d.part('-22,-60* 30,-70* 58,-54* 54,62* 6,68* -26,50*', skin, { black: .4, shade: [0, 1] })
  for (const [a, h, w] of [[-66, 36, 76], [-31, 34, 84], [2, 33, 80], [33, 30, 68]]) d.part(`20,${a}* 52,${a - 5}* ${w - 6},${a + 2}* ${w},${a + h * .5}* ${w - 10},${a + h}* 22,${a + h}*`, skin, { black: .38, shade: [0, 1], line: 8 })
  d.part('-30,20* 14,12* 54,24* 66,42* 46,60* 6,60* -28,54*', skin, { black: .42, shade: [0, 1] })
  d.part('-86,-48* -24,-60* 32,-66* 34,-28* 22,8* 0,24* -24,34* -28,54* -84,52*', wrap, { black: .36, shade: [0, 1] }).ink('-64,-50 -52,0 -62,50|-36,-58 -22,-8 -36,44|-6,-62 6,-20 -12,26', 9)
})
const burst = (g, x, y, r, seed = 3) => { const q = random(seed), star = (k, c) => { const p = [], z = random(seed); for (let i = 0; i < 16; i++) { const a = i / 16 * 6.283, l = r * k * (i % 2 ? .4 : .75 + z() * .5); p.push([x + Math.cos(a) * l, y + Math.sin(a) * l]) } poly(g, p, c) }; star(1.300, '#0b090c'); star(1.100, '#e0a236'); star(.6, '#fff0c0') }
const crop = (d, x, y, scale) => { const c = WHO.marta({ k: scale * 2 }).finish({ fall: 0 }); d.g.drawImage(c, x, y, c.width / 2, c.height / 2) }
const ART = {
  punch: d => { burst(d.g, 192, 100, 44); fist(d, 122, 108, .8, -.05) },
  haymaker: d => { burst(d.g, 184, 74, 50, 8); fist(d, 122, 104, .96, -.45) },
  guard: d => crop(d, -152, -176, .54),
  headbutt: d => { burst(d.g, 190, 96, 50, 5); crop(d, -340, -282, .82) },
  hammer: d => { burst(d.g, 124, 168, 56, 11); fist(d, 122, 86, .82, 1.500) },
}
const deal = (n, id = 'knife') => `Deal <b class="${tones[id]}">${n}</b>${sign(id)}`, gain = (n, id = 'shield') => `Gain <b class="${tones[id]}">${n}</b>${sign(id)}`
const HAND = [
  ['attack', 'Punch', 2, 'punch', [deal(6)], 2], ['attack', 'Haymaker', 4, 'haymaker', [deal(13)], 2], ['defend', 'Guard', 2, 'guard', [gain(7)], 0],
  ['attack', 'Headbutt', 1, 'headbutt', [deal(3), gain(3)], 6], ['attack', 'Hammer Fist', 3, 'hammer', [deal(7)], 2],
]
const card = ([kind, name, cost, art, lines, range], style) => `<div class="card" data-kind="${kind}" data-art="${art}" style="${style}"><div class="cost">${cost}</div><div class="name">${name}</div><div class="do ${lines.length > 1 ? 'two' : ''}">${lines.map(l => `<div>${l}</div>`).join('')}</div>${range ? `<div class="range">${[1, 2, 3, 4, 5, 6].map(i => `<i class="${i <= range ? 'on' : ''}"></i>`).join('')}</div>` : ''}</div>`
// held is the one you're aiming. The rest drop back, so it never has to cover the fight.
const hand = (cards, held) => cards.map((c, i) => card(c, `left:${960 - 104 + (i - (cards.length - 1) / 2) * 216}px;top:${held === undefined || held === i ? 766 : 806}px;z-index:${i};${held === undefined ? '' : held === i ? 'filter:drop-shadow(0 0 14px #e0a236aa)' : 'filter:brightness(.45)'}`)).join('')
