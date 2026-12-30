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
const SAME = 'then or no sweep twice heal hurt delay miss dodge push drag swap step retreat summon breath lock start card draw bonus find clear drop chain held camp stairs collar star fragment imbue forget die'
// Symbols that only the client needs.
const OURS = 'heart loud vault crypt chest event memory keepsake bag tool door skull fang pip shield burst scroll drum merchant unknown'
const MENU = ink('M6 12H58V20H6ZM6 28H58V36H6ZM6 44H58V52H6Z')

// Cards that are out of the game until they have a new design. Take one out of here to build its picture again.
const WITHDRAWN = ['keen_eye', 'snap', 'shelter', 'swoop', 'stand_together']

const COINS = {
  bleeding: 'blood', burning: 'flame', poison: 'skull', torment: 'hex', blinded: 'blind', stunned: 'spiral', interrupted: 'crack', howling: 'loud', immobilized: 'knot', vulnerability: 'tilt', weaken: 'dull',
  fierce: 'sword', mending: 'needle', aegis: 'aegis', alacrity: 'haste', protection: 'plate', stability: 'anchor', leech: 'leech', thorns: 'thorns',
  one_two: 'twice',
  guard: 'shield', undying: 'rise', calling: 'loud', gnawing: 'fang', crushing: 'snap', harrying: 'delay', grasping: 'held',
  caught_breath: 'sun',
  wolf: 'wolf', bear: 'bear', hawk: 'hawk', gripped: 'bear', bitten: 'wolf', shadowed: 'hawk', gripped_copy: 'bear', bitten_copy: 'wolf',
  desperate: 'spark', bedraggled: 'crack', unleashed: 'eye',
  barbed: 'knuckles', weathered: 'cloak', steadfast: 'shield', dread: 'horn', terror: 'horn', weighty: 'bracers', grudging: 'cuirass', grudge: 'fist', bottling: 'cuirass', bottled: 'pouch', herding: 'crook', round_up: 'group',
}

// Auras that players never get. These go in scenarios/look, so they don't ship with the game.
const DEBUG_COINS = { debug_wolf: 'wolf', debug_bear: 'bear', debug_hawk: 'hawk',
  debug_gripped: 'bear', debug_bitten: 'wolf', debug_shadowed: 'hawk',
  debug_bear_back: 'bear', debug_wolf_back: 'wolf', debug_hawk_back: 'hawk' }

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
// A card is dark, so the fight stands out more than your hand. Its name is on a band in the colour of its kind. A band
// that isn't here is the same colour as behind the picture, because it's dark enough to read a name on already.
const CARD = { face: '#14110f', edge: '#8b7d60', gap: '#0b090c' }, JUNK = '#1d1522'
const BANDS = { attack: '#8c2317', defend: '#285a84', trick: '#7d4c10', storm: '#1c5a62', item: '#3d5836', tool: '#3d5836', prize: '#74510e', treasure: '#74510e' }
async function frame(kind) {
  const { points, hue } = outline(FRAMES[kind]), box = [0, 0, 220, 312]
  const band = BANDS[kind] ?? hue, face = shape(points, 7, 7, 206, 298, kind === 'junk' ? JUNK : CARD.face)
  const draw = inside => paint(wrap(inside, box, 2, { rough: false }))
  const inner = await draw(face + `<g>${P(hue, '0,0 220,0 220,149 0,149')}${P(CARD.gap, '0,146 220,146 220,182 0,182')}${P(band, '0,150 220,150 220,178 0,178')}</g>`), window = await draw(shape(points, 7, 7, 206, 298, '#fff'))
  const clip = inner.getContext('2d')
  clip.globalCompositeOperation = 'destination-in'
  clip.drawImage(window, 0, 0)
  const whole = await draw(shape(points, 0, 0, 220, 312, CARD.gap) + shape(points, 4, 4, 212, 304, CARD.edge))
  whole.getContext('2d').drawImage(inner, 0, 0)
  await save(`frames/${kind}.png`, whole)
  await save(`frames/${kind}-window.png`, window)
  await save(`frames/${kind}-shadow.png`, await draw(shape(points, 0, 0, 220, 312, '#fff')))
}

