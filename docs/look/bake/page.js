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
  end_turn: 'endturn', later: 'wait', each_turn: 'loop', quick: 'tool', attack_card: 'attackcard', bad_card: 'badcard', threat: 'eye', items: 'pouch', experience: 'spark', rest: 'sun', grow: 'up', you: 'fist', them: 'fang',
  prepare: 'hush', reeling: 'spiral', beside: 'swap',
}
const SAME = 'then or no sweep twice heal hurt delay miss dodge push drag swap step retreat summon breath lock start card draw bonus find clear drop chain held spring camp stairs collar'
// Symbols that only the client needs.
const OURS = 'heart loud vault crypt chest hill event memory keepsake bag tool door skull fang pip shield burst'
const MENU = ink('M6 12H58V20H6ZM6 28H58V36H6ZM6 44H58V52H6Z')

const COINS = {
  necrosis: 'skull', rhythm: 'drum',
  off_balance: 'tilt', dazed: 'spiral', tangled: 'knot', blinded: 'blind', burning: 'flame', immolated: 'flame', bleeding: 'blood', drenched: 'wave', soaked: 'wave', hexed: 'hex', sharpened: 'whet', weaving: 'weave', fleet_footed: 'wing', flat_footed: 'flat',
  mended: 'needle', bandaged: 'bandage', knitting: 'needle', inspired: 'drum', taunting: 'shield', undying: 'rise', caught_breath: 'sun', thin_air: 'mist', slowed: 'mist', fused: 'bomb', exhausted: 'heart', greedy: 'pouch', supplied: 'bag', led: 'group', hallowed: 'sigil', well_armed: 'sword', gnawing: 'fang',
  crushing: 'snap', furious: 'burst', calling: 'loud', harrying: 'delay', foul: 'skull', underfoot: 'swap', poised: 'wait', charged: 'bolt', off_target: 'miss', untouched: 'heart', watched: 'totem', emboldened: 'up', collared: 'collar', riled: 'paw', dug_in: 'shield', unrelenting: 'loop',
  looming: 'eye', surging: 'wave', waterfed: 'rain', grasping: 'held', stoked: 'flame', scorching: 'flame', on_spikes: 'spring', on_loose_floor: 'spring', on_tripwire: 'spring', arriving_tired: 'pip', heavy_silence: 'hush', long_windup: 'wait', on_edge: 'whet', blood_in_the_air: 'blood', full_of_breath: 'breath', patient: 'wait', bloodthirsty: 'blood',
}

const CARD_ART = {
  flurry_of_blows: 'flurry', dazing_headbutt: 'dazing', push_kick: 'pushkick', fake_out: 'fakeout', hammer_fist: 'hammer', wild_swing: 'wildswing', shoulder_barge: 'barge', kick_dirt: 'dirt', steady_breath: 'steady', quick_thinking: 'quick',
  spike_pit: 'pit', loose_board: 'board', trip_line: 'wire', worn_out: 'wornout', well_rested: 'rested',
}
const PLAIN = 'punch roundhouse headbutt brace guard hunker feint lunge jab slip sidestep weave breather uppercut haymaker throw shove haul lightning totem rain spike trapdoor snare fumble daze strain trip grit'
const HUES = { attack: '#b8372b', defend: '#24599b', trick: '#a4620f', storm: '#1c6a75', ground: '#55506f', junk: '#3a2147', item: '#4d6b45' }

// An item, the colours it's made of, and the symbol that it's cut from.
const ITEMS = { potion: ['flask', '#6fd673'], strong_potion: ['flask', '#9be86f'], best_potion: ['flask', '#ffe08a'], waterskin: ['skin', '#d99a5b'], knife: ['knife', '#dfe3f2'], bomb: ['bomb', '#8d8fae'], fireball: ['flame', '#ff8a2e'], rope: ['rope', '#dcc9a2'], flash_powder: ['powder', '#ffe0a0'], oil: ['oil', '#c98a3a'], bandage: ['bandage', '#f4e8cf'], water_flask: ['flask', '#86e0e6'], fused_bomb: ['bomb', '#ff9560'], healing_flask: ['flask', '#ff9385'] }
const thing = (id, fill, cut) => `<g transform="translate(5 7)" style="color:${K};--cut:${K}">${ICONS[id]}</g><g style="color:${fill};--cut:${cut}">${ICONS[id]}</g>`

