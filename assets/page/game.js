// This page only draws what the server sends. It works out no rules.
import { el, button } from './el.js'
import { sprite, itemSprite, isDrawn } from './sprites.js'
import { showRow, setOut, walk, journey } from './row.js'
import { room, litSides } from './room.js'

const $ = id => document.getElementById(id)
const listIn = id => $(id).querySelector('.list')
let game             // the last view from the server
let selected = null  // what's being aimed, applied, or cleared: { from: 'hand' or 'belt', i }
let giving = []      // hand positions given up to clear the selected card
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

// Walking the row. You keep going by yourself, until something needs you.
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
const changed = before => before?.between ? [
  [game.health - before.health, 'health', 1], [game.threat - before.threat, 'threat', -1],
  [game.strains - before.strains, 'Strain', -1], [game.row.gold - before.row.gold, 'gold', 1],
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
    await walk($('row'), before.row.at, arrived ? game.row.at : 8, beat)
  }
  busy = false
  if (!game) { $('message').textContent = error; return false }
  draw()
  if (worked && !game.between && path === '/command') showHits()
  if (worked && path === '/command' && game.ending) finish()
  // Go on by yourself, unless you won the chance to learn something. You'd lose it in the next fight.
  if (worked && path === '/command' && canStroll() && (body.pick || body.learn || !before.between && !game.offer.length)) stroll()
  return worked
}
const send = line => ask('POST', '/command', line)

const deselect = () => { selected = null; giving = []; aim = 0 }
const isSelected = (from, i) => selected?.from === from && selected.i === i
const current = () => selected && game[selected.from][selected.i]
const aimedAt = at => current()?.targets.find(t => t.at === at)
const use = (from, card, more) => send({ [from === 'hand' ? 'play' : 'belt']: card.id, ...more })
const clearIt = () => send({ clear: current().id, discard: giving.map(i => game.hand[i].id) })

function choose(from, i) {
  const card = game[from][i]
  if (!card || (from === 'hand' ? game.over || game.winded : !card.playable)) return
  error = ''
  if (isSelected(from, i)) deselect()
  else if (from === 'hand' && current()?.negative) {
    giving = giving.includes(i) ? giving.filter(g => g !== i) : [...giving, i]
  } else if (card.negative && !card.clears) return send({ clear: card.id }) // which says how to clear it
  else if (card.negative || card.targeted || card.slots.length > 1 || card.ways.length) {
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
      choices: game.ending ? [] : strolling && canStroll() ? [button('', () => stop(), el('span', '', 'Stop here'), el('small', '', 'Enter hurries you along. Any other key stops you'))]
        : [...learning(), ...game.choices.map(c => choice(canStroll() && c.line.walk ? { ...c, note: 'Until something needs you' } : c))],
    })
  } else drawFight()
  drawSide()
  drawMessage()
}

function drawTop() {
  const { adventurer: who, class: job, row } = game
  $('face').getContext('2d').clearRect(0, 0, 12, 12)
  $('face').getContext('2d').drawImage(sprite(who.id), 0, 0)
  $('name').textContent = who.name + (job.name && `, ${job.name}`)
  $('you').title = `${job.name && `${job.name}: ${job.text}. `}${who.passive}. ${who.abilityName}: ${who.ability}.`
  // The faded part is what you'd lose if you ended your turn now.
  const loses = game.between ? 0 : game.loses
  $('health').querySelector('b').style.width = `${Math.max(0, game.health / game.toughness) * 100}%`
  meter('health', (game.health - loses) / game.toughness, `Health ${game.health}/${game.maxHealth}` + (game.strains ? `, Strain ${game.strains}/${game.exhaustedAt}` : ''))
  $('health').classList.toggle('low', game.health * 3 < game.maxHealth)
  $('health').title = [
    loses && (game.dies ? "You'll die if you end your turn now." : `You'll lose ${loses} health if you end your turn now.`),
    game.strains && `Strain cards stay in your deck until you clear them or rest. Finish a fight with ${game.exhaustedAt}, and they turn into Exhaustion.`,
    game.exhaustion && `Exhaustion has taken ${game.toughness - game.maxHealth} of your health for the rest of the run.`,
  ].filter(Boolean).join('\n')
  document.body.style.setProperty('--lost', 1 - game.maxHealth / game.toughness) // you look as bad as you feel
  meter('threat', game.threat / 100, game.threat >= 100 ? 'Threat 100: the Keeper' : `Threat ${game.threat}, next at ${row.nextAt}`)
  $('threat').classList.toggle('high', game.threat >= 50)
  $('threat').classList.toggle('full', game.threat >= 100)
  $('threat').title = `You've reached threat level ${row.seen}, and can't drop below it. At 100, the Keeper comes`
  $('weight').textContent = `(weight ${game.weight} of ${game.load})`
  $('weight').className = game.weight > game.load ? 'bad' : 'dim'
  $('weight').title = game.blocked ? `${game.blocked} of your exertion bar is blocked` : 'Any more than this blocks part of your exertion bar'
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
  if (card?.negative) return [`Choose what to discard to clear ${card.name}, then clear it.`]
  if (card?.ways.length) return [`Choose what to do with ${card.name}.`]
  if (card?.slots.length) return [`Choose what to put the ${card.name} on.`]
  if (card) return [`Choose an enemy for ${card.name}.`]
  if (game.rummaged.length) return [`Take one, and it's in your hand next turn. ${game.rummageNoise ? `+${game.rummageNoise} threat, unless you take nothing.` : 'It makes no noise this time.'}`]
  if (game.winded) return ["You're catching your breath. You can still use your quick action."]
  return ['']
}

