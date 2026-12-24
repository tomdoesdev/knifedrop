// This page only draws what the server sends. It works out no rules.
import { el, button } from './el.js'
import { sprite, itemSprite, isDrawn } from './sprites.js'
import { showRow, setOut, walk, journey, toggleMap } from './row.js'
import { room } from './room.js'

const $ = id => document.getElementById(id)
const listIn = id => $(id).querySelector('.list')
let game             // the last view from the server
let selected = null  // what's being aimed, moved, or cleared: { from: 'hand', 'belt', or 'placed', i }
let giving = []      // hand positions given up, to clear the selected card or because your hand is too full
let aim = 0          // which of the selected card's targets the keyboard is on
let error = ''
let busy = false
let going = 0        // the walk you're on, so a new one stops the last

function picture(name) {
  const from = sprite(name)
  const c = el('canvas')
  c.width = c.height = from.width
  c.getContext('2d').drawImage(from, 0, 0)
  return c
}

const pause = ms => new Promise(done => setTimeout(done, ms))

// Walking the board. You keep going by yourself, until something needs you.
let strolling = false
let hurried = false
let endBeat = null // cuts short whatever you're waiting for
const beat = ms => hurried ? null : new Promise(done => {
  const timer = setTimeout(done, ms)
  endBeat = () => { clearTimeout(timer); done() }
})
const canStroll = () => game.between && !game.ending && game.row.phase === 'walk'
const news = () => game.news ? game.log.slice(-game.news).join(' ') : ''

async function stroll(first) {
  if (busy || strolling) return
  const mine = ++going
  strolling = true
  hurried = false
  if (!first) { // you've just done something, so take it in before you go on
    draw()
    await beat(1200)
  }
  while (mine === going && await send({ walk: true }) && canStroll()) {
    if (mine === going) await beat(Math.min(2600, 900 + news().length * 14))
  }
  if (mine === going) strolling = false
}

// stop makes you wait in the room you're in, or the one you're on your way to.
function stop(redraw = strolling) {
  going++
  strolling = false
  if (busy) return // it's drawn when you get there
  endBeat?.()
  if (redraw) draw()
}
const hurry = () => { hurried = true; endBeat?.() }
const go = line => line.walk ? stroll(true) : send(line)

// What the last thing you did cost you, or gave you.
let changes = []
const earned = g => g.memories * g.experienceFor + g.experience
const changed = before => before?.between ? [
  [game.health - before.health, 'health', 1], [game.threat - before.threat, 'threat', -1],
  [game.strains - before.strains, 'Strain', -1], [game.row.gold - before.row.gold, 'gold', 1],
  [earned(game) - earned(before), 'experience', 1],
].filter(([n]) => n).map(([n, what, way]) => [n, what, n * way > 0]) : []

// ask sends something and draws the answer. It says whether that worked.
async function ask(method, path, body) {
  if (busy) return false
  busy = true
  error = ''
  const before = game
  let worked = false
  try {
    const r = await fetch(path, { method, body: body && JSON.stringify(body) })
    const answer = await r.json()
    if (r.ok) { game = answer; deselect(); worked = true } else {
      error = answer.error
      if (game) game.canContinue = answer.canContinue
    }
  } catch {
    error = 'the game has stopped. Start it again with: mise run web'
  }
  if (worked && before && !before.between && game.between && game.hits.length) { // let the last blow land
    showHits()
    await pause(650)
  }
  changes = worked ? changed(before) : []
  if (worked && path === '/command' && before?.between && body.walk) {
    if (before.row.phase === 'place') await setOut($('row'), before.row, before.adventurer.id, beat)
    const arrived = !game.between || ['walk', 'choose'].includes(game.row.phase)
    await walk($('row'), before.row, before.adventurer.id, arrived ? game.row.at : before.row.places.length + 1, beat)
  }
  busy = false
  if (!game) { $('message').textContent = error; return false }
  draw()
  if (worked && !game.between && path === '/command') showHits()
  if (worked && path === '/command' && game.ending) finish()
  // Go on by yourself, unless you've just won and could remember something first.
  if (worked && path === '/command' && canStroll() && (body.pick || !before.between && !game.canGrow)) stroll()
  return worked
}
const send = line => ask('POST', '/command', line)

const deselect = () => { selected = null; giving = []; aim = 0 }
const isSelected = (from, i) => selected?.from === from && selected.i === i
// Something in the line can be moved, so it's aimed like a card.
const movable = p => ({ ...p, item: true, ways: [], targets: p.moves.map(at => ({ at, moves: true })) })
const current = () => selected && (selected.from === 'placed' ? movable(game.placed[selected.i]) : game[selected.from][selected.i])
const aimedAt = at => current()?.targets.find(t => t.at === at)
// There can be two the same on your belt, so those need a number. In your hand, only
// bonus cards do, because a name alone means one of your own.
const use = (from, card, more) => {
  const it = `${card.id}#${card.num}`
  return send({ ...(from === 'hand' ? { play: card.bonusCard ? it : card.id } : from === 'placed' ? { move: it } : { belt: it }), ...more })
}
const given = () => giving.map(i => game.hand[i].id)
const clearIt = () => send({ clear: current().id, discard: given() })
const dropThem = () => giving.length === game.drop && send({ drop: given() })

