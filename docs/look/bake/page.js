// Runs in the browser. It draws everything in the mockups as separate pictures, and posts
// each one back to bake.js to save.
const SVG = 'http://www.w3.org/2000/svg'
const ROUGH = `<defs>${DEFS.match(/<filter[^]*<\/filter>/)[0].replace('x="-20%" y="-30%" width="140%" height="150%"', 'filterUnits="userSpaceOnUse" x="-400" y="-400" width="2800" height="2000"')}</defs>`
const wrap = (inside, [x, y, w, h], scale, { rough = true, color = '#f4e8cf', cut = K, hue = '#55506f' } = {}) =>
  `<svg xmlns="${SVG}" viewBox="${x} ${y} ${w} ${h}" width="${w * scale}" height="${h * scale}" style="color:${color};--cut:${cut};--hue:${hue}">${ROUGH}<g ${rough ? 'filter="url(#rough)"' : ''}>${inside}</g></svg>`

async function paint(svg) {
  const url = URL.createObjectURL(new Blob([svg], { type: 'image/svg+xml' })), img = new Image()
  img.src = url
  await img.decode()
  const c = new OffscreenCanvas(img.width, img.height)
  c.getContext('2d', { willReadFrequently: true }).drawImage(img, 0, 0)
  URL.revokeObjectURL(url)
  return c
}
async function save(path, body) {
  if (body instanceof OffscreenCanvas) body = await body.convertToBlob({ type: 'image/png' })
  else if (typeof body !== 'string') body = JSON.stringify(body, null, 1)
  const r = await fetch(`/save?to=${encodeURIComponent(path)}`, { method: 'POST', body })
  if (!r.ok) throw new Error(`couldn't save ${path}`)
}
// trim cuts off the empty edges, and says how much of the left and top went.
function trim(c) {
  const { width: w, height: h } = c, a = c.getContext('2d').getImageData(0, 0, w, h).data
  let l = w, t = h, r = -1, b = -1
  for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) if (a[(y * w + x) * 4 + 3] > 3) { l = Math.min(l, x); r = Math.max(r, x); t = Math.min(t, y); b = y }
  if (r < 0) throw new Error('nothing was drawn')
  l = Math.max(0, l - 1), t = Math.max(0, t - 1), r = Math.min(w - 1, r + 1), b = Math.min(h - 1, b + 1)
  const cut = new OffscreenCanvas(r - l + 1, b - t + 1)
  cut.getContext('2d').drawImage(c, -l, -t)
  return { cut, x: l, y: t }
}

// A symbol is a white shape with holes in it, so the game can make it any colour, on anything.
async function mask(path, inside) {
  const c = await paint(wrap(inside, [-4, -4, 72, 72], 3, { rough: false, color: '#fff', cut: '#000' }).replace('<g >', '<rect x="-9" y="-9" width="90" height="90" fill="#000"/><g>'))
  const ctx = c.getContext('2d'), d = ctx.getImageData(0, 0, c.width, c.height)
  for (let i = 0; i < d.data.length; i += 4) { d.data[i + 3] = d.data[i]; d.data[i] = d.data[i + 1] = d.data[i + 2] = 255 }
  ctx.putImageData(d, 0, 0)
  await save(path, c)
}

// What each meaning in sim/signs.go looks like.
const SYMBOLS = {
  damage: 'knife', shot: 'bow', block: 'shield', death: 'skull', danger: 'skull', break: 'snap', others: 'group', through: 'crack', super: 'target', exertion: 'pip', overexert: 'burst',
  end_turn: 'endturn', later: 'wait', each_turn: 'loop', quick: 'tool', attack_card: 'attackcard', bad_card: 'badcard', threat: 'eye', items: 'pouch', memories: 'memory', rest: 'sun', grow: 'up', you: 'fist', them: 'fang',
  prepare: 'hush', reeling: 'spiral',
  elite: 'skull', fight: 'fang',
}
const SAME = 'then or no sweep twice heal hurt delay miss dodge push drag swap step retreat summon breath lock start card draw bonus find clear drop chain held camp stairs collar star fragment imbue forget'
// Symbols that only the client needs.
const OURS = 'heart loud vault crypt chest event memory keepsake bag tool door skull fang pip shield burst scroll drum merchant unknown'
const MENU = ink('M6 12H58V20H6ZM6 28H58V36H6ZM6 44H58V52H6Z')

