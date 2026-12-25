// The board, when you aren't fighting. Like the rest of the page, this only draws what the
// server says, and sends back what you chose. You plan with cards. Once you set off,
// each floor turns into a corridor of rooms, and you watch yourself walk through it.
import { el, button } from './el.js'
import { sprite } from './sprites.js'
import { room } from './room.js'
import { showMap, legend, onTheWay } from './map.js'

const LINK = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" aria-hidden="true"><path d="M10 14a4.5 4.5 0 0 0 6.4 0l3-3a4.5 4.5 0 0 0-6.4-6.4l-1 1"/><path d="M14 10a4.5 4.5 0 0 0-6.4 0l-3 3a4.5 4.5 0 0 0 6.4 6.4l1-1"/></svg>'

const ref = c => `${c.id}#${c.num}`
let picked = null // the number of the card you've picked up
let mapOpen = false // while you set out the board. It's always there when you choose a path

export const toggleMap = () => { mapOpen = !mapOpen }

// The stairs at each end, which are half as wide as a room.
function end(dungeon, way) {
  const c = room(dungeon, null, { width: 24 })
  const pen = c.getContext('2d')
  for (let i = 0; i < 6; i++) {
    pen.fillStyle = i % 2 ? '#4b6266' : '#3d5257'
    if (way === 'in') pen.fillRect(0, 20 + i * 4, 4 + i * 2, 4)
    else { pen.fillStyle = `rgb(3 8 8 / ${i * .18})`; pen.fillRect(i * 4, 10 + i, 4, 34 - i) }
  }
  return el('div', 'end', c)
}

function hero(who) {
  const c = el('canvas', 'hero')
  c.width = c.height = 12
  c.getContext('2d').drawImage(sprite(who), 0, 0)
  return c
}

// Which floor a place is on, from 0, and how far along it is, from 1. You're before the
// first place when you haven't set off, and after the last once you've left.
const floorOf = (row, at) => Math.max(0, Math.min(row.floors, Math.ceil(at / row.wide)) - 1)
const along = (row, at) => at - floorOf(row, at) * row.wide

// corridor is one floor as rooms, seen from the side.
function corridor(row, who, spot = p => p, floor = floorOf(row, row.at)) {
  const start = floor * row.wide
  const spots = row.places.slice(start, start + row.wide).map((p, on) => [p, start + on]).map(([p, i]) => spot(el('div', 'spot' + (row.at > i + 1 ? ' done' : row.at === i + 1 ? ' here' : ''), room(row.id, p)), p, i + 1))
  const strip = el('div', 'strip', end(row.id, 'in'), ...spots, end(row.id, 'out'), floor === floorOf(row, row.at) ? hero(who) : '')
  stand(strip, row.wide, along(row, row.at))
  const c = el('div', 'corridor', strip, el('span', 'floor', `Floor ${floor + 1} of ${row.floors}`))
  c.style.setProperty('--rooms', row.wide)
  return c
}

// journey is the corridor only to look at, for while you're in a fight.
export const journey = (row, who) => corridor(row, who)

const label = p => {
  const c = p.card
  return el('div', `name ${c?.kind ?? ''}`, c?.name ?? '', ...(c?.tools ?? []).map(t => el('small', '', `with ${t.name}`)), c?.given ? el('small', '', `keeping ${c.given.name}`) : '')
}

const labelled = (spot, p) => (spot.append(label(p)), spot)

// setOut swaps your cards for the rooms they've become, before you take a step.
export async function setOut(into, row, who, beat) {
  into.replaceChildren(corridor(row, who, labelled))
  into.classList.add('setout')
  await beat(1100)
  into.classList.remove('setout')
}

// stand puts your hero in one of the rooms on a floor, counting from 1, and points the
// camera at them. There are half rooms at both ends, so it's one room longer.
function stand(strip, rooms, at) {
  const x = at < 1 ? .12 : at > rooms ? rooms + .6 : at - .5 + .06
  strip.style.setProperty('--x', x / (rooms + 1))
}

const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches

// walk takes your hero along the corridor that's on the page now, and down the stairs to
// any floor after it. After the last room, they leave by the stairs. beat waits, but can
// be hurried.
export async function walk(into, row, who, to, beat) {
  if (!into.querySelector('.strip') || row.at === to || still()) return
  const last = floorOf(row, to)
  let from = along(row, row.at)
  for (let floor = floorOf(row, row.at); floor <= last; floor++, from = 0) {
    if (floor > floorOf(row, row.at)) into.querySelector('.corridor').replaceWith(corridor({ ...row, at: floor * row.wide }, who, labelled, floor))
    await stroll(into.querySelector('.strip'), row.wide, from, floor < last ? row.wide + 1 : along(row, to), beat)
  }
}

// stroll is walking along one floor.
async function stroll(strip, rooms, from, to, beat) {
  const time = Math.min(2600, 750 * (to - from))
  strip.classList.add('close', 'walking')
  stand(strip, rooms, from)
  strip.getBoundingClientRect() // so it starts from where it was
  strip.style.setProperty('--time', `${time}ms`)
  stand(strip, rooms, to)
  await beat(time)
}

// Both previews use the totals from the simulated walk, including any
// victories that have already left loot on the board.
const reward = p => p.gives.length ? `${p.danger} danger: ${p.gives.join(', ')}` : 'Touches no fights'
const risk = f => f.danger ? ` · ${f.danger} danger · ${f.tired ? 'arrive tired' : f.rested ? 'arrive rested' : 'fresh'}` : ''

const marks = o => `${o.good} of ${o.marks} marks are good`

const signed = (n, what) => `${n > 0 ? '+' : ''}${n} ${what}`

