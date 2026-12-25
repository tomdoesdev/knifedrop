// Turns a card's Lua into a line of symbols, with nothing written by hand for any one card.
// It reads just enough Lua for the mockups. The real game would do this in Go, where the
// file has already been read. docs/look/building.md explains it.

// What a deed means, as symbols. Who it's for decides which line it goes on.
const DEEDS = {
  damage: (n, times) => ({ to: 'them', say: `${n} knife${times ? ` x${times}` : ''}` }),
  sweep: n => ({ to: 'them', say: `${n} sweep` }),
  push: () => ({ to: 'them', say: 'push' }),
  drag: () => ({ to: 'them', say: 'drag' }),
  delay: () => ({ to: 'them', say: 'delay' }),
  step_past: () => ({ to: 'them', say: 'swap' }),
  apply: id => AURAS[id].misses ? { to: 'them', say: `miss > ${AURAS[id].misses} knife` } : { to: 'them', say: coinFor(id), coin: true },
  apply_all: id => ({ to: 'all', say: coinFor(id), coin: true }),
  gain: id => ({ to: 'you', say: coinFor(id, true), coin: true }),
  block: n => ({ to: 'you', say: `${n} shield` }),
  heal: n => ({ to: 'you', say: `${n} heal` }),
  recover: n => ({ to: 'you', say: `${n} breath` }),
  tire: n => ({ to: 'you', say: `${n} pip` }),
  draw: n => ({ to: 'you', say: n > 1 ? `${n} draw` : 'draw' }),
  draw_bonus: n => ({ to: 'you', say: n > 1 ? `${n} bonus` : 'bonus' }),
  set_up: n => [{ to: 'you', say: 'bonus' }, { to: 'you', say: `attackcard > -${n} pip` }],
  end_turn: () => ({ to: 'you', say: 'endturn' }), discard: () => ({ to: 'you', say: 'drop' }),
  hurt: n => ({ to: 'you', say: `${n} hurt` }),
  threat: n => ({ to: 'you', say: `${n} eye` }),
}
// How an aura looks as a coin. The numbers come from auras.lua, and only the symbol is here.
const AURAS = {
  off_balance: { icon: 'tilt', n: 3 }, dazed: { icon: 'spiral' }, tangled: { icon: 'knot' }, blinded: { icon: 'blind' },
  burning: { icon: 'flame', n: 2, lasts: 3 }, bleeding: { icon: 'blood', n: 2, lasts: 2 }, drenched: { icon: 'wave', n: 2, lasts: 2 },
  sharpened: { icon: 'whet', n: 2, good: true }, weaving: { icon: 'weave', good: true }, off_target: { icon: 'miss', misses: 4 },
}
const coinFor = (id, mine) => { const a = AURAS[id]; return `@${a.good ? '+' : ''}${a.icon}${a.n || a.lasts ? `:${a.n ?? ''}` : ''}${a.lasts ? `:${a.lasts}` : ''}` }

// One deed after another. Whatever's done to them shares a line, a coin starts a new one,
// and so does each thing that's for you.
function linesFor(deeds) {
  const lines = []
  let open = false
  for (const d of deeds) {
    if (open && d.to === 'them' && !d.coin) lines[lines.length - 1] += ` ${d.say}`
    else lines.push(d.say)
    open = d.to === 'them' && !d.coin
  }
  return lines
}
const oneLine = deeds => deeds.map(d => d.say).join(' ')

// "damage(3), delay(), block(3)" as a list of what it means.
const readDeeds = text => [...text.matchAll(/(\w+)\(([^)]*)\)/g)].flatMap(([, name, args]) => {
  if (!DEEDS[name]) throw new Error(`there's no symbol for ${name}()`)
  return DEEDS[name](...args.split(',').map(a => a.trim().replace(/"/g, '')).filter(Boolean))
})
const listIn = (lua, field) => { const m = lua.match(new RegExp(`\\b${field}\\s*=\\s*\\{([\\s\\S]*?)\\}`)); return m && readDeeds(m[1]) }
const wordIn = (lua, field) => lua.match(new RegExp(`\\b${field}\\s*=\\s*"?([\\w ?']+)"?`))?.[1].trim()

const HUES = { shaman: ['lightning', 'totem', 'rain'] }
function compose(lua) {
  const id = wordIn(lua, 'id'), name = wordIn(lua, 'name'), cost = wordIn(lua, 'cost'), range = lua.match(/\brange = \{ (\d), (\d) \}/), near = listIn(lua, 'in_range')
  const use = listIn(lua, 'on_use'), spring = listIn(lua, 'on_spring'), caught = listIn(lua, 'on_caught'), strike = listIn(lua, 'on_strike'), turn = listIn(lua, 'on_turn'), wait = listIn(lua, 'on_wait')
  const clear = lua.match(/\bclear = \{ (\w+) = (\d+) \}/), choose = lua.match(/\bchoose = \{ find = (\d+), heal = (\d+) \}/), stuck = /\bstuck = true/.test(lua)
  const does = [
    ...(use ? linesFor(use) : []), ...(near ? [`target > ${oneLine(near)}`] : []), ...(spring ? [`spring > ${oneLine(spring)}`] : []), ...(caught ? [`held > ${oneLine(caught)}`] : []),
    ...(strike ? [`wait > ${oneLine(strike)}`] : []), ...(turn ? [`loop > ${oneLine(turn)}`] : []),
    ...(/\bno_breath = true/.test(lua) ? ['no breath'] : []), ...(wait ? [`endturn > ${oneLine(wait)}`] : []), ...(stuck ? ['camp > clear'] : []),
    ...(clear ? [`${clear[2]} ${clear[1] === 'attacks' ? 'attackcard' : 'card'} > clear`] : []), ...(choose ? [`${choose[1]} find or ${choose[2]} heal`] : []),
  ]
  const evades = /misses|step_past|off_target/.test(lua), hits = use?.some(d => /knife|sweep/.test(d.say) && !/miss/.test(d.say))
  const kind = clear || stuck || caught ? 'junk' : /\bground = true/.test(lua) ? 'ground' : HUES.shaman.includes(id) ? 'storm' : hits ? 'attack'
    : evades || use?.some(d => /shield|weave/.test(d.say)) ? 'defend' : 'trick'
  return {
    id, name, kind, do: does, cost: cost === undefined ? undefined : +cost, corner: /\bloud = true/.test(lua) ? 'loud' : undefined,
    range: use?.some(d => d.to === 'all') ? 'all' : range ? `${range[1]}-${range[2]}` : null,
  }
}
if (typeof module !== 'undefined') module.exports = { compose, AURAS }