// giveUp picks a card to discard, or puts it back. Once you've picked enough, another
// takes the place of the first.
function giveUp(i) {
  if (!game.hand[i]?.spare) return
  error = ''
  giving = giving.includes(i) ? giving.filter(g => g !== i) : [...giving, i].slice(-game.drop)
  draw()
}

function choose(from, i) {
  if (game.drop) return from === 'hand' && giveUp(i)
  const card = game[from][i]
  if (!card || (from === 'hand' ? game.over || game.winded : !card.playable)) return
  error = ''
  if (isSelected(from, i)) deselect()
  else if (from === 'hand' && current()?.clears) {
    giving = giving.includes(i) ? giving.filter(g => g !== i) : [...giving, i]
  } else if (card.negative && !card.clears && !card.targeted) return send({ clear: card.id }) // which says how to clear it
  else if (card.negative || card.targeted || card.ways.length) {
    deselect()
    selected = { from, i }
  } else return use(from, card)
  draw()
}

function draw() {
  $('battle').hidden = $('table').hidden = game.between
  $('row').hidden = !game.between
  $('continue').hidden = !game.canContinue
  drawTop()
  if (game.between) {
    backdrop = ''
    showRow($('row'), game.row, {
      send, error: error && message()[0], who: game.adventurer.id, news: news(), changes, stop,
      found: game.row.found.map(c => button(cardClass(c), () => send({ pick: c.id }), ...face(c))),
      choices: game.ending ? [] : strolling && canStroll() ? [{ button: button('', () => stop(), el('span', '', 'Stop here'), el('small', '', 'Enter hurries you along. Any other key stops you')) }]
        : [...growing().map(b => ({ button: b })), ...game.choices.map(c => ({ ...c, button: choice(canStroll() && c.line.walk ? { ...c, note: 'Until something needs you' } : c) }))],
    })
  } else drawFight()
  drawSide()
  drawMessage()
}

function drawTop() {
  const { adventurer: who, row } = game
  $('face').getContext('2d').clearRect(0, 0, 12, 12)
  $('face').getContext('2d').drawImage(sprite(who.id), 0, 0)
  $('name').textContent = who.name
  $('you').title = `${who.passive}. ${who.abilityName}: ${who.ability}.`
  // The faded part is what you'd lose if you ended your turn now.
  const loses = game.between ? 0 : game.loses
  $('health').querySelector('b').style.width = `${Math.max(0, game.health / game.toughness) * 100}%`
  meter('health', (game.health - loses) / game.toughness, `Health ${game.health}/${game.maxHealth}` + (game.strains ? `, Strain ${game.strains}/${game.exhaustedAt}` : ''))
  $('block').hidden = game.between || game.over
  $('block').textContent = `Block ${game.block}`
  $('block').className = game.block ? 'block' : 'dim'
  $('health').classList.toggle('low', game.health * 3 < game.maxHealth)
  $('health').title = [
    !game.between && dodging(),
    loses && (game.dies ? "You'll die if you end your turn now." : `You'll lose ${loses} health if you end your turn now.`),
    game.strains && `Strain cards stay in your deck until you rest. Finish a fight with ${game.exhaustedAt}, and those turn into Exhaustion.`,
    game.exhaustion && `Exhaustion has taken ${game.toughness - game.maxHealth} of your health for the rest of the run.`,
  ].filter(Boolean).join('\n')
  document.body.style.setProperty('--lost', 1 - game.maxHealth / game.toughness) // you look as bad as you feel
  $('talents').firstChild.textContent = `${toSpend()} `
  $('talents').classList.toggle('main', game.canGrow)
  meter('threat', game.threat / 100, game.threat >= 100 ? 'Threat 100: the Keeper' : `Threat ${game.threat}, next at ${row.nextAt}`)
  $('threat').classList.toggle('high', game.threat >= 50)
  $('threat').classList.toggle('full', game.threat >= 100)
  $('threat').title = `You've reached threat level ${row.seen}, and can't drop below it. At ${row.nextAt}, ${row.next}`
}

const count = (n, what) => `${n} ${what}${n === 1 ? '' : 's'}`

function meter(id, part, text) {
  $(id).querySelector('i').style.width = `${Math.max(0, Math.min(1, part)) * 100}%`
  $(id).querySelector('span').textContent = text
}

function drawMessage() {
  const [text, cls] = message()
  $('message').textContent = text
  $('message').className = cls ?? ''
}