// showRow draws everything. send is how to give a command, and choices is whatever
// else you could do, such as setting off. While you walk, news is what just happened,
// changes is what it did to you, and stop makes you wait where you are. found is the cards
// in an unknown memory, already drawn.
export function showRow(into, row, { send, error, choices, who, news, changes, stop, found }) {
  const cards = [...row.hand, ...row.belt.filter(Boolean), ...row.places.map(p => p.card).filter(Boolean)]
  const held = cards.find(c => c.num === picked)
  if (!held) picked = null
  const walking = ['walk', 'choose'].includes(row.phase)
  const routing = row.phase === 'map'
  const again = () => walking ? stop(true) : showRow(into, row, { send, error, choices, who, news, changes, stop, found })
  const pick = c => {
    picked = picked === c.num || !(c.fits.length || c.canBack || c.canGive || c.canBuckle) ? null : c.num
    again()
  }
  const put = (num, place) => {
    const c = cards.find(c => c.num === num)
    picked = null
    if (c?.fits.includes(place)) send({ put: ref(c), in: place })
    else again()
  }
  const act = (line) => { picked = null; send(line) }

  // Anything can be dragged, or picked up with a click and put down with another.
  const face = (c, cls = '') => {
    const kind = [c.fixed && 'fixed', c.forced && "the dungeon's", c.kind].filter(Boolean).join(' ')
    const b = button(`delve ${c.kind} ${cls}${c.fixed ? ' fixed' : ''}${c.forced ? ' forced' : ''}${picked === c.num ? ' picked' : ''}`, () => pick(c),
      el('strong', '', c.name), el('span', 'kind', `${kind}, level ${c.level}`),
      el('span', '', c.text),
      el('span', 'foot', c.grows && row.hand.includes(c) && c.level < 3 ? `Grows each ${c.grows} you hold it` : c.uses ? `${c.uses} left` : c.forced ? `${c.floor ? `It stays on floor ${c.floor}, and you` : 'You'} can't leave it out` : ''))
    b.draggable = c.fits.length > 0
    b.ondragstart = e => { picked = c.num; e.dataTransfer.setData('text', String(c.num)); setTimeout(again) }
    b.ondragend = () => { if (picked === c.num) { picked = null; again() } }
    return b
  }
  const drops = (e, ok, onto) => {
    if (!ok) return e
    e.ondragover = ev => ev.preventDefault()
    e.ondrop = ev => { ev.preventDefault(); onto(Number(ev.dataTransfer.getData('text')) || picked) }
    return e
  }

  const link = (how, cls = '') => {
    if (!how) return ''
    const e = el('span', `link ${how}${cls}`)
    e.innerHTML = LINK
    e.title = how === 'fight' ? 'These fight together' : 'One of these affects the other'
    return e
  }
  // Point at a card to see what it touches, or hold one over a place to see
  // what it would touch there. The server says what that is.
  const touching = (e, n, c) => {
    const near = (held ?? c)?.reaches?.[n - 1]
    if (!near) return e
    const light = on => () => near.forEach(at => e.parentElement?.querySelectorAll('.place')[at - 1].classList.toggle('touched', on))
    e.onmouseenter = e.ondragenter = light(true)
    e.onmouseleave = e.ondrop = light(false)
    e.ondragleave = ev => e.contains(ev.relatedTarget) || light(false)()
    e.addEventListener('focusin', light(true))
    e.addEventListener('focusout', light(false))
    return e
  }
  const place = (p, i) => {
    const n = i + 1, c = p.card, fits = held?.fits.includes(n)
    const prize = row.ahead.prizes.find(p => p.place === n), odds = row.ahead.odds.find(o => o.place === n)
    const inside = []
    if (c) {
      inside.push(face(c), ...[...c.tools, ...c.pile, ...(c.given ? [c.given] : [])].map(t => {
        const chip = button('chip', () => act({ back: ref(t) }), t === c.given ? `keeping ${t.name}` : t.kind === 'tool' ? t.name : `with ${t.name}`, t.level > 1 ? ` ${t.level}` : '')
        chip.disabled = !t.canBack
        chip.title = t.canBack ? `Take it back. ${t.text}` : t.text
        return chip
      }))
      if (prize) inside[0].append(el('strong', 'payout', reward(prize)))
      if (odds) inside[0].append(el('strong', 'payout', marks(odds)))
      if (fits) inside[0].onclick = () => put(picked, n)
    } else {
      inside.push(button(`none${p.rest ? ' rest' : ''}`, () => fits && put(picked, n), String(n), p.rest ? el('span', '', p.rest) : ''))
      inside[0].disabled = !fits
    }
    inside[0].setAttribute('aria-label', `Place ${n}: ${c?.name ?? 'empty'}${p.rest ? `. ${p.rest}` : ''}${prize ? ', ' + reward(prize) : ''}${odds ? ', ' + marks(odds) : ''}`)
    const e = touching(el('div', 'place' + (fits ? ' fits' : ''), ...inside, link(p.link), link(p.above, ' above')), n, c)
    return drops(e, fits, num => put(num, n))
  }

  // What a floor asks for goes just above it. While you plan, it changes as you move cards.
  const asks = a => el('div', `asks${a.met ? ' met' : ''}`,
    el('b', '', `Floor ${a.floor}`), el('span', 'what', a.text), el('span', 'so', a.met ? 'Done' : walking ? 'Missed' : 'Not yet'), el('span', 'then', a.then))
  const floors = () => row.places.map(place).flatMap((p, i) => {
    const a = i % row.wide === 0 && row.asks[i / row.wide]
    return a ? [asks(a), p] : [p]
  })

  // While you walk, the only thing to do to a room is use your belt on it. You can do that
  // to anything ahead, so you see the floors below while you choose.
  const scene = () => {
    const at = floorOf(row, row.at)
    const floors = Array.from({ length: held ? row.floors - at : 1 }, (_, i) => scenery(at + i))
    floors[0].firstChild.append(el('div', 'changes', ...changes.map(([n, what, good]) => el('span', good ? 'good' : 'bad', signed(n, what)))))
    return floors
  }
  const scenery = floor => {
    const c = corridor(row, who, (spot, p, n) => {
      const fits = held?.fits.includes(n)
      spot.append(label(p))
      if (fits) {
        spot.classList.add('fits')
        spot.onclick = () => put(picked, n)
      }
      spot.title = p.card?.text ?? p.rest
      return drops(spot, fits, num => put(num, n))
    }, floor)
    if (!held) c.firstChild.classList.add('close') // all of it, while you choose where to use something
    return c
  }

  const a = row.ahead
  const sums = [[a.health, 'health'], [a.threat, 'threat'], [a.strain, 'Strain'], [a.items, a.items === 1 ? 'item' : 'items'], [a.experience, 'experience'], [a.memories, a.memories === 1 ? 'memory' : 'memories']].filter(([n]) => n).map(([n, what]) => signed(n, what))
  const ahead = routing ? [] : [
    a.left ? el('p', 'bad', `You don't have room to carry ${a.left} of the items here, so you'd leave ${a.left === 1 ? 'it' : 'them'} behind. Use some tools, or put them on your belt.`) : '',
    el('p', '', sums.length ? `If you walk it, apart from what the fights cost: ${sums.join(', ')}.` : 'Apart from any fights, walking this changes nothing.'),
    ...a.fights.map(f => el('p', '', el('b', 'bad', `Fight ${f.from === f.last ? `at ${f.from}` : `from ${f.from} to ${f.last}`}${risk(f)}: `), f.who, ...[...f.why, f.gap].filter(Boolean).map(w => el('span', 'why', w)))),
    ...a.prizes.map(p => el('p', 'gold', `${p.name} at ${p.place} · ${reward(p)}`)),
    ...a.odds.map(o => el('p', 'gold', `${o.name} at ${o.place} · ${marks(o)}. Well: ${o.well}. Badly: ${o.badly}`, o.left ? el('span', 'why', `You'd have to leave behind ${o.left} of the items`) : '')),
    ...a.judged.map(j => el('p', 'aura', `${j.name} at ${j.place} · Challenge: ${j.text}. It goes by ${j.fights === 1 ? 'one fight' : `${j.fights} fights`}`)),
    a.keeper ? el('p', 'bad', 'Threat fills up on the way, and the Keeper comes.') : '',
    a.dies ? el('p', 'bad', 'It would kill you.') : '',
  ]

  const todo = []
  if (held) {
    if (held.canBuckle) todo.push(button('', () => act({ buckle: ref(held) }), `Put the ${held.name} on your belt`))
    if (held.canBack) todo.push(button('', () => act({ back: ref(held) }), 'Back to your hand'))
  }
  todo.push(...choices.map(c => c.button))
  if (row.noWalk) todo.push(el('span', 'bad', `You can't set off yet: ${row.noWalk}`))
  const paths = choices.filter(c => c.line?.go)

  const top = [
    `${row.name}, level ${row.level} of ${row.levels}`, routing ? '' : `Round ${row.round}`, `${row.deck} in the deck`,
    row.advice,
    row.collars ? `Collars: he takes ${row.collars} more` : '',
    row.kept.length ? `Coming back to you next round: ${row.kept.join(', ')}` : '',
  ].filter(Boolean)

  const belt = el('div', 'rowbelt', el('h2', '', 'Your belt. Use these on cards ahead of you, even while walking, or in a fight'), ...row.belt.map(c => c
    ? face(c, 'slotted ')
    : drops(button('none slotted', () => held?.canBuckle && act({ buckle: ref(held) }), walking ? 'Empty' : 'Empty. Put a tool from your hand here'), held?.canBuckle, () => act({ buckle: ref(held) }))))

  const follows = row.following.length ? el('p', 'bad', `Following you, and in your next fight: ${row.following.join(', ')}`) : ''

  const board = places => {
    const e = el('div', 'places', ...places)
    e.style.setProperty('--rooms', row.wide)
    return e
  }

  const keep = into.scrollTop
  if (walking) into.replaceChildren(
    ...scene(),
    el('p', 'news', news),
    follows,
    ...row.asks.map(asks),
    ...(row.choosing ? [
      el('h2', '', `An unknown memory. It isn't yours, but it could be. Cards you can take: ${row.picks}`),
      el('div', 'cards', ...found, button('none', () => act({ pick: 'none' }), 'Leave the rest')),
    ] : []),
    el('div', 'todo', ...todo, error ? el('span', 'bad', error) : ''),
    belt,
  )
  else into.replaceChildren(
    el('div', 'rowtop', ...top.map(t => el('span', '', t)), onTheWay(row.map, mapOpen, () => { toggleMap(); again() })),
    ...(routing ? [el('h1', '', row.map.from ? `The ${row.map.stops[row.map.from].name}` : `Level ${row.level}. Which way?`)] : []),
    ...(routing || mapOpen && row.map.to ? [showMap(row, paths, send), legend(row.map)] : []),
    follows,
    routing ? '' : board(floors()),
    routing ? '' : el('div', 'ahead', ...ahead),
    el('div', 'todo', ...todo, error ? el('span', 'bad', error) : ''),
    el('h2', '', `Your cards. Holding these when the round ends: +${row.holding} threat${row.waiting ? `. ${row.waiting} would fight beside the Keeper` : ''}`),
    drops(el('div', 'rowhand', ...row.hand.map(c => face(c))), held?.canBack, () => act({ back: ref(held) })),
    belt,
  )
  into.scrollTop = keep
}