const EVERYWHERE = [-260, -260, 760, 700], FINE = 2
async function each(make, ids) {
  const wrong = []
  for (const id of ids) await make(id).catch(e => wrong.push(e.message))
  if (wrong.length) throw new Error(wrong.join('\n'))
}
// Someone in the game, cut into parts, and the joints between them. fine is how many dots there are to a unit.
const INK_FEET = [500, 960], INK_TOP = 220
function cutUp(id, fine, open = false) {
  const { bones, stance = {}, size = 1, fall } = INKED[id], SMALL = .4 * size, game = ([x, y]) => [150 + (x - INK_FEET[0]) * SMALL, 350 + (y - INK_FEET[1]) * SMALL]
  const at = b => new DOMPoint(...game(bones[b].slice(1))), moves = {}
  // How each bone gets from the way it's inked to the old stance, with everything it hangs from.
  const move = b => {
    if (moves[b]) return moves[b]
    const on = bones[b][0], { x, y } = at(b), by = (stance[b] ?? 0) - (stance[on] ?? 0)
    return moves[b] = (on ? move(on) : new DOMMatrix()).translate(x, y).rotate(by).translate(-x, -y)
  }
  const [x0, y0, w, h] = EVERYWHERE, page = new DOMMatrix().scale(fine).translate(-x0, -y0)
  const cut = { w: w * fine, h: h * fine, moved: b => { if (!bones[b]) throw new Error(`${id} has no bone called ${b}`); return page.multiply(move(b)).translate(150, 350).scale(SMALL).translate(-INK_FEET[0], -INK_FEET[1] - INK_TOP) } }
  // A spell can stay attached as the hand closes. Its pin moves with the new drawing.
  const joints = Object.fromEntries(Object.entries(bones).map(([b, [on, x, y, closed]]) => {
    const place = point => {
      const p = (on ? move(on) : new DOMMatrix()).transformPoint(new DOMPoint(...game(point)))
      return [round(p.x), round(p.y)]
    }
    return [b, { on, at: place([x, y]), closed: closed && place(closed) }]
  }))
  return { joints, pieces: WHO[id]({ cut, open }).pieces({ fall }) }
}
// A picture for each part of someone, and how the parts fit together.
async function inked(id) {
  const { bones, stance, poses, size, fall, hand, ...rest } = INKED[id], { joints, pieces } = cutUp(id, FINE), [x0, y0] = EVERYWHERE, parts = []
  // Keep the two drawings at the same depth. Bake them separately so the seeded ink on other parts stays identical.
  const layer = async ({ bone, c }, file, grip) => {
    const { cut: picture, x, y } = trim(c)
    await save(`people/${id}/${file}`, picture)
    parts.push({ bone, file, x: x / FINE + x0, y: y / FINE + y0, hand: grip })
  }
  for (const [i, part] of pieces.entries()) {
    const changes = part.bone === hand
    await layer(part, `${String(i).padStart(2, '0')}-${part.bone}.png`, changes ? 'closed' : undefined)
    if (changes) await layer(cutUp(id, FINE, true).pieces[i], 'open.png', 'open')
  }
  await save(`people/${id}/puppet.json`, { ...rest, ...(poses ? { poses: poses() } : {}), scale: FINE, bones: joints, parts })
}