function message() {
  const card = current()
  if (error) return [error[0].toUpperCase() + error.slice(1).replace(/\.$/, '') + '.', 'bad']
  if (game.ending) return [game.ending, game.won ? 'good' : 'bad']
  if (game.between) return ['']
  if (game.drop) return [`Your hand is too full. Choose ${count(game.drop, 'card')} to discard.`]
  if (selected?.from === 'placed') return [`Choose where to move the ${card.name}.`]
  if (card?.clears) return [card.targeted ? `Choose who to throw ${card.name} at. Or choose what to discard to clear it.` : `Choose what to discard to clear ${card.name}, then clear it.`]
  if (card?.ways.length) return [`Choose what to do with ${card.name}.`]
  if (card?.strikes) return [`Choose where ${card.name} strikes. There doesn't have to be anyone there.`]
  if (card?.targets.length && card.targets.every(t => t.sets)) return [`Choose an empty rank for ${card.name}.`]
  if (card) return [card.targets.some(t => t.sets) ? `Choose an enemy for ${card.name}, or an empty rank to set it in.` : `Choose an enemy for ${card.name}.`]
  if (game.winded) return ["You've no pips left, so you lose this turn. You can still use your quick action, and then you get them all back."]
  return ['']
}

// The fight

function drawFight() {
  drawRanks()
  $('fighter').replaceChildren(...(game.dies ? [skull()] : []), picture(game.adventurer.id), el('div', '',
    ...drawFooting(),
    ...drawComing(),
    el('div', game.quick || game.freeBelt ? '' : 'dim', game.freeBelt ? 'Your belt is free this turn' : game.quick ? 'Quick action ready' : 'Quick action used'),
    ...(game.warning ? [el('div', 'bad', game.warning)] : [])))

  const card = current(), over = game.over
  drawExertion(card)
  $('chains').replaceChildren(...game.chains.map(drawChain))
  $('hand').replaceChildren(...game.hand.map(drawCard))
  $('belt').hidden = !game.belt.length
  $('belt').replaceChildren(...game.belt.map(drawItem))
  $('end').disabled = over || game.drop > 0
  $('toll').textContent = over || game.drop ? '' : toll([game])
  $('end').classList.toggle('danger', !!$('toll').textContent)
  $('ability').replaceChildren(game.adventurer.abilityName, el('kbd', '', 'A'))
  $('ability').title = game.adventurer.ability
  $('ability').disabled = !game.canAbility
  $('clear').hidden = !card?.clears && !game.drop
  $('clear').disabled = game.drop > 0 && giving.length < game.drop
  $('clear').firstChild.textContent = game.drop ? `Discard ${giving.length} of ${game.drop} ` : 'Clear it '
  $('cancel').hidden = !card && !giving.length
  $('ways').replaceChildren(...(card?.ways ?? []).map(wayButton),
    ...(card?.absorbs ? [button('main', () => use('hand', card, { choose: 'absorb' }), `Take it in yourself: -${card.absorbs} exertion`)] : []),
    ...(card ? [] : game.placed.map(moveButton)))
  $('piles').replaceChildren(...[['Draw', game.draw], ['Discard', game.discard], ['Graveyard', game.graveyard]].map(([name, cards]) => {
    const s = el('span', '', `${name} ${cards.length}`)
    s.title = cards.join(', ') || 'empty'
    return s
  }))
}

// How you're standing, if you fight with your feet, and how much you could still dodge.
function drawFooting() {
  const { fleet, flat, damage, attacks } = game.footing
  if (!fleet && !flat) return []
  const [cls, name, note] = flat ? ['flat', 'Flat-footed', 'Slip to recover']
    : attacks ? ['fleet', 'Weaving', `can dodge ${count(attacks, 'hit')}`]
    : damage ? ['fleet', 'Fleet-footed', `can dodge ${damage}`] : ['spent', 'Out of breath', "can't dodge"]
  const sign = el('div', `footing ${cls}`, el('b', '', name), el('span', '', note))
  sign.title = flat ? "You can't dodge until you slip someone's attack." : damage || attacks ? 'Dodging takes breath, so the fuller your bar, the less you can dodge.' : "You're fleet-footed, but there's no room on your bar to dodge with."
  return [sign]
}

// What your health would lose. There's more than one answer if it depends on who you aim at.
function toll(ways) {
  if (ways.every(w => !w.loses && !w.dies)) return ''
  if (ways.some(w => w.dies)) return ways.every(w => w.dies) ? "you'd die" : 'you could die'
  const lost = ways.map(w => w.loses), least = Math.min(...lost), most = Math.max(...lost)
  return `lose ${least === most ? most : `${least} to ${most}`} health`
}
const outcomes = card => card.targets.length ? card.targets.map(t => t.then) : [card.then]