const COINS = {
  bleeding: 'blood', burning: 'flame', poison: 'skull', torment: 'hex', blinded: 'blind', stunned: 'spiral', vulnerability: 'tilt',
  fierce: 'sword', mending: 'needle', aegis: 'aegis', alacrity: 'haste', protection: 'plate', stability: 'anchor', leech: 'leech', thorns: 'thorns',
  one_two: 'twice',
  exhausted: 'heart', taunting: 'shield', undying: 'rise', calling: 'loud', gnawing: 'fang', crushing: 'snap', harrying: 'delay', grasping: 'held', kindled: 'flame',
  caught_breath: 'sun', arriving_tired: 'pip',
  deflecting: 'buckler', resounding: 'bell', stomping: 'boots', cleaving: 'sword', snagging: 'hookblade', barbed: 'knuckles', frenzied: 'axe', rupturing: 'blood',
}

const CARD_ART = {
  pocket_sand: 'sand',
  flurry_of_blows: 'flurry', dazing_headbutt: 'dazing', push_kick: 'pushkick', fake_out: 'fakeout', hammer_fist: 'hammer', wild_swing: 'wildswing', shoulder_barge: 'barge', kick_dirt: 'dirt', steady_breath: 'steady', quick_thinking: 'quick',
  worn_out: 'wornout',
}
const PLAIN = 'punch roundhouse headbutt brace guard hunker feint lunge jab sidestep weave breather haymaker throw shove haul lightning totem rain fumble daze strain trip grit'
const HUES = { attack: '#b8372b', defend: '#24599b', trick: '#a4620f', storm: '#1c6a75', junk: '#3a2147', item: '#4d6b45' }

// An item, the colours it's made of, and the symbol that it's cut from.
const ITEMS = {
  burning_gauntlet: ['gauntlet', '#ff803f'], hookblade: ['hookblade', '#88e2d7'],
  buckler: ['buckler', '#ffc85a'], greatsword: ['sword', '#dfe3f2'],
  iron_boots: ['boots', '#c3baff'], bell_charm: ['bell', '#ffe08a'],
  spiked_knuckles: ['knuckles', '#c9cbe0'], rupture_axe: ['axe', '#ff6b5e'],
}
const thing = (id, fill, cut) => `<g transform="translate(5 7)" style="color:${K};--cut:${K}">${ICONS[id]}</g><g style="color:${fill};--cut:${cut}">${ICONS[id]}</g>`

const BOARD = {
  unknown_memory: ROOMS.memory, chest: ROOMS.chest, quiet_corner: ROOMS.quiet,
  trinket: () => glow(200, 130, 130, .5) + P('#6b4526', '140,150 260,146 264,178 136,178') + P('#94643a', '140,150 260,146 258,156 142,160') + `<g transform="translate(164 72) scale(1.15)" style="color:#ffc85a;--cut:#8a4a1a">${ICONS.keepsake}</g>`,
  hoard: () => glow(200, 130, 190, .6) + P('#e0b050', '70,178 110,140 160,150 200,112 246,146 292,136 334,178') + P('#ffc85a', '70,178 110,140 160,150 150,178', '200,112 246,146 230,178 190,178') + P('#fff0c4', '196,118 206,120 200,128', '120,150 130,150 126,158', '270,150 280,152 274,160') + `<g transform="translate(116 84) scale(.9)" style="color:#c9cbe0;--cut:${K}">${ICONS.sword}</g>` + `<g transform="translate(236 92) scale(.8)" style="color:#bfe9f2;--cut:#5a9fc0">${ICONS.pip}</g>`,
  collar: () => glow(200, 120, 140, .35) + `<g transform="translate(142 56) scale(1.8)" style="color:#d96bf5;--cut:${K}">${ICONS.collar}</g>`,
}
const KINDS = { monster: 'monster', keeper: 'monster', prize: 'prize', treasure: 'prize', event: 'event' }