// Someone in one of their poses, put together the way look/puppet.go does it. It says where each of their joints is.
const CARD_FINE = 2.5, sitters = {}
function posed(id, pose) {
  const { joints, pieces } = sitters[id] ??= cutUp(id, CARD_FINE), { poses, lean = 1 } = INKED[id], turns = typeof pose === 'string' ? poses()[pose] : pose
  if (!turns) throw new Error(`${id} has no pose called ${pose}`)
  const [x0, y0, w, h] = EVERYWHERE, places = {}, c = new OffscreenCanvas(w * CARD_FINE, h * CARD_FINE), g = c.getContext('2d')
  const place = b => {
    if (places[b]) return places[b]
    const { on, at: [x, y] } = joints[b]
    return places[b] = on ? place(on).translate(x, y).rotate((turns[b] ?? 0) * (b === 'chest' ? lean : 1)).translate(-x, -y) : new DOMMatrix().translate(...turns.hips ?? [0, 0])
  }
  for (const { bone, c: part } of pieces) {
    g.setTransform(new DOMMatrix().scale(CARD_FINE).translate(-x0, -y0).multiply(place(bone)))
    g.drawImage(part, x0, y0, w, h)
  }
  return { c, k: CARD_FINE, joints: Object.fromEntries(Object.entries(joints).map(([b, { at }]) => { const p = place(b).transformPoint(new DOMPoint(...at)); return [b, [p.x - x0, p.y - y0]] })) }
}

const HALL = 4 / 3 // dots to a unit, for a whole screen

const JOBS = {
  // What you've equipped.
  async equipment() { await each(async id => save(`items/${id}.png`, itemArt(id, 2.28)), Object.keys(ITEM_ART)) },
  async symbols() {
    for (const [means, id] of Object.entries(SYMBOLS)) await mask(`symbols/${means}.png`, ICONS[id])
    for (const id of new Set([...SAME.split(' '), ...OURS.split(' ')])) await mask(`symbols/${id}.png`, ICONS[id])
    await mask('symbols/menu.png', MENU)
    for (const [aura, id] of Object.entries(COINS)) await mask(`coins/${aura}.png`, ICONS[id])
  },
  // The heads that hover over whoever a Shaman haunts.
  async spirits() { await each(async name => save(`effects/${name}.png`, spiritArt(name)), Object.keys(SPIRIT_ART)) },
  async debug() {
    for (const [aura, id] of Object.entries(DEBUG_COINS)) await mask(`debug/coins/${aura}.png`, ICONS[id])
    await each(async name => save(`debug/effects/debug_${name}.png`, spiritArt(name)), Object.keys(SPIRIT_ART))
  },
  async cards() {
    for (const kind of Object.keys(FRAMES)) await frame(kind)
    await each(async id => save(`cards/${id}.png`, cardArt(id, CARD_FINE, posed)), Object.keys(CARD_ART).filter(id => !WITHDRAWN.includes(id)))
  },
  async missing() { await save('no-picture.png', await paint(wrap(NO_PICTURE(), [0, 0, 206, 142], 2.5))) },
  // The cards that stay in the line.
  async placed() { await each(async id => save(`placed/${id}.png`, placedArt(id, 2)), Object.keys(PLACED_ART)) },
  async things() {
    await save('stops/knife.png', await paint(wrap(`<g style="color:#fff;--cut:#777">${ICONS.knife}</g>`, [-4, -4, 72, 72], 5)))
    await save('people/foe.json', { poses: FOE_POSES, clips: FOE_CLIPS })
  },
  // Everyone, and the halls you fight in, in ink.
  async inked() { await each(inked, Object.keys(INKED).slice(0, 13)) },
  async inked_too() { await each(inked, Object.keys(INKED).slice(13)) },
  // Everywhere else.
  async inked_places() { await each(async name => save(`${name}.png`, place(name)), Object.keys(SCENES)) },
  async inked_halls() {
    for (const place of Object.keys(PLACES)) {
      const c = new OffscreenCanvas(1920 * HALL, 1080 * HALL), g = c.getContext('2d')
      g.scale(HALL, HALL)
      vault(g, { place, feet: 696, sides: [.5, .95], low: 786 })
      await save(`halls/${place}.png`, c)
    }
  },
}
const job = new URLSearchParams(location.search).get('job')
JOBS[job]().then(() => fetch(`/done?job=${job}`), e => fetch(`/done?job=${job}&wrong=${encodeURIComponent(e.stack)}`))