// How hard everyone will hit on each of the next few turns, starting with this one.
// Your block is already off this turn's, which goes blue to show it.
function drawComing() {
  if (!game.coming.length) return []
  const turns = el('div', 'coming', ...game.coming.map((n, i) => el('span', i === 0 && game.block ? 'block' : n ? 'bad' : 'dim', String(n))))
  turns.title = "How hard they'll all hit on each of the next few turns, starting with this one. It doesn't count what they haven't started yet."
    + (game.block ? `\nYour ${game.block} block is already taken off this turn's.` : '')
    + (game.dodges.damage ? `\n${dodging()}` : '')
  return [el('div', 'dim', 'Coming hits'), turns]
}

// How long until an enemy does something slow, and how much damage would break it.
function drawClock({ lands, breaks, about }) {
  if (!breaks && lands < 2) return []
  const clock = el('span', lands === 1 ? 'clock now' : 'clock', ...Array.from({ length: lands }, () => el('i')), breaks ? `breaks at ${breaks}` : '')
  clock.title = about.join('\n')
  return [clock]
}

// Everyone you're fighting stands in a line, with the front on the left, in the room
// where you met them.
let backdrop = '' // the run it was painted for, until the fight's over
function drawRanks() {
  $('ranks').replaceChildren(...Array.from({ length: game.ranks }, (_, i) => drawRank(`r${i + 1}`, i < game.frontRanks)))
  if (game.waiting.length) $('ranks').append(el('div', 'waiting dim', `${game.waiting.length} more waiting: ${game.waiting.join(', ')}`))
  if (game.gettingUp.length) $('ranks').append(el('div', 'waiting dim', `Getting back up next turn, unless you beat the rest first: ${game.gettingUp.join(', ')}`))
  if (game.file === backdrop) return
  backdrop = game.file
  const { id, places, at } = game.row
  $('battle').style.setProperty('--scene', `url(${room(id, places[at - 1], { width: 150, empty: true, above: 54, below: 8 }).toDataURL()})`)
  $('journey').replaceChildren(journey(game.row, game.adventurer.id))
  $('battle').classList.remove('meet')
  $('battle').getBoundingClientRect() // so the entrance plays again
  $('battle').classList.add('meet')
}

// moveButton picks up something you've put in the line, if you could move it now.
function moveButton(p, i) {
  if (!p.moves.length) return ''
  return button('', () => { deselect(); selected = { from: 'placed', i }; draw() }, `Move the ${p.name} at ${p.at}`)
}

const auraName = a => a.name + (a.stacks ? ` ${a.stacks}` : '') + (a.left ? ` (${a.left})` : '')

function drawRank(at, front) {
  const enemy = game.enemies.find(e => e.at === at)
  const placed = game.placed.filter(p => p.at === at)
  const target = aimedAt(at), cls = front ? 'rank front' : 'rank'
  const b = enemy || target ? button(cls, () => aimedAt(at) ? use(selected.from, current(), { at }) : !current() && inspect([enemy])) : el('div', cls)
  b.dataset.at = at
  if (placed.length) {
    b.append(el('div', 'placed', ...placed.flatMap(p => [isDrawn(p.id) ? picture(p.id) : '', el('span', p.strikes ? 'strikes' : '', p.name)])))
    b.title = placed.map(p => `Your ${p.name}: ${p.text}`).join('\n')
  }
  if (!enemy) return target ? aimable(b, target, at) : b
  if (enemy.maxHealth >= 40) b.classList.add('big')
  const life = el('div', 'life', el('i'))
  life.firstChild.style.width = `${enemy.health / enemy.maxHealth * 100}%`
  b.append(picture(isDrawn(enemy.id) ? enemy.id : 'skeleton'), life,
    el('span', 'who', `${enemy.name} `, el('span', 'good', `${enemy.health}/${enemy.maxHealth}`)), el('span', 'plan', enemy.plan), ...drawClock(enemy))
  if (enemy.auras.length) b.append(el('span', 'aura', enemy.auras.map(auraName).join(', ')))
  b.title = [b.title, ...enemy.auras.map(a => `${a.name}: ${a.text}`)].filter(Boolean).join('\n')
  if (!target && current()?.reaches) b.classList.add('beyond')
  if (!current()) b.classList.add('inspectable')
  if (!current() && game.hand.some(c => c.targets.some(t => t.at === at && t.then.steadies))) {
    b.classList.add('steadies')
    b.append(el('span', 'forecast', 'can slip'))
  }
  return target ? aimable(b, target, at) : b
}

const forecast = t => t.dies ? 'kills' : t.breaks ? 'breaks it' : t.loses ? `-${t.loses}` : t.moves ? 'move here' : current().strikes ? 'strike here' : t.sets ? 'set it here' : t.then?.steadies ? 'get steady' : 'aim'

// aimable is a rank you could use the selected card on.
function aimable(b, target, at) {
  b.classList.add('target')
  b.append(el('span', current().overexerts ? 'forecast bad' : 'forecast', forecast(target)))
  if (current().overexerts) b.classList.add('costly')
  if (current().targets[aim]?.at === at) b.classList.add('aimed')
  b.onmouseenter = b.onfocus = () => drawExertion({ ...current(), ...target, targets: [target] })
  b.onmouseleave = b.onblur = () => drawExertion(current())
  return b
}