// The fight

function drawFight() {
  drawRanks()
  $('fighter').replaceChildren(...(game.dies ? [skull()] : []), picture(game.adventurer.id), el('div', '',
    el('div', 'block', game.block ? `Block ${game.block}` : ''),
    el('div', game.quick ? '' : 'dim', game.quick ? 'Quick action ready' : 'Quick action used'),
    ...game.aside.map(i => el('div', 'good', `In hand next turn: ${i.name}`)),
    ...Object.entries(game.applied).map(([slot, name]) => el('div', 'aura', `${name} on your ${slot}`)),
    ...(game.warning ? [el('div', 'bad', game.warning)] : [])))

  const card = current(), over = game.over
  drawExertion(card)
  const choosing = game.rummaged.length > 0 // nothing else can happen until you have
  $('hand').replaceChildren(...(choosing ? [...game.rummaged.map(drawFind), takeNothing()] : game.hand.map(drawCard)))
  $('end').disabled = over || choosing
  $('ability').replaceChildren(game.adventurer.abilityName, el('kbd', '', 'A'))
  $('ability').title = game.adventurer.ability
  $('ability').disabled = !game.canAbility
  $('rummage').replaceChildren('Rummage ', el('span', 'dim', game.rummageNoise ? `+${game.rummageNoise} to take` : 'silent'), el('kbd', '', 'R'))
  $('rummage').disabled = !game.canRummage
  $('clear').hidden = !card?.negative
  $('cancel').hidden = !card
  $('slots').replaceChildren(...(card?.slots ?? []).map(on => button('main', () => use(selected.from, card, { on }), `Your ${on}`)),
    ...(card?.ways ?? []).map(wayButton))
  $('piles').replaceChildren(...[['Draw', game.draw], ['Discard', game.discard], ['Graveyard', game.graveyard]].map(([name, cards]) => {
    const s = el('span', '', `${name} ${cards.length}`)
    s.title = cards.join(', ') || 'empty'
    return s
  }))
}

// Everyone you're fighting stands in a line, with the front on the left, in the room
// where you met them.
let backdrop = '' // the run it was painted for, until the fight's over
function drawRanks() {
  $('ranks').replaceChildren(...Array.from({ length: game.ranks }, (_, i) => drawRank(`r${i + 1}`, i < game.frontRanks)))
  if (game.waiting.length) $('ranks').append(el('div', 'waiting dim', `${game.waiting.length} more waiting: ${game.waiting.join(', ')}`))
  if (game.file === backdrop) return
  backdrop = game.file
  const { id, places, at } = game.row
  $('battle').style.setProperty('--scene', `url(${room(id, places[at - 1], { width: 150, empty: true, above: 54, below: 8, lit: litSides(places, at - 1) }).toDataURL()})`)
  $('journey').replaceChildren(journey(game.row, game.adventurer.id))
  $('battle').classList.remove('meet')
  $('battle').getBoundingClientRect() // so the entrance plays again
  $('battle').classList.add('meet')
}

const auraName = a => a.name + (a.stacks ? ` ${a.stacks}` : '') + (a.left ? ` (${a.left})` : '')

function drawRank(at, front) {
  const enemy = game.enemies.find(e => e.at === at)
  const target = aimedAt(at), cls = front ? 'rank front' : 'rank'
  const b = enemy ? button(cls, () => { if (aimedAt(at)) use(selected.from, current(), { at }) }) : el('div', cls)
  b.dataset.at = at
  if (!enemy) return b
  if (enemy.maxHealth >= 40) b.classList.add('big')
  const life = el('div', 'life', el('i'))
  life.firstChild.style.width = `${enemy.health / enemy.maxHealth * 100}%`
  b.append(picture(isDrawn(enemy.id) ? enemy.id : 'skeleton'), life,
    el('span', 'who', `${enemy.name} `, el('span', 'good', `${enemy.health}/${enemy.maxHealth}`)), el('span', 'plan', enemy.plan))
  if (enemy.auras.length) b.append(el('span', 'aura', enemy.auras.map(auraName).join(', ')))
  b.title = enemy.auras.map(a => `${a.name}: ${a.text}`).join('\n')
  if (!target) return b
  b.classList.add('target')
  b.append(el('span', target.overexerts ? 'forecast bad' : 'forecast', target.dies ? 'kills' : target.loses ? `-${target.loses}` : 'aim'))
  if (target.overexerts) b.classList.add('costly')
  if (current().targets[aim]?.at === at) b.classList.add('aimed')
  b.onmouseenter = b.onfocus = () => drawExertion({ ...current(), ...target })
  b.onmouseleave = b.onblur = () => drawExertion(current())
  return b
}

