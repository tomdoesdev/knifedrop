// The cell you wake up in. open is once the stranger has unlocked the gate.
function cell({ open = false } = {}) {
  const all = canvas(W, H), g = all.getContext('2d'), ground = open ? 900 : 736, wall = canvas(W, H), b = wall.getContext('2d')
  b.fillStyle = GREY.wall; b.fillRect(0, 0, W, H); stones(b, 0, 20, W, ground - 20, GREY.mark, { seed: 11, many: .46, tall: open ? 62 : 54 })
  const door = open ? { x: 1010, w: 420, h: 760 } : { x: 960, w: 300, h: 590 }, sides = open ? [310, 1650] : [420, 1500]
  for (const x of sides) { poly(b, archway(x, ground, open ? 600 : 560, open ? 800 : 650), GREY.near); poly(b, archway(x, ground, open ? 500 : 470, open ? 740 : 596), x < 960 ? '#262a29' : '#15191a') }
  poly(b, archway(door.x, ground, door.w + 96, door.h + 60), GREY.void); poly(b, archway(door.x, ground, door.w, door.h), open ? '#c98a44' : '#2b2824')
  if (open) { poly(b, archway(door.x, ground, door.w * .72, door.h * .82), '#e6b566'); poly(b, archway(door.x, ground, door.w * .42, door.h * .62), '#f5d694') }
  g.drawImage(wall, 0, 0)
  poly(g, [[0, ground - 24], [600, ground - 16], [1300, ground - 26], [W, ground - 16], [W, H], [0, H]], '#0f0d0f')
  if (open) { pool(g, 700, ground + 8, 940, 92, ['#e6b566', '#c08a48', '#7d5a32', '#38281a', '#120e0e']); wash(g, door.x, 470, 760, [[0, 'rgba(236,170,84,.42)'], [.5, 'rgba(180,110,50,.14)'], [1, 'rgba(0,0,0,0)']]) }
  else { wash(g, 430, 420, 560, [[0, 'rgba(206,134,66,.34)'], [.6, 'rgba(140,90,50,.1)'], [1, 'rgba(0,0,0,0)']]); pool(g, 430, ground + 2, 470, 44, ['#d9a75c', '#a97a40', '#54391f', '#15100f']) }
  // chains
  for (const [x, lit] of [[sides[0] - (open ? 220 : 220), 1], [sides[1] - 210, 0]]) {
    const y = ground - 270, to = [x + 130, ground - 2], tone = lit ? '#a49c8c' : '#45464a'; poly(g, [[x - 26, y - 30], [x + 26, y - 30], [x + 22, y + 28], [x - 22, y + 28]], '#0b090c'); poly(g, [[x - 19, y - 23], [x + 19, y - 23], [x + 15, y + 21], [x - 15, y + 21]], lit ? '#5f5a52' : '#26282a')
    for (let i = 0; i < 19; i++) { const t = i / 18, a = mix(x, to[0], t ** 1.600), c = mix(y, to[1], Math.sin(t * Math.PI / 2)), turn = Math.atan2(Math.cos(t * Math.PI / 2) * 2, t * .9 + .1); for (const [col, l] of [[BLACK, 9], [tone, 4]]) { g.save(); g.translate(a, c); g.rotate(turn); g.strokeStyle = col; g.lineWidth = l; g.beginPath(); g.ellipse(0, 0, 11, i % 2 ? 1.500 : 6, 0, 0, 7); g.stroke(); g.restore() } }
  }
  const things = new Drawing(W, H, { k: 1, line: 7, seed: 4, light: [-.5, -.9] })
  if (open) {
    const x = door.x + door.w / 2 + 20; for (let i = 0; i < 5; i++) things.part(`${x + i * 24 - 7},${ground + i * 5}* ${x + i * 24 - 7},${ground - 560 - i * 6}* ${x + i * 24 + 7},${ground - 576 - i * 6}* ${x + i * 24 + 7},${ground + i * 5}*`, '#6b6259', { black: .55, line: 5 })
    for (const y of [160, 420]) things.part(`${x - 10},${ground - y}* ${x + 112},${ground - y - 8}* ${x + 112},${ground - y + 16}* ${x - 10},${ground - y + 20}*`, '#6b6259', { black: .5, line: 5 })
  } else { gate(things, door.x, ground - 6, door.w - 6, 400); things.part(`${door.x - 34},${ground - 262}* ${door.x + 34},${ground - 262}* ${door.x + 30},${ground - 170}* ${door.x - 30},${ground - 170}*`, '#77706a', { black: .4 }).blot(`${door.x},${ground - 240}* ${door.x + 11},${ground - 226}* ${door.x + 4},${ground - 214}* ${door.x + 8},${ground - 190}* ${door.x - 8},${ground - 190}* ${door.x - 4},${ground - 214}* ${door.x - 11},${ground - 226}*`); lantern(things, 648, 176, .96); lantern(things, 1290, 176, .9, false) }
  g.drawImage(things.c, 0, 0); things.shine(g)
  if (open) { person(g, 'pip_asleep', 1660, ground + 8, 640, { tint: '#4c5058', middle: 600 }); person(g, 'stranger', 1060, ground + 6, 690, { tint: '#d8b48c', middle: 540 }); person(g, 'marta', 420, ground + 16, 760, { tint: '#fff0dc', fall: .4 }) }
  else { person(g, 'pip_asleep', 1500, ground + 4, 560, { tint: '#4a4e55', middle: 600 }); person(g, 'marta', 420, ground + 6, 610, { fall: .4 }) }
  for (const [x, w] of [[0, 260], [W, -420]]) { const s = g.createLinearGradient(x, 0, x + w, 0); s.addColorStop(0, 'rgba(9,7,10,.92)'); s.addColorStop(1, 'rgba(9,7,10,0)'); g.fillStyle = s; g.fillRect(0, 0, W, H) }
  const down = g.createLinearGradient(0, 0, 0, 260); down.addColorStop(0, 'rgba(9,7,10,.85)'); down.addColorStop(1, 'rgba(9,7,10,0)'); g.fillStyle = down; g.fillRect(0, 0, W, 260)
  if (open) return show([all], '')
  poly(g, [[0, 796], [400, 804], [900, 794], [1500, 806], [W, 796], [W, H], [0, H]], '#0b090c')
  frame(g, 60, 836, 1390, 208)
  for (const x of [420, 762, 1062]) poly(g, [[x, 862], [x + 2, 940], [x, 1018], [x - 2, 940]], '#5b554b')
  const red = g.createLinearGradient(1500, 0, 1880, 0); red.addColorStop(0, 'rgba(140,30,20,0)'); red.addColorStop(.5, 'rgba(140,30,20,.6)'); red.addColorStop(1, 'rgba(140,30,20,0)'); g.fillStyle = red; g.fillRect(1500, 892, 380, 100)
  for (const y of [892, 992]) { poly(g, [[1500, y], [1690, y - 3], [1880, y], [1690, y + 3]], '#d43f2c'); gem(g, 1690, y, 11, '#d43f2c') }
  const say = (x, w, t, p) => `<div class="say" style="left:${x}px;top:866px;width:${w}px"><h3>${t}</h3>${p}</div>`
  show([all], `<div class="abs t" style="left:96px;top:862px;font-size:72px">Marta</div><div class="abs t breath" style="left:98px;top:944px;font-size:30px">Pugilist</div><div class="abs dim" style="left:98px;top:988px;font-size:22px">Recovers 1 exertion a turn</div>
    ${say(450, 290, 'Passive', 'The more exertion you’ve used, the harder you hit')}${say(792, 250, 'Deep breath', 'Once each fight. Recover 4 exertion')}${say(1092, 330, 'Every Pugilist', 'Each attack card you play gives you Protection 1')}<div class="at t" style="left:1690px;top:942px;font-size:54px;color:#fff3d8">Go on</div>`)
}