// Frames, from the outlines in kit.css.
const FRAMES = { attack: 'attack', defend: 'defend', trick: 'trick', storm: 'storm', junk: 'junk', item: 'tool', monster: 'monster', keeper: 'monster', prize: 'prize', treasure: 'prize', event: 'happening', tool: 'tool' }
function outline(cls) {
  const el = document.createElement('div')
  el.className = cls
  document.body.append(el)
  const style = getComputedStyle(el), points = [...style.getPropertyValue('--shape').matchAll(/([\d.]+)%? ([\d.]+)%?/g)].map(m => [m[1] / 100, m[2] / 100])
  const hue = style.getPropertyValue('--hue').trim()
  el.remove()
  return { points, hue }
}
const shape = (points, x, y, w, h, fill) => P(fill, points.map(([a, b]) => `${x + a * w},${y + b * h}`).join(' '))
async function frame(kind) {
  const { points, hue } = outline(FRAMES[kind]), junk = kind === 'junk', box = [0, 0, 220, 312]
  const face = shape(points, 7, 7, 206, 298, junk ? '#cdb9d6' : '#f4e8cf')
  const draw = inside => paint(wrap(inside, box, 2, { rough: false }))
  const inner = await draw(face + `<g>${P(hue, '0,0 220,0 220,149 0,149')}${P(K, '0,149 220,149 220,179 0,179')}</g>`), window = await draw(shape(points, 7, 7, 206, 298, '#fff'))
  const clip = inner.getContext('2d')
  clip.globalCompositeOperation = 'destination-in'
  clip.drawImage(window, 0, 0)
  const whole = await draw(shape(points, 0, 0, 220, 312, K))
  whole.getContext('2d').drawImage(inner, 0, 0)
  await save(`frames/${kind}.png`, whole)
  await save(`frames/${kind}-window.png`, window)
  await save(`frames/${kind}-shadow.png`, await draw(shape(points, 0, 0, 220, 312, '#fff')))
}

// Every shape in a drawing, in order, each with the way it's moved and turned.
function leaves(svg) {
  const root = document.createElementNS(SVG, 'svg')
  root.setAttribute('viewBox', '0 0 400 400')
  root.innerHTML = svg
  document.body.append(root)
  const all = []
  const walk = (el, m) => {
    const own = el.transform?.baseVal.consolidate()?.matrix, now = own ? m.multiply(DOMMatrix.fromMatrix(own)) : m
    if (el.tagName === 'g' || el === root) return [...el.children].forEach(c => walk(c, now))
    el.removeAttribute('transform')
    all.push({ html: el.outerHTML, m: now })
  }
  walk(root, new DOMMatrix())
  root.remove()
  return all
}
const EVERYWHERE = [-260, -260, 760, 700], FINE = 2
const matrix = m => `matrix(${m.a} ${m.b} ${m.c} ${m.d} ${m.e} ${m.f})`

async function part(id, n, bone, inside, parts) {
  const { cut, x, y } = trim(await paint(wrap(inside, EVERYWHERE, FINE))), file = `${String(n).padStart(2, '0')}-${bone}.png`
  await save(`people/${id}/${file}`, cut)
  parts.push({ bone, file, x: x / FINE + EVERYWHERE[0], y: y / FINE + EVERYWHERE[1] })
}
async function everyone(ids) {
  const wrong = []
  for (const id of ids) await puppet(id).catch(e => wrong.push(e.message))
  if (wrong.length) throw new Error(wrong.join('\n'))
}
const round = n => Math.round(n * 100) / 100
async function puppet(id) {
  const { bones, pins: text, ...rest } = PUPPETS[id], all = leaves(FOLK[id]()), parts = [], joints = {}
  const cuts = pins(text), total = cuts.reduce((sum, [, n]) => sum + n, 0)
  if (total !== all.length) throw new Error(`${id} has ${all.length} shapes, and the pins are for ${total}`)
  let from = 0
  for (const [i, [bone, n]] of cuts.entries()) {
    const run = all.slice(from, from += n)
    if (bones[bone] && !joints[bone]) { const [on, x, y] = bones[bone], p = run[0].m.transformPoint({ x, y }); joints[bone] = { on, at: [round(p.x), round(p.y)] } }
    if (!bones[bone]) throw new Error(`${id} has no bone called ${bone}`)
    await part(id, i, bone, run.map(l => `<g transform="${matrix(l.m)}">${l.html}</g>`).join(''), parts)
  }
  await save(`people/${id}/puppet.json`, { ...rest, ...(OWN_POSES[id] ? { poses: OWN_POSES[id] } : {}), scale: FINE, bones: { hips: { on: '', at: [150, 220] }, ...joints }, parts })
}