const marker = el('i', 'marker') // kept between draws, so it slides

// What Fleet Footwork would do if you ended your turn now, or nothing if you wouldn't dodge.
function dodging() {
  const { damage, cost } = game.dodges
  return damage && `You'll dodge ${damage} damage if you end your turn now, for ${cost} exertion.`
}

// What overexerting would do to the bar, unless the card kills someone.
function tiring() {
  if (!game.locks) return ''
  return game.locks === game.barSize - game.locked ? ', and costs you your next turn unless it kills' : `, locks ${game.locks} pips unless it kills`
}

// Shows what you've used, what a card would add to it, and where the bar would start
// next turn if you stopped there. Those are a fill, an outline, and a marker, so
// pointing at a card never changes how the pips you've used look. Until you point at one,
// the outline is what you'd spend on dodging.
function drawExertion(card) {
  const plays = card && !game.drop && !card.item && (!card.negative || card.playable)
  const cost = plays ? card.cost : 0
  const over = cost > 0 && card.overexerts
  const dodge = cost || game.drop ? 0 : game.dodges.cost
  const next = plays ? card.nextBar : game.nextBar
  const usable = game.barSize - game.locked
  let bar = $('exertion').querySelector('.bar')
  if (!bar) {
    bar = el('span', 'bar', ...Array.from({ length: game.barSize }, () => el('span')), marker)
    $('exertion').replaceChildren('Exertion', bar, el('span'), el('span'))
  }
  for (let i = 0; i < game.barSize; i++) {
    bar.children[i].className = 'pip' + (i >= usable ? i >= game.barSize - game.nextLocked ? ' locked' : ' locked soon' : i < game.exertion ? ' full' : i < game.exertion + cost ? over ? ' cost over' : ' cost' : i < game.exertion + dodge ? ' dodge' : '')
  }
  marker.hidden = over || game.drop > 0 // where it'd be depends on what you keep
  marker.style.setProperty('--at', next)
  const [, used, then] = $('exertion').children
  used.textContent = `${game.exertion + cost}/${usable}`
  then.className = over ? 'bad' : ''
  then.title = dodge ? dodging() : ''
  const lost = plays && card.playable ? toll(outcomes(card)) : ''
  then.replaceChildren(...game.drop ? [] : over ? [lost && el('b', '', `${lost}, `), `happens twice, ends your turn, adds a Strain${tiring()}`] : [el('i', 'marker still'), `next turn: ${next}`],
    !over && lost ? el('span', 'bad', `, ${lost}`) : '', dodge ? el('span', 'good', `, dodging costs ${dodge}`) : '')
}

const cardClass = card => 'card' + (card.item ? ' item' : '') + (card.negative ? ' negative' : '') + (card.catches ? ' catches' : card.ground ? ' ground' : '') + (card.continues ? ' continues' : '')
const face = card => [
  el('span', 'top', el('span', '', card.name), el('span', 'cost', card.negative && !card.playable ? '' : card.item ? 'quick' : String(card.cost))),
  el('span', '', card.text),
  ...card.reaches ? [el('span', 'reach', card.reaches)] : [],
  ...card.bonusCard ? [el('span', 'bonus', 'Bonus card' + (card.cheaper ? `, costs ${card.cheaper} less` : ''))] : [],
]

// What you've played of a chain, what's left, and what it earns you.
const drawChain = chain => el('span', '', 'Chain: ', ...chain.done.map(name => el('span', 'done', name)), ...chain.left.map(name => el('span', 'left', name)), 'earns ', el('span', 'earns', chain.earns))

function drawCard(card, i) {
  const lost = toll(outcomes(card)), steadies = card.targets.some(t => t.then.steadies)
  const foot = el('span', 'foot', el('span', card.overexerts ? 'bad' : 'good', card.overexerts ? 'overexerts, happens twice' : card.bonus ? `+${card.bonus} damage` : usesLeft(card)))
  if (i < 9) foot.append(el('kbd', '', String(i + 1)))
  const b = button(cardClass(card), () => choose('hand', i), ...face(card),
    steadies ? el('span', 'steady', 'Gets you fleet-footed again') : '', lost ? el('span', 'bad', `Ends your turn: ${lost}`) : '', foot)
  b.classList.toggle('danger', !!lost)
  b.classList.toggle('steadies', steadies)
  if (isSelected('hand', i)) b.classList.add('selected')
  if (giving.includes(i)) b.classList.add('giving')
  b.disabled = game.over || game.winded || game.drop > 0 && !card.spare // otherwise even an unplayable card can be cleared or given up
  b.onmouseenter = b.onfocus = () => { if (!selected) drawExertion(card) }
  b.onmouseleave = b.onblur = () => drawExertion(current())
  return b
}