const TOOLS = { ...ITEMS, lure: ['lure', '#e0b050'], sword: ['sword', '#dfe3f2'], holy: ['sigil', '#ffe08a'] }
const BOARD = {
  heavy_silence: ROOMS.silence, blood_in_the_air: ROOMS.blood, thin_air: ROOMS.thin_air, spike_trap: ROOMS.spikes, loose_floor: ROOMS.loose, tripwire: ROOMS.wire, unknown_memory: ROOMS.memory, chest: ROOMS.chest, quiet_corner: ROOMS.quiet, coffin: ROOMS.coffin, prisoner: ROOMS.prisoner,
  trinket: () => glow(200, 130, 130, .5) + P('#6b4526', '140,150 260,146 264,178 136,178') + P('#94643a', '140,150 260,146 258,156 142,160') + `<g transform="translate(164 72) scale(1.15)" style="color:#ffc85a;--cut:#8a4a1a">${ICONS.keepsake}</g>`,
  hoard: () => glow(200, 130, 190, .6) + P('#e0b050', '70,178 110,140 160,150 200,112 246,146 292,136 334,178') + P('#ffc85a', '70,178 110,140 160,150 150,178', '200,112 246,146 230,178 190,178') + P('#fff0c4', '196,118 206,120 200,128', '120,150 130,150 126,158', '270,150 280,152 274,160') + `<g transform="translate(116 84) scale(.9)" style="color:#c9cbe0;--cut:${K}">${ICONS.sword}</g>` + `<g transform="translate(236 92) scale(.8)" style="color:#bfe9f2;--cut:#5a9fc0">${ICONS.pip}</g>`,
  collar: () => glow(200, 120, 140, .35) + `<g transform="translate(142 56) scale(1.8)" style="color:#d96bf5;--cut:${K}">${ICONS.collar}</g>`,
  standing_totem: () => glow(200, 90, 150, .3) + `<g transform="translate(136 46) scale(2.06)" style="color:#c98a4a;--cut:${K}">${ICONS.totem}</g>`,
}
const KINDS = { empty: 'empty', monster: 'monster', keeper: 'monster', terrain: 'terrain', prize: 'prize', treasure: 'prize', event: 'event' }