const marker = el('i', 'marker') // kept between draws, so it slides

// Shows what you've used, what a card would add to it, and where the bar would start
// next turn if you stopped there. Those are a fill, an outline, and a marker, so
// pointing at a card never changes how the pips you've used look.
function drawExertion(card) {
  const cost = card && !card.negative && !card.item ? card.cost : 0
  const over = cost > 0 && card.overexerts
  const next = cost ? card.nextBar : game.nextBar
  let bar = $('exertion').querySelector('.bar')
  if (!bar) {
    bar = el('span', 'bar', ...Array.from({ length: game.barSize }, () => el('span')), marker)
    $('exertion').replaceChildren('Exertion', bar, el('span'), el('span'))
  }
  for (let i = 0; i < game.barSize; i++) {
    bar.children[i].className = 'pip' + (i < game.blocked ? ' blocked' : i < game.exertion ? ' full' : i < game.exertion + cost ? over ? ' cost over' : ' cost' : '')
  }
  marker.hidden = over
  marker.style.setProperty('--at', next)
  const [, used, then] = $('exertion').children
  used.textContent = `${game.exertion + cost}/${game.barSize}`
  then.className = over ? 'bad' : ''
  then.replaceChildren(...over ? ['happens twice, ends your turn, adds a Strain'] : [el('i', 'marker still'), `next turn: ${next}`],
    game.sheds >= 0 && !cost ? el('span', 'good', ` and clears a ${game.hand[game.sheds].name}`) : '')
}

const cardClass = card => 'card' + (card.class ? ' own' : '') + (card.item ? ' item' : '') + (card.negative ? ' negative' : '')
const face = card => [
  el('span', 'top', el('span', '', card.name), el('span', 'cost', card.negative ? '' : card.item ? 'quick' : String(card.cost))),
  el('span', '', card.text),
]

function drawCard(card, i) {
  const foot = el('span', 'foot', el('span', card.overexerts ? 'bad' : 'good', card.overexerts ? 'overexerts, happens twice' : card.bonus ? `+${card.bonus} damage` : usesLeft(card)))
  if (i < 9) foot.append(el('kbd', '', String(i + 1)))
  const b = button(cardClass(card), () => choose('hand', i), ...face(card), foot)
  if (isSelected('hand', i)) b.classList.add('selected')
  if (giving.includes(i)) b.classList.add('giving')
  b.disabled = game.over || game.winded // otherwise even an unplayable card can be cleared or given up
  b.onmouseenter = b.onfocus = () => { if (!selected) drawExertion(card) }
  b.onmouseleave = b.onblur = () => drawExertion(current())
  return b
}

// An item you found by rummaging, which takes the place of your hand until you choose.
function drawFind(item, i) {
  return button('card item found', () => send({ take: item.id }), el('span', 'top', el('span', '', item.name)), el('span', '', item.text),
    el('span', 'foot', el('span', 'dim', usesLeft(item)), el('kbd', '', String(i + 1))))
}

const takeNothing = () => button('card nothing', () => send({ refuse: true }), el('span', 'top', 'Take nothing'),
  el('span', 'dim', 'Makes no noise. Rummage again to see the next few'), el('span', 'foot', el('span'), el('kbd', '', '0')))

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

// Choose a technique, then the card it takes the place of.
function openLearn(picked) {
  const dialog = $('learn'), chosen = game.offer[picked]
  dialog.querySelector('.cards.offered').replaceChildren(...game.offer.map((c, i) => {
    const b = button(cardClass(c) + (i === picked ? ' picked' : ''), () => openLearn(i), ...face(c), el('span', 'foot', el('span', 'dim', c.from)))
    b.type = 'button'
    return b
  }))
  dialog.querySelector('h2').textContent = chosen && !chosen.replaces.length ? `You aren't using anything ${chosen.name} works with.` : chosen ? `What does ${chosen.name} replace on your ${chosen.from}?` : 'Choose one to see what it could replace.'
  dialog.querySelector('.cards.held').replaceChildren(...(chosen?.replaces ?? []).map(c => {
    const b = button(cardClass(c), () => {
      dialog.close()
      send({ learn: chosen.id, replace: c.id })
    }, ...face(c), el('span', 'foot', el('span', c.why ? 'bad' : 'dim', c.why || c.class)))
    b.type = 'button'
    b.disabled = !!c.why
    return b
  }))
  if (!dialog.open) dialog.showModal()
}