// Marta's poses say which way her limbs point. The game only wants how far each has turned.
const turnsOf = pose => {
  const { turns, hips } = between(pose, pose, 0), out = { hips }
  for (const id of Object.keys(turns)) { const t = round(turns[id] - (JOINTED[id] ? turns[JOINTED[id]] : 0)); if (t) out[id] = t }
  return out
}
async function marta() {
  const parts = []
  for (const [i, bone] of PARTS.entries()) await part('marta', i, bone, SKINS.marta[bone], parts)
  const poses = Object.fromEntries(Object.entries({ ...POSES, ...YOUR_POSES }).map(([k, p]) => [k, turnsOf(p)]))
  await save('people/marta/puppet.json', { ...MARTA, poses, scale: FINE, bones: Object.fromEntries(Object.entries(RIG).map(([id, b]) => [id, { on: b.on ?? '', at: b.at }])), parts })
}

const FULL = [0, 0, 1920, 1080], HALL = 4 / 3
const inner = html => html.replace(/^[^]*?<svg class="scene"[^>]*>/, '').replace(/<\/svg>$/, '')
const unlit = html => html.replace(/<radialGradient[^]*?<\/radialGradient><circle[^>]*\/>/g, '')
const hallOf = (mood, ground) => unlit(inner(hall(mood, ground)))
const scatter = (fill, n, h = 1020) => bricks(fill, Array.from({ length: n }, (_, i) => [(i * 173) % 1900, 40 + (i * 97) % h, 90, 30]))
const back = (path, inside) => paint(wrap(inside, FULL, HALL, { rough: false })).then(c => save(path, c))
const rough = inside => `<g filter="url(#rough)">${inside}</g>`