// Frames, from the outlines in kit.css.
const FRAMES = { attack: 'attack', defend: 'defend', trick: 'trick', storm: 'storm', ground: 'ground', junk: 'junk', item: 'tool', monster: 'monster', keeper: 'monster', terrain: 'terrain', prize: 'prize', treasure: 'prize', event: 'happening', tool: 'tool' }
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
  await save(`people/${id}/puppet.json`, { ...rest, ...(id === 'pip' ? { poses: PIP_POSES } : {}), scale: FINE, bones: { hips: { on: '', at: [150, 220] }, ...joints }, parts })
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
  async symbols() {
    for (const [means, id] of Object.entries(SYMBOLS)) await mask(`symbols/${means}.png`, ICONS[id])
    for (const id of new Set([...SAME.split(' '), ...OURS.split(' ')])) await mask(`symbols/${id}.png`, ICONS[id])
    await mask('symbols/menu.png', MENU)
    for (const [aura, id] of Object.entries(COINS)) await mask(`coins/${aura}.png`, ICONS[id])
    for (const [id, [icon, fill]] of Object.entries(TOOLS)) await save(`items/${id}.png`, await paint(wrap(thing(icon, fill, K), [-4, -4, 76, 76], 3)))
  },
  async cards() {
    const picture = async (id, inside, hue) => save(`cards/${id}.png`, await paint(wrap(inside, [0, 0, 206, 142], 2.5, { cut: hue, hue })))
    const kindOf = id => ({ steady: 'trick', dirt: 'trick', barge: 'attack', wildswing: 'attack' })[id]
    for (const [id, art] of [...PLAIN.split(' ').map(id => [id, id]), ...Object.entries(CARD_ART)]) {
      const known = Object.values(CARDS).find(c => c.art === art), hue = HUES[kindOf(art) ?? known?.kind] ?? HUES.ground
      await picture(id, PICTURES[art](), hue)
    }
    await picture('wide_kick', PICTURES.roundhouse(), HUES.attack)
    for (const [id, [icon, fill]] of Object.entries(ITEMS)) await picture(id, rays(103, 76, '#ffffff16') + floor() + `<g transform="translate(56 18) scale(1.5)">${thing(icon, fill, HUES.item)}</g>`, HUES.item)
    for (const kind of Object.keys(FRAMES)) await frame(kind)
  },
  async placed() {
    for (const [id, draw] of Object.entries(PLACED)) await save(`placed/${id}.png`, await paint(wrap(draw(), [0, -20, 240, 240], 2)))
  },
  async rooms() {
    for (const [id, draw] of Object.entries(BOARD)) await save(`board/${id}.png`, await paint(wrap(draw(), [0, 0, 400, 206], 2)))
    for (const [id, [icon, fill]] of Object.entries(TOOLS)) await save(`board/${id}.png`, await paint(wrap(`<g transform="translate(152 44) scale(1.6)">${thing(icon, fill, '#4d6b45')}</g>`, [0, 0, 400, 206], 2)))
    for (const [kind, wall] of Object.entries(KINDS)) {
      const [fill, brick] = WALL[wall]
      await save(`rooms/${kind}.png`, await paint(wrap(P(fill, '0,0 400,0 400,206 0,206') + rough(bricks(brick, [[30, 34, 60, 20], [120, 62, 60, 20], [300, 30, 64, 20], [250, 88, 56, 20], [40, 110, 60, 20], [340, 120, 56, 20], [170, 24, 50, 18]])) + P(K + '99', '0,178 400,178 400,206 0,206') + P(kind === 'empty' ? '#3a3260' : '#8f8bc044', '0,178 400,178 400,183 0,183'), [0, 0, 400, 206], 2, { rough: false })))
    }
    await save('rooms/wall.png', await paint(wrap(P(K, '21,0 39,0 39,92 21,92', '21,90 39,90 39,100 21,100'), [0, 0, 60, 206], 2)))
    await save('rooms/broken.png', await paint(wrap(P(K, '17,0 43,0 39,20 21,20', '22,178 39,178 34,168 27,171') + P('#8f8bc0', '4,178 14,170 22,178', '40,178 50,166 57,178'), [0, 0, 60, 206], 2)))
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
  async things() {
    await save('stops/knife.png', await paint(wrap(`<g style="color:#fff;--cut:#777">${ICONS.knife}</g>`, [-4, -4, 72, 72], 5)))
    await save('stops/camp.png', await paint(wrap(P('#6b4526', '330,224 560,212 566,256 330,260') + P('#94643a', '330,224 560,212 560,224 330,236') + `<g transform="translate(10 40) scale(3.5)" style="color:#ffb445;--cut:#7a3a10">${ICONS.camp}</g>`, [0, 0, 580, 280], 2)))
    await save('stops/vault.png', await paint(wrap(arch(300, 552, 520, 520, '#0f2032') + arch(300, 552, 440, 456, '#6c6a86') + arch(282, 552, 380, 420, '#8d8fae') + P('#45435e', '80,280 520,270 520,306 80,316', '80,440 520,432 520,466 80,474') + C('#e0b050', [112, 298, 11], [488, 288, 11], [112, 458, 11], [488, 450, 11]) + `<g transform="translate(204 260) scale(3)" style="color:#ffc85a;--cut:#120d1d">${ICONS.vault}</g>`, [0, 0, 600, 570], 2)))
    await save('stops/crypt.png', await paint(wrap(arch(300, 552, 520, 480, '#120d1d') + arch(300, 552, 440, 420, '#2b2549') + P('#6c6a86', '60,190 300,60 540,190 540,226 60,226') + P('#8d8fae', '60,190 300,60 310,64 100,196 100,226 60,226') + P('#6c6a86', '96,226 146,226 146,552 96,552', '454,226 504,226 504,552 454,552') + P('#8d8fae', '96,226 114,226 114,552 96,552', '454,226 472,226 472,552 454,552') + `<g transform="translate(220 290) scale(2.5)" style="color:#ff5a45;--cut:#120d1d">${ICONS.skull}</g>`, [0, 0, 600, 570], 2)))
    await save('stops/lamp.png', await paint(wrap(lamp(60, 420), [0, 0, 120, 500], 2)))
    await save('people/you.json', { clips: YOUR_CLIPS })
    await save('people/foe.json', { poses: FOE_POSES, clips: FOE_CLIPS })
    await marta()
  },
  async people() { await everyone(Object.keys(PUPPETS).slice(0, 12)) },
  async more() { await everyone(Object.keys(PUPPETS).slice(12)) },
}
const job = new URLSearchParams(location.search).get('job')
JOBS[job]().then(() => fetch(`/done?job=${job}`), e => fetch(`/done?job=${job}&wrong=${encodeURIComponent(e.stack)}`))