function deckCard(card) {
  const left = card.count - card.cleared
  const foot = el('span', 'foot', el('span', 'dim', card.cleared ? `${left ? `${card.cleared} ` : ''}${card.lasts ? 'gone for good' : 'cleared for this fight'}` : card.class), el('span', 'count', `×${card.count}`))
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

const learning = () => game.offer.length && !game.ending ? [button('main', () => openLearn(), el('span', '', 'Learn a technique'), el('kbd', '', 'T'), el('small', '', 'Choose one of these before your next fight'))] : []

function choice(c) {
  return button('', () => go(c.line), el('span', '', c.name), c.key ? el('kbd', '', c.key.toUpperCase()) : '', el('small', '', c.note))
}

function drawSide() {
  fill('conditions', game.auras.map(a => el('div', '', el('span', 'aura', auraName(a)), el('span', 'dim', ` ${a.text}`))))

  const row = (item, note, disabled, onclick) => {
    const b = button('', onclick, picture(itemSprite(item.id)), el('span', '', item.count > 1 ? `${item.count} ${item.name}s` : item.name), el('span', 'dim', note))
    b.title = item.text
    b.disabled = disabled
    return b
  }
  fill('belt', game.belt.map((c, i) => {
    if (game.between) return carried(c)
    const b = row(c, usesLeft(c) ? `quick, ${usesLeft(c)}` : 'quick', !c.playable, () => choose('belt', i))
    if (isSelected('belt', i)) b.classList.add('selected')
    return b
  }))
  fill('pack', together(game.pack).map(carried))
  fill('baggage', together(game.baggage).map(b => game.between && !b.drops ? carried(b) : row(b, `drop ${b.weight}`, !b.drops, () => send({ drop: b.id }))))
  $('baggage').hidden = false // it also says how much everything weighs

  const fresh = game.log.length - game.news
  $('log').replaceChildren(...game.log.slice(-200).map((text, i) => {
    const n = i + Math.max(0, game.log.length - 200)
    return el('p', /^(Round|Fight|Level) \d/.test(text) ? 'round' : n >= fresh ? 'new' : '', text)
  }))
  $('log').scrollTop = $('log').scrollHeight
}

// carried is something you can't use until the next fight.
function carried(item) {
  const e = el('div', 'carried', picture(itemSprite(item.id)), item.count > 1 ? `${item.count} ${item.name}s` : item.name)
  if (item.uses) e.append(el('span', 'dim', ` ${usesLeft(item)}`))
  e.title = item.text
  return e
}

// together makes three rations one row.
function together(items) {
  const counts = new Map()
  for (const item of items) {
    const kind = `${item.id} ${item.uses}` // a half-used flask isn't the same as a full one
    counts.set(kind, { ...item, count: (counts.get(kind)?.count ?? 0) + 1 })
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
  if (game.between ? rowKey(key) : fightKey(key)) e.preventDefault()
})

function rowKey(key) {
  const c = game.choices.find(c => c.key === key)
  if (c) return go(c.line), true
  if (key === 't' && game.offer.length && !game.ending) return openLearn(), true
  return false
}

function fightKey(key) {
  const card = current()
  if (game.rummaged.length) {
    if (game.rummaged[key - 1]) send({ take: game.rummaged[key - 1].id })
    if (key === '0' || key === 'Escape') send({ refuse: true })
    return key >= '0' && key <= '9' || key === 'Escape'
  }
  if (key >= '1' && key <= '9') return choose('hand', key - 1), true
  if (key === 'Escape') return $('cancel').click(), true
  if (key === 'Enter' && card?.negative) return clearIt(), true
  if (key === 'Enter' && card?.targets.length) return use(selected.from, card, { at: card.targets[aim].at }), true
  if (key.startsWith('Arrow') && card?.targets.length) return moveAim(key, card.targets.length), true
  const press = { e: 'end', a: 'ability', r: 'rummage' }[key]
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

const settings = { delve: 'delves', adventurer: 'adventurers', weapon: 'weapons', offhand: 'offhands' }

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
$('refuse').onclick = () => { $('learn').close(); send({ refuse: true }) }
$('continue').onclick = () => ask('POST', '/run', { continue: true })
$('end').onclick = () => send({ end: true })
$('ability').onclick = () => send({ ability: true })
$('rummage').onclick = () => send({ rummage: true })
$('clear').onclick = clearIt
$('cancel').onclick = () => { deselect(); error = ''; draw() }
ask('GET', '/run')