// What's on your belt sits above your hand, so you don't forget it's there.
const beltKeys = 'zxcvb'
function drawItem(item, i) {
  const b = button(isSelected('belt', i) ? 'selected' : '', () => choose('belt', i), picture(itemSprite(item.id)),
    el('span', '', item.name, el('span', 'dim', item.uses ? ` ${usesLeft(item)}` : '')), el('kbd', '', beltKeys[i].toUpperCase()), el('small', '', item.text))
  b.title = item.text
  b.disabled = !item.playable
  return b
}

const usesLeft = item => item.uses ? `${item.uses} left` : ''

// Everything in your deck, by where it came from. The order you'll draw it in is a secret.
function openDeck() {
  const total = cards => cards.reduce((n, c) => n + c.count - c.cleared, 0)
  const bad = game.deck.filter(c => c.negative && c.count > c.cleared)
  $('deck').querySelector('h1').textContent = `Your deck: ${count(total(game.deck), 'card')}`
  $('deck').querySelector('p').replaceChildren(bad.length ? el('span', 'bad', `In your way: ${bad.map(c => `${c.count - c.cleared} ${c.name}`).join(', ')}`) : 'Nothing in it gets in your way.')
  $('deck').querySelector('.piles').replaceChildren(...[...Map.groupBy(game.deck, c => c.from)].map(([from, cards]) =>
    el('section', '', el('h2', '', `${from} (${total(cards)})`), el('div', 'cards', ...cards.map(deckCard)))))
  $('deck').showModal()
}

// Everything you know about some enemies: what they're doing, and what each thing on them does.
function inspect(enemies) {
  $('inspect').querySelector('h1').textContent = enemies.length === 1 ? enemies[0].name : 'Everyone in the line'
  $('inspect').querySelector('.seen').replaceChildren(...enemies.map(e => el('section', '',
    el('h2', '', `${enemies.length === 1 ? '' : `${e.name}, `}rank ${e.at.slice(1)}, `, el('span', 'good', `${e.health}/${e.maxHealth} health`)),
    el('p', 'bad', e.plan),
    ...e.about.map(line => el('p', 'dim', line)),
    ...e.auras.map(a => el('p', '', el('span', 'aura', auraName({ ...a, left: 0 })), a.left ? ` for ${count(a.left, 'more turn')}: ` : ': ', a.text)),
    ...e.auras.length ? [] : [el('p', 'dim', "Nothing's affecting it")])))
  $('inspect').showModal()
}

// A choice, such as healing. Finding cards needs you to pick which ones.
function wayButton(w) {
  const card = current()
  const b = button('main', () => w.finds ? openSearch(card, w) : use('hand', card, { choose: w.way }), w.text[0].toUpperCase() + w.text.slice(1))
  b.disabled = !w.works
  return b
}

// Everything in your draw pile, to pick from. Picking the last one plays the card.
function openSearch(card, way, picked = []) {
  const left = way.finds - picked.length
  $('search').querySelector('h1').textContent = `Find ${count(way.finds, 'card')} in your draw pile`
  $('search').querySelector('p').textContent = picked.length ? `Choose ${left} more.` : 'You can see what is in it, but not the order.'
  $('search').querySelector('.cards').replaceChildren(...game.search.map(c => {
    const taken = picked.filter(id => id === c.id).length
    const b = button(cardClass(c) + (taken ? ' picked' : ''), () => {
      const now = [...picked, c.id]
      if (now.length < way.finds) return openSearch(card, way, now)
      $('search').close()
      use('hand', card, { choose: way.way, find: now })
    }, ...face(c), el('span', 'foot', el('span', 'good', taken ? `${taken} chosen` : ''), el('span', 'count', `×${c.count - taken}`)))
    b.type = 'button' // so it doesn't close the window by itself
    b.disabled = taken === c.count
    return b
  }))
  if (!$('search').open) $('search').showModal()
}

// Every tree, whether or not you've opened it. You can look at any time, but you can only
// remember something between fights.
function openTrees() {
  const dialog = $('trees')
  dialog.querySelector('h1').textContent = game.undecided ? 'Who were you?' : toSpend()
  dialog.querySelector('.room').textContent = game.tiers.filter(t => t.price).map(t => `${t.taken} of ${t.room} ${t.tier}s`).join(', ')
  dialog.querySelector('.trees').replaceChildren(...game.trees.toSorted((a, b) => b.open - a.open).map(drawTree))
  if (!dialog.open) dialog.showModal()
}