const JOBS = {
  // Bake just the equipment and its granted cards without touching other art.
  async equipment() {
    for (const [id, [icon, fill]] of Object.entries(ITEMS)) await save(`items/${id}.png`, await paint(wrap(thing(icon, fill, K), [-4, -4, 76, 76], 3)))
    const all = { ...ITEMS, wide_swing: ['sweep', '#ffe3a8'], flamethrower: ['flame', '#ffb442'], rupture: ['blood', '#ff6b5e'] }
    for (const [id, [icon, fill]] of Object.entries(all)) {
      const hue = ITEMS[id] ? HUES.item : id === 'wide_swing' || id === 'rupture' ? HUES.attack : HUES.storm
      const art = rays(103, 76, '#ffffff16') + floor() + `<g transform="translate(56 18) scale(1.5)">${thing(icon, fill, hue)}</g>`
      await save(`cards/${id}.png`, await paint(wrap(art, [0, 0, 206, 142], 2.5, { cut: hue, hue })))
    }
  },
  async symbols() {
    for (const [means, id] of Object.entries(SYMBOLS)) await mask(`symbols/${means}.png`, ICONS[id])
    for (const id of new Set([...SAME.split(' '), ...OURS.split(' ')])) await mask(`symbols/${id}.png`, ICONS[id])
    await mask('symbols/menu.png', MENU)
    for (const [aura, id] of Object.entries(COINS)) await mask(`coins/${aura}.png`, ICONS[id])
  },
  async cards() {
    const picture = async (id, inside, hue) => save(`cards/${id}.png`, await paint(wrap(inside, [0, 0, 206, 142], 2.5, { cut: hue, hue })))
    const kindOf = id => ({ steady: 'trick', dirt: 'trick', barge: 'attack', wildswing: 'attack' })[id]
    for (const [id, art] of [...PLAIN.split(' ').map(id => [id, id]), ...Object.entries(CARD_ART)]) {
      const known = Object.values(CARDS).find(c => c.art === art), hue = HUES[kindOf(art) ?? known?.kind] ?? '#55506f'
      await picture(id, PICTURES[art](), hue)
    }
    await picture('wide_kick', PICTURES.roundhouse(), HUES.attack)
    for (const kind of Object.keys(FRAMES)) await frame(kind)
  },
  async missing() { await save('no-picture.png', await paint(wrap(NO_PICTURE(), [0, 0, 206, 142], 2.5))) },
  async placed() {
    for (const [id, draw] of Object.entries({ lightning: PLACED.lightning, totem: PLACED.totem })) await save(`placed/${id}.png`, await paint(wrap(draw(), [0, -20, 240, 240], 2)))
  },
  async rooms() {
    for (const [id, draw] of Object.entries(BOARD)) await save(`board/${id}.png`, await paint(wrap(draw(), [0, 0, 400, 206], 2)))
    for (const [kind, wall] of Object.entries(KINDS)) {
      const [fill, brick] = WALL[wall]
      await save(`rooms/${kind}.png`, await paint(wrap(P(fill, '0,0 400,0 400,206 0,206') + rough(bricks(brick, [[30, 34, 60, 20], [120, 62, 60, 20], [300, 30, 64, 20], [250, 88, 56, 20], [40, 110, 60, 20], [340, 120, 56, 20], [170, 24, 50, 18]])) + P(K + '99', '0,178 400,178 400,206 0,206') + P('#8f8bc044', '0,178 400,178 400,183 0,183'), [0, 0, 400, 206], 2, { rough: false })))
    }
    await save('map/cave.png', await paint(wrap(arch(100, 150, 172, 122, '#fff'), [0, 0, 200, 170], 2)))
  },
  async halls() {
    for (const [id, mood] of [['crown', 'crypt'], ['chapel', 'water'], ['forge', 'forge']]) {
      await back(`halls/${id}.png`, hallOf(mood, 690))
      const m = MOODS[mood]
      await save(`doors/${id}.png`, await paint(wrap(arch(280, 600, 470, 520, '#0c0815') + arch(280, 592, 446, 496, m.far) + arch(280, 592, 340, 400, m.sky) + P(m.floor, '64,552 496,552 516,596 44,596'), [0, 0, 560, 620], 2)))
    }
    await save('doors/lit.png', await paint(wrap(arch(280, 600, 500, 560, '#ffb445'), [0, 0, 560, 620], 2)))
    await back('halls/title.png', hallOf('crypt', 850))
    await back('halls/stone.png', `<rect width="1920" height="1080" fill="#1a1430"/>` + rough(scatter('#231b3e', 90)))
    await back('halls/rays.png', `<rect width="1920" height="1080" fill="#1e1733"/>` + rough(`<g transform="translate(-2880 -1440) scale(4)">${rays(960, 480, '#ffb4450d', 16)}</g>`))
    const m = MOODS.crypt
    await back('halls/won.png', `<rect width="1920" height="1080" fill="#1a1430"/>` + rough(scatter('#241d40', 70, 900) + arch(1370, 860, 900, 800, '#120d1d') + arch(1370, 852, 830, 748, '#ffe0a0') + arch(1370, 852, 830, 748, '#ffd98a') + P('#f7b267', '962,700 1120,560 1240,660 1390,520 1560,670 1680,580 1780,690 1780,852 962,852') + P('#d98a55', '962,770 1140,700 1330,770 1520,700 1780,780 1780,852 962,852') + C('#fff6da', [1390, 380, 84]) + P(m.near, '0,846 1920,846 1920,1080 0,1080') + P('#ffb445', '1000,850 1740,850 1500,1080 420,1080').replace('/>', ' opacity=".35"/>')))
  },
  // Where you choose who to be. The lamps over everyone, and the light from them, are the game's. The wall has a
  // hole in it and the gate's by itself, so that someone can stand in the passage, open it, and let you through.
  async cell() {
    const g = 742, m = MOODS.crypt, gate = 935
    const nook = x => arch(x, g, 560, 610, m.near) + arch(x, g, 490, 560, '#322b58')
    const bars = [830, 882, 935, 988, 1040].map(x => P(K, `${x - 7},${g - 505} ${x + 7},${g - 505} ${x + 7},${g} ${x - 7},${g}`)).join('')
      + P(K, `805,${g - 330} 1065,${g - 330} 1065,${g - 314} 805,${g - 314}`, `805,${g - 130} 1065,${g - 130} 1065,${g - 114} 805,${g - 114}`, `850,${g - 262} 902,${g - 262} 902,${g - 196} 850,${g - 196}`) + P('#6c6a86', `870,${g - 240} 882,${g - 240} 885,${g - 214} 867,${g - 214}`)
    const hole = fill => arch(gate, g, 260, 510, fill), light = glow(gate, 470, 330, .55)
    const dark = `<radialGradient id="dark" gradientUnits="userSpaceOnUse" cx="0" cy="0" r="1" gradientTransform="translate(${gate} 470) scale(420 520)"><stop offset="0" stop-color="#0b0813" stop-opacity="0"/><stop offset="1" stop-color="#0b0813" stop-opacity=".6"/></radialGradient><rect width="1920" height="1080" fill="url(#dark)"/>`
    await back('halls/passage.png', rough(hole('#5b5590') + P(m.mid, `805,${g} 805,${g - 60} 1065,${g - 60} 1065,${g}`)) + light + lamp(gate, 440, .62))
    await save('cell/gate.png', await paint(wrap(bars, [800, 230, 270, 516], 2)))
    await back('halls/cell.png', `<mask id="hole" maskUnits="userSpaceOnUse" x="0" y="0" width="1920" height="1080">${rough('<rect x="-20" y="-20" width="1960" height="1120" fill="#fff"/>' + hole('#000'))}</mask><g mask="url(#hole)">` + rough(`<rect x="-20" y="-20" width="1960" height="1120" fill="${m.mid}"/>` + bricks(m.near + '88', [[60, 150], [120, 320], [40, 560], [780, 110], [1040, 90], [700, 60, 90], [1130, 170], [1740, 130], [1800, 300], [1730, 520], [900, 150]])
      + nook(470) + nook(1400) + bricks(m.near + '66', [[330, 330], [520, 250], [610, 420], [300, 500], [1250, 300], [1470, 240], [1560, 430], [1230, 470]])
      + arch(gate, g, 330, 560, m.near)) + light + '</g>'
      + rough(P(m.floor, `-20,${g - 14} 1940,${g - 14} 1940,1100 -20,1100`) + P(m.edge, `-20,${g - 14} 1940,${g - 14} 1940,${g - 5} -20,${g - 3}`) + P(m.deep, `-20,${g + 72} 500,${g + 60} 1200,${g + 74} 1940,${g + 62} 1940,1100 -20,1100`)) + dark)
    await save('cell/ring.png', await paint(wrap(P(m.deep, '6,4 46,4 46,46 6,46') + '<circle cx="26" cy="36" r="15" fill="none" stroke="#8d8fae" stroke-width="6"/>', [0, 0, 52, 58], 3)))
    await save('cell/link.png', await paint(wrap('<rect x="3" y="3" width="24" height="12" rx="4" fill="none" stroke="#8d8fae" stroke-width="4.500"/>', [0, 0, 30, 18], 4, { rough: false })))
  },
  async things() {
    await save('stops/knife.png', await paint(wrap(`<g style="color:#fff;--cut:#777">${ICONS.knife}</g>`, [-4, -4, 72, 72], 5)))
    await save('stops/camp.png', await paint(wrap(P('#6b4526', '330,224 560,212 566,256 330,260') + P('#94643a', '330,224 560,212 560,224 330,236') + `<g transform="translate(10 40) scale(3.5)" style="color:#ffb445;--cut:#7a3a10">${ICONS.camp}</g>`, [0, 0, 580, 280], 2)))
    await save('stops/vault.png', await paint(wrap(arch(300, 552, 520, 520, '#0f2032') + arch(300, 552, 440, 456, '#6c6a86') + arch(282, 552, 380, 420, '#8d8fae') + P('#45435e', '80,280 520,270 520,306 80,316', '80,440 520,432 520,466 80,474') + C('#e0b050', [112, 298, 11], [488, 288, 11], [112, 458, 11], [488, 450, 11]) + `<g transform="translate(204 260) scale(3)" style="color:#ffc85a;--cut:#120d1d">${ICONS.vault}</g>`, [0, 0, 600, 570], 2)))
    await save('stops/crypt.png', await paint(wrap(arch(300, 552, 520, 480, '#120d1d') + arch(300, 552, 440, 420, '#2b2549') + P('#6c6a86', '60,190 300,60 540,190 540,226 60,226') + P('#8d8fae', '60,190 300,60 310,64 100,196 100,226 60,226') + P('#6c6a86', '96,226 146,226 146,552 96,552', '454,226 504,226 504,552 454,552') + P('#8d8fae', '96,226 114,226 114,552 96,552', '454,226 472,226 472,552 454,552') + `<g transform="translate(220 290) scale(2.5)" style="color:#ff5a45;--cut:#120d1d">${ICONS.skull}</g>`, [0, 0, 600, 570], 2)))
    // What's at the quiet stops.
    const awning = (a, b) => P(a, '60,150 540,150 580,250 20,250') + P(b, '60,150 140,150 132,250 20,250', '220,150 300,150 300,250 230,250', '380,150 460,150 470,250 400,250') + P(K + '66', '20,250 580,250 576,264 24,264')
    const counter = (top, front) => P(front, '40,400 560,400 548,552 52,552') + P(top, '24,376 576,376 584,404 16,404') + P(K + '55', '60,452 540,452 540,460 60,460', '56,504 544,504 544,512 56,512')
    const onTop = (id, x, y, k, c) => `<g transform="translate(${x} ${y}) scale(${k})" style="color:${c};--cut:#120d1d">${ICONS[id]}</g>`
    const stall = (a, b, wood, dark) => P(dark, '66,240 90,240 90,400 66,400', '510,240 534,240 534,400 510,400') + counter(wood, dark) + awning(a, b)
    const lit = glow(300, 330, 300, .35)
    await save('stops/merchant.png', await paint(wrap(lit + stall('#c0432f', '#f4e8cf', '#94643a', '#6b4526') + onTop('card', 92, 298, 1.3, '#f4e8cf') + onTop('memory', 196, 312, 1.05, '#bfe9f2') + onTop('buckler', 290, 292, 1.4, '#ffc85a') + onTop('star', 402, 308, 1.1, '#ffe08a') + P('#8a5a30', '478,376 486,318 524,318 532,376') + P('#e0b050', '486,318 524,318 516,302 494,302'), [0, 0, 600, 570], 2)))
    await save('stops/strange_merchant.png', await paint(wrap(glow(300, 330, 300, .3) + P('#33202f', '66,240 90,240 90,400 66,400', '510,240 534,240 534,400 510,400') + awning('#3a1c4e', '#6a3488') + `<g transform="translate(0 82)">${P('#241032', '180,400 204,220 250,150 306,128 362,154 404,226 424,400') + P('#4a2a62', '180,400 204,220 250,150 306,128 262,220 246,400') + P(K, '256,214 300,186 346,214 340,276 302,300 262,276') + C('#ffdf57', [284, 238, 8], [320, 238, 8])}</g>` + counter('#5a3b52', '#33202f') + onTop('imbue', 92, 310, 1, '#d96bf5') + onTop('fragment', 164, 312, 1, '#bfe9f2') + onTop('bag', 414, 312, .95, '#c98a3a') + onTop('hex', 484, 312, .9, '#6fd673'), [0, 0, 600, 570], 2)))
    await save('stops/echo.png', await paint(wrap(arch(300, 552, 520, 520, '#17343f') + arch(300, 552, 420, 440, '#23596a') + arch(300, 552, 310, 350, '#2f7f86') + arch(300, 552, 200, 250, '#0f2032') + glow(300, 400, 170, .5) + onTop('fragment', 242, 326, 1.8, '#e6fbfd') + `<g opacity=".45">${onTop('fragment', 128, 300, 1.4, '#86e0e6')}${onTop('fragment', 386, 300, 1.4, '#86e0e6')}</g><g opacity=".2">${onTop('fragment', 50, 290, 1.1, '#86e0e6')}${onTop('fragment', 482, 290, 1.1, '#86e0e6')}</g>`, [0, 0, 600, 570], 2)))
    await save('stops/bandolier.png', await paint(wrap(glow(300, 330, 280, .4) + P('#4a3038', '250,90 350,90 350,552 250,552') + P('#5d3d45', '250,90 280,90 280,552 250,552') + P('#c98a3a', '236,86 364,86 364,116 236,116') + P('#6b4526', '150,150 212,128 470,452 410,492') + P('#94643a', '150,150 178,140 436,474 410,492') + [[196, 170], [256, 246], [316, 322], [376, 398]].map(([x, y]) => P('#8a5a30', `${x},${y} ${x + 58},${y - 14} ${x + 74},${y + 52} ${x + 12},${y + 70}`) + P('#c98a3a', `${x},${y} ${x + 58},${y - 14} ${x + 62},${y + 8} ${x + 5},${y + 24}`) + C('#ffe08a', [x + 34, y + 20, 7])).join(''), [0, 0, 600, 570], 2)))
    await save('stops/lamp.png', await paint(wrap(lamp(60, 420), [0, 0, 120, 500], 2)))
    await save('people/foe.json', { poses: FOE_POSES, clips: FOE_CLIPS })
    await marta()
  },
  async people() { await everyone(Object.keys(PUPPETS).slice(0, 12)) },
  async more() { await everyone(Object.keys(PUPPETS).slice(12)) },
}
const job = new URLSearchParams(location.search).get('job')
JOBS[job]().then(() => fetch(`/done?job=${job}`), e => fetch(`/done?job=${job}&wrong=${encodeURIComponent(e.stack)}`))