// drawTree shows the majors of whoever you are. Until you've chosen, it's whoever you're
// looking at.
let looking = {} // which keystone you're looking at, by tree
function drawTree(t) {
  const mine = t.keystones.find(k => k.taken) ?? t.keystones.find(k => k.id === looking[t.id]) ?? t.keystones[0]
  const step = (name, talents) => el('div', 'step', el('h2', '', name), ...talents.map(it => talent(it, t.open)))
  const who = mine.taken ? [] : t.keystones.map(k => {
    const b = button(k === mine ? 'main' : '', () => { looking[t.id] = k.id; openTrees() }, k.name)
    b.type = 'button'
    return b
  })
  return el('section', t.open ? '' : 'shut',
    el('h2', '', t.name), el('p', '', `${t.text}.`), t.open ? '' : grow(t, 'Open this tree', 'a keepsake', { open_tree: t.id }),
    el('div', 'who', ...who),
    el('div', 'step one', el('h2', '', 'Who you were'), talent(mine, t.open)),
    ...mine.steps.map((talents, i) => step(`Major ${i + 1}`, talents)),
    ...(t.minors.length ? [step('Minor, for anyone here', t.minors)] : []))
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

const toSpend = () => `Memories: ${game.memories}, experience: ${game.experience}/${game.experienceFor}` + (game.keepsakes ? `, keepsakes: ${game.keepsakes}` : '')

// grow is a button that takes a talent or opens a tree, and keeps the window open for more.
function grow(it, name, price, line, ...more) {
  const b = button(it.taken ? 'talent taken' : 'talent', async () => { if (await send(line)) openTrees() },
    el('strong', '', name), ...more, el('small', it.why ? 'dim' : 'gold', it.taken ? 'Yours' : it.why || price))
  b.type = 'button'
  b.disabled = it.taken || !!it.why
  return b
}

const talent = (t, open) => grow({ ...t, why: open ? t.why : ' ' }, t.name, t.price ? plural(t.price, 'memory', 'memories') : 'Be this', { remember: t.id }, el('span', '', t.text),
  ...t.cards.map(c => el('span', 'teaches', `${c.count > 1 ? `${c.count} ` : ''}${c.name} (${c.cost}): ${c.text}${c.reaches && `. ${c.reaches}`}`)),
  ...(t.leads.length ? [el('span', 'teaches', `Leads to ${t.leads.join(', ')}`)] : []))

function deckCard(card) {
  const left = card.count - card.cleared
  const foot = el('span', 'foot', el('span', 'dim', card.cleared ? `${left ? `${card.cleared} ` : ''}${card.lasts ? 'gone for good' : 'cleared for this fight'}` : ''), el('span', 'count', `×${card.count}`))
  return el('div', cardClass(card) + (left ? '' : ' gone'), ...face(card), foot)
}

// Numbers that float up from whoever they happened to, one after another.
function showHits() {
  if (game.hits.some(h => h.at !== 'you' && !h.good)) {
    $('fighter').classList.add('strike')
    setTimeout(() => $('fighter').classList.remove('strike'), 260)
  }
  game.hits.forEach((hit, i) => {
    const on = hit.at === 'you' ? $('fighter') : $('ranks').querySelector(`[data-at=${hit.at}]`)
    if (!on) return
    const number = el('span', hit.good ? 'hit good' : 'hit', hit.text)
    number.style.animationDelay = `${i * 200}ms`
    number.onanimationend = () => number.remove()
    on.append(number)
    if (!hit.good) setTimeout(() => {
      on.classList.add('shake')
      setTimeout(() => on.classList.remove('shake'), 260)
    }, i * 200)
  })
}

// The side

function fill(id, rows) {
  $(id).hidden = !rows.length
  listIn(id).replaceChildren(...rows)
}

const growing = () => game.canGrow && !game.ending ? [button('main', openTrees, el('span', '', game.undecided ? 'Remember who you were' : 'Remember something'), el('kbd', '', 'T'), el('small', '', game.undecided ? 'Before you go anywhere' : `You have ${[game.memories && plural(game.memories, 'memory', 'memories'), game.keepsakes && plural(game.keepsakes, 'keepsake', 'keepsakes')].filter(Boolean).join(' and ')}`))] : []

function choice(c) {
  return button('', () => go(c.line), el('span', '', c.name), c.key ? el('kbd', '', c.key.toUpperCase()) : '', c.line.go ? '' : el('small', '', c.note)) // the map says what each stop is for
}

function drawSide() {
  fill('challenges', game.row.challenges.map(c => el('div', '', el('b', 'aura', c.name), ` ${c.text}. `, el('span', c.kept ? 'good' : 'bad', `If you won now: ${c.kept ? 'kept' : 'broken'}`))))
  fill('conditions', game.auras.map(a => el('div', '', el('span', 'aura', auraName(a)), el('span', 'dim', ` ${a.text}`))))

  fill('baggage', together(game.baggage).map(carried))

  const fresh = game.log.length - game.news
  $('log').replaceChildren(...game.log.slice(-200).map((text, i) => {
    const n = i + Math.max(0, game.log.length - 200)
    return el('p', /^(Round|Fight|Level) \d/.test(text) ? 'round' : n >= fresh ? 'new' : '', text)
  }))
  $('log').scrollTop = $('log').scrollHeight
}

// carried is something to eat when you rest.
function carried(item) {
  const e = el('div', 'carried', picture(itemSprite(item.id)), item.count > 1 ? `${item.count} ${item.name}s` : item.name)
  e.title = item.text
  return e
}

// together makes three rations one row.
function together(items) {
  const counts = new Map()
  for (const item of items) {
    counts.set(item.id, { ...item, count: (counts.get(item.id)?.count ?? 0) + 1 })
  }
  return [...counts.values()]
}

// The keyboard

document.addEventListener('keydown', e => {
  if (!game || e.metaKey || e.ctrlKey || e.altKey || document.querySelector('dialog[open]')) return
  const key = e.key.length === 1 ? e.key.toLowerCase() : e.key
  if (key === 'Enter' && document.activeElement?.tagName === 'BUTTON') return // that presses it
  if (strolling && key === 'Enter') return hurry()
  stop() // any other key does
  if (key === '?') { $('helping').showModal(); return }
  if (key === 'd') return openDeck()
  if (key === 't') return openTrees()
  if (game.between ? rowKey(key) : fightKey(key)) e.preventDefault()
})

function rowKey(key) {
  const c = game.choices.find(c => c.key === key)
  if (c) return go(c.line), true
  if (key === 'm') return toggleMap(), draw(), true
  return false
}

function fightKey(key) {
  const card = current()
  if (key >= '1' && key <= '9') return choose('hand', key - 1), true
  if (key.length === 1 && beltKeys.includes(key)) return choose('belt', beltKeys.indexOf(key)), true
  if (key === 'i') return inspect(game.enemies), true
  if (key === 'Escape') return $('cancel').click(), true
  if (key === 'Enter' && game.drop) return dropThem(), true
  if (key === 'Enter' && card?.clears && (giving.length || !card.targets.length)) return clearIt(), true
  if (key === 'Enter' && card?.targets.length) return use(selected.from, card, { at: card.targets[aim].at }), true
  if (key.startsWith('Arrow') && card?.targets.length) return moveAim(key, card.targets.length), true
  const press = { e: 'end', a: 'ability' }[key]
  if (!press) return false
  if (!$(press).disabled) $(press).click()
  return true
}

// The skull over your head, when ending your turn now would kill you.
function skull() {
  const c = picture('skull')
  c.className = 'skull'
  c.title = "You'll die if you end your turn now"
  c.role = 'img'
  c.ariaLabel = c.title
  return c
}

// moveAim goes to the next target that way, which are in order from the front.
function moveAim(key, targets) {
  const way = key === 'ArrowRight' || key === 'ArrowDown' ? 1 : -1
  aim = Math.max(0, Math.min(targets - 1, aim + way))
  draw()
}

// Starting and ending

const settings = { delve: 'delves', adventurer: 'adventurers' }

function openStart() {
  for (const [id, options] of Object.entries(settings)) {
    $(id).replaceChildren(...game[options].map(o => new Option(o.text && id === 'adventurer' ? `${o.name}, ${o.text}` : o.name, o.id)))
    $(id).value = game.choice[id]
  }
  about()
  $('seed').textContent = `This run is seed ${game.seed}, recorded in ${game.file}`
  $('start').showModal()
}

const about = () => { $('about').textContent = game.delves.find(d => d.id === $('delve').value)?.text ?? '' }

function finish() {
  $('ending').querySelector('h1').textContent = game.won ? 'You made it' : 'You died'
  $('ending').querySelector('p').textContent = game.ending
  setTimeout(() => $('ending').showModal(), 500)
}

$('start').onclose = () => {
  if ($('start').returnValue === 'again') ask('POST', '/run', { again: true })
  if ($('start').returnValue === 'new') ask('POST', '/run', Object.fromEntries(Object.keys(settings).map(id => [id, $(id).value])))
}
$('ending').onclose = () => {
  if ($('ending').returnValue === 'again') ask('POST', '/run', { again: true })
  if ($('ending').returnValue === 'new') openStart()
}
// Otherwise Enter would press the button that opened the window, and not play your card.
for (const d of document.querySelectorAll('dialog')) d.addEventListener('close', () => document.activeElement?.blur())
for (const id of ['start', 'ending']) $(id).oncancel = () => { $(id).returnValue = 'cancel' }

$('delve').onchange = about
$('new').onclick = openStart
$('help').onclick = () => $('helping').showModal()
$('viewdeck').onclick = openDeck
$('talents').onclick = openTrees
$('continue').onclick = () => ask('POST', '/run', { continue: true })
$('end').onclick = () => send({ end: true })
$('ability').onclick = () => send({ ability: true })
$('clear').onclick = () => game.drop ? dropThem() : clearIt()
$('cancel').onclick = () => { deselect(); error = ''; draw() }
ask('GET', '/run')
