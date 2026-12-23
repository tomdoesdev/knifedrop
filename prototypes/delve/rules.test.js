import { expect, test } from "bun:test";

// The rules live inside the page, so it stays one file you can just open.
const page = await Bun.file(new URL("./index.html", import.meta.url)).text();
new Function(page.match(/<script id="rules">([\s\S]*?)<\/script>/)[1])();

const D = globalThis.Delve;
// Boons and banes are off here, unless a test turns them on.
const PLAIN = { bane: 0, boon: 0, dread: 0 };
const begin = (settings, seed = 7, keeper = "bone", affixes = []) => D.start({ seed, packed: D.STARTER, settings: { ...PLAIN, ...settings }, keeper, affixes });

// board sets out a round exactly, with no fixed cards, for checking one rule.
let uid = 1000;
const make = (id, level = 1, from = "dungeon") => ({ uid: ++uid, id, level, from });
function board(cards, change = {}) {
  const G = begin({ calm: 1 });
  G.board = Array.from({ length: D.PLACES }, (_, i) => cards[i] ?? null);
  G.hand = [];
  return Object.assign(G, change);
}
// on stacks tools on a card, the way placing them would.
const on = (c, ...tools) => Object.assign(c, { stack: tools });
const total = (G) => G.hand.length + G.deck.length;
// belted fills the belt.
const belted = (G, ...ids) => { G.belt = Array.from({ length: D.SLOTS }, (_, i) => (ids[i] ? Object.assign(make(ids[i], 1, "belt"), { belt: i }) : null)); return G; };

test("the starter deck is a legal size, and others are refused", () => {
  expect(D.deckSize(D.STARTER)).toBe(D.DELVE_SIZE);
  expect(() => D.start({ seed: 1, packed: { kit: 3 }, keeper: "bone" })).toThrow("needs 15");
  expect(() => D.start({ seed: 1, packed: { kit: 15 }, keeper: "bone" })).toThrow("can't pack");
});

test("a level is 12 dungeon cards and 5 of yours", () => {
  const G = begin();
  expect(total(G)).toBe(17);
  expect(G.hand.length).toBe(7);
  expect([...G.hand, ...G.deck].filter((c) => c.from === "delve").length).toBe(5);
});

test("fixed cards can't be moved or covered", () => {
  const G = begin();
  const spot = G.board.findIndex(Boolean);
  expect(G.board[spot].from).toBe("fixed");
  expect(D.place(G, G.hand[0].uid, spot)).toBe(false);
  expect(D.takeBack(G, G.board[spot].uid)).toBe(false);
});

test("placing swaps, and taking back returns the card", () => {
  const G = begin({ fixed: 0 });
  const [a, b] = G.hand;
  D.place(G, a.uid, 0);
  D.place(G, b.uid, 0);
  expect(G.board[0]).toBe(b);
  expect(G.hand).toContain(a);
  D.takeBack(G, b.uid);
  expect(G.hand.length).toBe(7);
});

test("held cards stay in your hand, and you draw back up to seven", () => {
  const G = begin({ fixed: 0, hold: 0 });
  const held = G.hand.map((c) => c.uid);
  D.walk(G);
  expect(G.hand.map((c) => c.uid)).toEqual(held);
  expect(G.deck.length).toBe(10);
});

test("each card grows when it says it does", () => {
  const G = begin({ fixed: 0, hold: 0 });
  G.hand = [make("rats"), make("potion"), make("rope")];
  G.deck = [];
  D.walk(G);
  expect(G.phase).toBe("between");
  expect(G.hand.map((c) => c.level)).toEqual([2, 1, 1]);
  const [rats, potion, rope] = G.hand;
  D.goDown(G);
  expect([rats.level, potion.level, rope.level]).toEqual([2, 2, 1]);
});

test("a tool stacks on a card that fits, and moves with it", () => {
  const G = begin({ fixed: 0 });
  G.hand = [make("rope"), make("chasm"), make("rats"), make("cloak")];
  const [rope, chasm, rats, cloak] = G.hand;
  D.place(G, chasm.uid, 0);
  expect(D.place(G, cloak.uid, 0)).toBe(false);
  expect(D.place(G, rope.uid, 0)).toBe(true);
  expect([G.board[0], chasm.stack, G.hand.length]).toEqual([chasm, [rope], 2]);
  D.place(G, chasm.uid, 3);
  expect(G.board[3].stack).toEqual([rope]);
  D.place(G, rats.uid, 3); // swapping a card out gives you back what was on it
  expect([chasm.stack, G.hand.includes(rope), G.hand.includes(chasm)]).toEqual([[], true, true]);
  D.place(G, rope.uid, 3);
  D.takeBack(G, rope.uid);
  expect([rats.stack, G.board[3], G.hand.includes(rope)]).toEqual([[], rats, true]);
});

test("tools work on fixed cards, and only sacrificing puts one in a place of its own", () => {
  const G = board([make("ogre", 1, "fixed")], { threat: 15 });
  G.hand = [make("rope"), make("picks"), make("rats")];
  const [rope, picks, rats] = G.hand;
  expect(D.place(G, rats.uid, 0)).toBe(false);
  expect(D.place(G, rope.uid, 0)).toBe(true);
  expect(D.plan(G).fights[0].damage).toBe(4);
  expect(D.place(G, picks.uid, 1)).toBe(false);
  expect(D.sacrifice(G, picks.uid)).toBe(true);
  expect([G.board[1], picks.given]).toEqual([picks, true]);
  D.sacrifice(G, picks.uid);
  expect([G.board[1], picks.given, G.hand.includes(picks)]).toEqual([null, false, true]);
});

test("a card holds as many tools as its level", () => {
  const G = begin({ fixed: 0 });
  G.hand = [make("ogre"), make("lure"), make("sword"), make("rope")];
  const [ogre, lure, sword, rope] = G.hand;
  D.place(G, ogre.uid, 0);
  expect(D.place(G, sword.uid, 0)).toBe(true);
  expect(D.place(G, rope.uid, 0)).toBe(false);
  D.takeBack(G, sword.uid);
  for (const t of [lure, sword]) expect(D.place(G, t.uid, 0)).toBe(true); // a lure makes room for one more
  expect(D.place(G, rope.uid, 0)).toBe(false);
  D.takeBack(G, lure.uid); // and taking it off gives back what no longer fits
  expect([ogre.level, ogre.stack.length, G.hand.length]).toEqual([1, 1, 2]);
});

test("afterwards, a tool is lost or goes back into the deck", () => {
  const G = board([on(make("ogre", 2), make("sword"), make("rope"))]);
  const [sword, rope] = G.board[0].stack;
  D.walk(G);
  expect(D.cost(G, false)).toBe(3); // 13 strength, 3 power, 4 from the sword, then halved
  D.fight(G, false);
  expect([G.deck.includes(sword), G.deck.includes(rope), G.power]).toEqual([true, false, 3]);
});

test("each tool does what it says", () => {
  const after = (c, change = {}) => {
    const G = board([c], { threat: 10, ...change });
    D.walk(G);
    return G;
  };
  expect(after(on(make("scorched", 2), make("cloak"))).health).toBe(50);
  expect(after(on(make("flood", 2), make("cloak"))).strain).toBe(0);
  expect(after(on(make("door"), make("picks"))).threat).toBe(10);
  expect(after(on(make("chest"), make("picks"))).threat).toBe(10);
  expect(after(on(make("skeletons", 2), make("holy"))).fight.damage).toBe(2);
  expect(after(on(make("chasm"), make("potion")), { health: 20 }).health).toBe(24);
  const shut = after(on(make("grave"), make("holy")), { deck: [] });
  expect([shut.phase, shut.board[0].id, shut.deck.map((c) => c.id)]).toEqual(["walk", "grave", ["holy"]]);
  const open = after(make("grave"));
  expect([open.phase, open.board[0].id]).toEqual(["fight", "skeletons"]);
});

test("a lure makes a card harder and better, and taking it off undoes that", () => {
  const G = begin({ fixed: 0 });
  G.hand = [make("lure"), make("rats")];
  const [lure, rats] = G.hand;
  D.place(G, rats.uid, 0);
  D.place(G, lure.uid, 0);
  expect(rats.level).toBe(2);
  D.takeBack(G, lure.uid);
  expect(rats.level).toBe(1);
  D.place(G, lure.uid, 0);
  D.walk(G);
  D.fight(G, false);
  expect(G.board[0].id + G.board[0].level).toBe("trinket2");
  expect(D.canStack(make("lure"), make("rats", 3))).toBe(false);
});

// finish walks the rest of a row without pushing, and says what each fight cost.
function finish(G) {
  const costs = [];
  D.walk(G);
  const { rounds } = G;
  while (["walk", "choose", "fight"].includes(G.phase) && G.rounds === rounds) {
    if (G.phase === "choose") D.choose(G, null);
    else if (G.phase === "walk") D.step(G);
    else { costs.push(D.cost(G, false)); D.fight(G, false); }
  }
  return costs;
}

test("cards change the monsters on both sides of them", () => {
  const ogre = (...cards) => {
    const G = board(cards.map((c) => c === "ogre" ? make("ogre") : c));
    const said = D.plan(G).fights.map((f) => f.damage);
    expect(finish(G)).toEqual(said);
    return said[0];
  };
  expect(ogre("ogre")).toBe(8);
  expect(ogre(make("chest"), "ogre")).toBe(10);
  expect(ogre("ogre", make("chest"))).toBe(10);
  expect(ogre(on(make("chest"), make("picks")), "ogre")).toBe(8);
  expect(ogre(make("chasm"), "ogre")).toBe(10); // it's a chest by the time you get there
  expect(ogre(make("scorched"), "ogre")).toBe(4);
  expect(ogre("ogre", make("firetrap"))).toBe(4);
  expect(ogre(make("flood"), make("scorched"), "ogre")).toBe(9); // the fire's out, and you have a Strain
  expect(ogre(make("scorched"), null, "ogre")).toBe(8); // an empty place keeps them apart
  expect(ogre(make("rust"), "ogre")).toBe(9);
  expect(ogre("ogre", Object.assign(make("chest"), { given: true }))).toBe(8);
});

test("rats are stronger beside treasure, even what another monster left", () => {
  const G = board([make("skeletons"), make("rats", 1)]);
  expect(D.plan(G).fights.length).toBe(1);
  const apart = board([make("skeletons"), Object.assign(make("kit"), { given: true }), make("rats")]);
  expect(D.plan(apart).fights.map((f) => f.damage)).toEqual([4, 1]);
  const hungry = board([make("trinket"), make("rats")]);
  expect(D.plan(hungry).fights[0].damage).toBe(4);
});

test("water puts out fires, and camping beside one heals more", () => {
  const wet = board([make("flood"), make("scorched")]);
  finish(wet);
  expect(wet.health).toBe(50);
  const heals = (...cards) => {
    const G = board(cards, { health: 20 });
    finish(G);
    return G.health;
  };
  expect([heals(make("kit")), heals(make("kit"), make("scorched"))]).toEqual([24, 26]);
});

test("treasure is worth more or less depending on what's beside it", () => {
  const gold = (i, ...ids) => D.worth(ids.map((id) => make(id)), i).gold;
  expect(gold(0, "trinket")).toBe(15);
  expect(gold(1, "map", "trinket")).toBe(30);
  expect(gold(1, "map", "trinket", "map")).toBe(45);
  expect(gold(0, "trinket", "vault")).toBe(30);
  expect(gold(1, "bones", "bones", "bones")).toBe(45);
  expect(gold(0, "trinket", "scorched")).toBe(7);
  expect(gold(0, "trinket", "rust")).toBe(0);
});

test("a map between two monsters links them, and doubles what they both leave", () => {
  const G = board([make("rats"), make("map"), make("skeletons")]);
  const { fights, haul } = D.plan(G);
  expect(fights.map((f) => [f.cards.length, f.strength])).toEqual([[2, 15]]);
  finish(G);
  expect([G.gold, G.finds, G.health]).toEqual([110, 2, 38]); // both a level higher, then doubled
  expect([haul.gold, haul.finds]).toEqual([110, 2]);
});

test("a conductive card passes on everything, good and bad", () => {
  const strength = (...ids) => D.plan(board(ids.map((id) => make(id)))).fights[0].strength;
  expect([strength("chest", "map", "ogre"), strength("chest", "kit", "ogre")]).toEqual([13, 11]);
  expect(strength("scorched", "map", "ogre")).toBe(7);
  expect(strength("flood", "map", "scorched", "ogre")).toBe(11); // water reaches the fire
  const bones = ["bones", "map", "bones"].map((id) => make(id));
  expect(D.worth(bones, 0).gold).toBe(60);
  const maps = ["trinket", "map", "map"].map((id) => make(id));
  expect(D.worth(maps, 0).gold).toBe(45);
});

test("chains show only where something's really passing between cards", () => {
  const joins = (...cards) => D.chains(board(cards.map((c) => (typeof c === "string" ? make(c) : c)))).slice(1, cards.length);
  expect(joins("rats", "map", "skeletons")).toEqual(["fight", "fight"]);
  expect(joins("rats", "kit", "skeletons")).toEqual([null, null]);
  expect(joins("ogre", "scorched")).toEqual(["effect"]);
  expect(joins("scorched", null, "ogre")).toEqual([null, null]);
  expect(joins("rats", "map", null, "skeletons")).toEqual(["effect", null, null]);
  expect(joins("chest", make("ogre", 3))).toEqual([null]); // it can't get any stronger
  expect(joins("flood", "scorched", "ogre")).toEqual(["effect", null]); // the fire's out
  expect(joins("map", "door")).toEqual([null]);
  expect(joins("skeletons", "map", "door", "rats")).toEqual(["effect", "effect", "effect"]); // the door becomes a vault, which conducts too
  const G = board([make("rats"), make("skeletons"), make("map")]);
  const before = D.chains(G);
  D.walk(G);
  expect([G.phase, D.chains(G)]).toEqual(["fight", before]);
});

test("monsters of the same kind merge into one encounter, and come apart again", () => {
  const G = begin({ fixed: 0 });
  G.board[2] = make("rats", 1, "fixed");
  G.hand = [make("rats", 2), make("rats"), make("rats"), make("skeletons"), make("lure")];
  const [big, small, extra, bones, lure] = G.hand;
  expect(D.place(G, bones.uid, 2)).toBe(false);
  expect([D.place(G, big.uid, 2), D.place(G, small.uid, 2), D.place(G, extra.uid, 2)]).toEqual([true, true, false]);
  const swarm = G.board[2];
  expect([D.title(swarm), swarm.level, G.hand.length]).toEqual(["Swarm of Rats", 2, 3]);
  D.place(G, lure.uid, 2);
  expect(swarm.level).toBe(3);
  D.takeBack(G, big.uid);
  expect([D.title(swarm), swarm.level, big.level]).toEqual(["Pack of Rats", 2, 2]);
  D.takeBack(G, small.uid);
  D.takeBack(G, lure.uid);
  expect([D.title(swarm), swarm.level, "own" in swarm, G.hand.length]).toEqual(["Rats", 1, false, 5]);

  D.place(G, small.uid, 0);
  D.place(G, extra.uid, 0);
  D.place(G, small.uid, 4); // the pack moves as one
  expect([D.title(G.board[4]), G.board[0]]).toEqual(["Pack of Rats", null]);
  D.takeBack(G, small.uid);
  expect(G.hand.length).toBe(5);
});

test("merging changes the fight instead of adding up strength", () => {
  const fight = (id, n) => {
    const c = Object.assign(make(id), { pile: Array.from({ length: n - 1 }, () => make(id)) });
    const G = board([c], { threat: 10 });
    const said = D.plan(G).fights[0];
    D.walk(G);
    const push = D.worthPushing(G);
    D.fight(G, false);
    expect(50 - G.health).toBe(said.damage);
    return [said.strength, said.damage, G.strain, push, G.threat, G.board[0].level, G.pieces, G.beaten];
  };
  // Beating them calms threat by 1 for each health here, as in the other tests.
  expect(fight("rats", 2)).toEqual([4, 1, 1, false, 9, 2, 1, 2]);
  expect(fight("rats", 3)).toEqual([4, 1, 2, false, 9, 3, 1, 3]);
  expect(fight("skeletons", 1)).toEqual([7, 4, 0, true, 6, 1, 1, 1]);
  expect(fight("skeletons", 2)).toEqual([7, 6, 0, true, 6, 2, 1, 2]);
  expect(fight("skeletons", 3)).toEqual([7, 8, 0, true, 6, 3, 1, 3]);
  expect(fight("ogre", 2)).toEqual([11, 8, 0, false, 2, 2, 1, 2]);
  expect(fight("hound", 2)).toEqual([9, 6, 0, true, 12, 2, 1, 2]);
});

test("the key gives you back monsters you merged with the dungeon's, and the Keeper counts them", () => {
  const swarm = () => Object.assign(make("rats", 1, "fixed"), { own: 1, pile: [make("rats"), make("rats")] });
  const G = board([make("key"), swarm()], { key: true });
  D.walk(G);
  expect(G.hand.map((c) => c.id)).toEqual(["rats", "rats"]);
  const full = board([make("door"), swarm()], { threat: 99, seen: 4 });
  D.walk(full);
  expect([full.phase, full.fight.extra]).toEqual(["keeper", 2]);
});

test("your belt is always there, costs no threat, and each tool on it works once", () => {
  const G = belted(board([make("door"), make("chest")]), "picks", "rope");
  const [picks, rope] = G.belt;
  expect(D.holding(G)).toBe(0);
  D.place(G, picks.uid, 0);
  expect(G.belt[0]).toBe(null);
  D.takeBack(G, picks.uid);
  expect([G.belt[0], G.hand.length]).toEqual([picks, 0]);
  D.place(G, picks.uid, 0);
  D.walk(G);
  D.choose(G, null);
  // Lockpicks from your hand would go back into the deck.
  expect([G.threat, G.belt, G.deck.includes(picks)]).toEqual([0, [null, rope], false]);
  D.goDown(Object.assign(G, { phase: "between" }));
  expect(G.belt).toEqual([null, rope]);
});

test("a belt tool works while you're walking, but only on what's ahead", () => {
  const G = belted(board([make("map"), make("ogre"), make("chasm")]), "rope", "sword");
  G.hand = [make("rope")];
  const [rope, sword] = G.belt;
  D.walk(G);
  expect(D.place(G, G.hand[0].uid, 1)).toBe(false); // not from your hand
  expect(D.place(G, sword.uid, 1)).toBe(true);
  expect(D.takeBack(G, sword.uid)).toBe(true);
  expect(D.place(G, sword.uid, 1)).toBe(true);
  D.step(G);
  expect(D.cost(G, false)).toBe(4);
  D.fight(G, false);
  expect([D.place(G, rope.uid, 1), D.place(G, rope.uid, 2)]).toEqual([false, true]);
  D.step(G);
  expect([G.health, G.belt]).toEqual([46, [null, null]]); // each works once
});

test("you refill your belt from your hand, which saves holding the card", () => {
  const G = belted(begin({ fixed: 0 }), "rope");
  G.board = [make("door"), ...Array(6).fill(null)];
  G.hand = [make("picks"), make("map"), make("sword")];
  const [picks, map, sword] = G.hand;
  expect(D.holding(G)).toBe(3);
  expect([D.buckle(G, map.uid), D.buckle(G, picks.uid, 0), D.buckle(G, picks.uid), D.buckle(G, sword.uid)]).toEqual([false, false, true, false]);
  expect([D.holding(G), G.belt[1]]).toEqual([2, picks]);
  // You can change your mind until you walk.
  expect([D.takeBack(G, picks.uid), D.holding(G), D.takeBack(G, G.belt[0].uid)]).toEqual([true, 3, false]);
  // Refill the slot while its tool is on a card, and there's no room for it to go back.
  D.buckle(G, picks.uid);
  D.place(G, picks.uid, 0);
  D.buckle(G, sword.uid);
  D.takeBack(G, picks.uid);
  expect([G.belt[1], G.hand.includes(picks), "belt" in picks]).toEqual([sword, true, false]);
  D.walk(G);
  D.choose(G, null);
  Object.assign(G, { phase: "place" });
  expect([D.takeBack(G, sword.uid), D.buckle(G, picks.uid)]).toEqual([false, false]);
});

test("a belt only starts with tools, and only as many as it holds", () => {
  const start = (...belt) => D.start({ seed: 1, packed: D.STARTER, keeper: "bone", belt });
  expect(start("picks", "picks").belt.map((t) => t.id)).toEqual(["picks", "picks"]);
  expect(() => start("map")).toThrow("on a belt");
  expect(() => start("picks", "rope", "potion")).toThrow("only holds 2");
});

test("your belt works on the Keeper", () => {
  const G = belted(board([], { threat: 100 }), "holy", "sword");
  D.walk(G);
  const [holy] = G.belt;
  expect([D.useOnKeeper(G, holy.uid), G.belt[0], D.useOnKeeper(G, holy.uid)]).toEqual([true, null, false]);
});

// ground sets out a row with boons and banes in it.
const ground = (cards, grounds, change = {}) => board(cards, { grounds: Array.from({ length: D.PLACES }, (_, i) => grounds[i] ?? null), ...change });

test("boons and banes only do anything in a place you leave empty", () => {
  const after = (id, card = null) => {
    const G = ground([card], [id], { health: 20, threat: 10 });
    G.deck = [];
    G.settings.pieces = 9;
    D.walk(G);
    return [G.health, G.threat, G.gold];
  };
  expect(after("shrine")).toEqual([26, 10, 0]);
  expect(after("alcove")).toEqual([20, 10, 15]);
  expect(after("wire")).toEqual([20, 14, 0]);
  for (const id of ["shrine", "alcove", "wire"]) expect(after(id, make("map"))).toEqual([20, 10, 0]);
});

test("a loose floor weakens you for the next fight only, and the row says so", () => {
  const G = ground([null, make("ogre"), null, make("ogre")], ["floor"]);
  expect(D.plan(G).fights.map((f) => f.damage)).toEqual([11, 8]);
  expect(finish(G)).toEqual([11, 8]);
  const late = ground([make("ogre"), null], [null, "floor"]);
  expect(finish(late)).toEqual([8]); // too late to matter
  expect(late.shaken).toBe(0);
});

test("threat makes banes more likely, and praying turns them into boons", () => {
  const G = board([make("prayer")]);
  Object.assign(G.settings, { bane: 15, boon: 10, dread: 8 });
  expect(D.odds(G)).toEqual({ bane: 15, boon: 10 });
  G.seen = 2;
  expect(D.odds(G)).toEqual({ bane: 31, boon: 10 });
  D.walk(G);
  expect(D.odds(G)).toEqual({ bane: 16, boon: 25 });
  G.phase = "between";
  D.goDown(G);
  expect(D.odds(G)).toEqual({ bane: 31, boon: 10 });
});

test("the dungeon rolls what it says it will, and never under its own cards", () => {
  const seen = { bane: 0, boon: 0 };
  let places = 0;
  for (let seed = 1; seed <= 2000; seed++) {
    const G = begin({ bane: 30, boon: 20 }, seed);
    G.board.forEach((c, i) => {
      if (c) return expect(G.grounds[i]).toBe(null);
      places++;
      if (G.grounds[i]) seen[D.GROUNDS[G.grounds[i]].kind]++;
    });
  }
  expect(Math.round((100 * seen.bane) / places)).toBeCloseTo(30, -1);
  expect(Math.round((100 * seen.boon) / places)).toBeCloseTo(20, -1);
});

test("a face-down map doesn't link anything, and one that's last in the row is still walked", () => {
  const hidden = board([make("rats"), Object.assign(make("map"), { given: true }), make("rats")]);
  expect(D.plan(hidden).fights.length).toBe(2);
  const end = board([make("rats"), make("map")]);
  D.walk(end);
  D.fight(end, false);
  D.step(end);
  expect(end.at).toBe(1);
});

test("treasure isn't yours until the round ends, so the Keeper can cost you it", () => {
  const G = board([make("rats"), make("door"), make("map")], { threat: 99, seen: 4 });
  D.walk(G);
  D.fight(G, false);
  expect([G.board[0].id, G.gold]).toEqual(["trinket", 0]);
  D.step(G);
  expect([G.phase, G.gold, G.finds]).toEqual(["keeper", 0, 0]);
});

test("what the page says before you walk is what happens", () => {
  let seed = 1;
  const roll = (n) => { seed = (seed * 48271) % 2147483647; return seed % n; };
  // Some cards are only ever what another one turns into, so you never walk up to them.
  const left = ["trinket", "bones", "hoard", "collar", "vault"];
  const ids = Object.keys(D.CARDS).filter((id) => !D.CARDS[id].on && !left.includes(id));
  const tools = Object.keys(D.CARDS).filter((id) => D.CARDS[id].on);
  let fights = 0;
  for (let i = 0; i < 5000; i++) {
    const row = Array.from({ length: D.PLACES }, () => (roll(5) ? make(ids[roll(ids.length)], 1 + roll(3)) : null));
    const G = board(row, { health: 9999, maxHealth: 9999, power: 3 + roll(8), strain: roll(4), threat: 45, seen: 4 });
    G.hand = [];
    for (const c of row) {
      if (!c) continue;
      if (roll(8) === 0 && D.canGive(c)) c.given = true;
      for (let n = 0; n < 2; n++) {
        const t = make(tools[roll(tools.length)], 1 + roll(3));
        G.hand.push(t);
        if (!D.place(G, t.uid, row.indexOf(c))) G.hand.pop();
      }
    }
    for (const c of row) if (c && D.CARDS[c.id].kind === "monster" && roll(3) === 0) { const m = make(c.id, 1 + roll(3)); G.hand.push(m); if (!D.place(G, m.uid, row.indexOf(c))) G.hand.pop(); }
    G.deck = [];
    G.grounds = row.map(() => (roll(3) ? null : ["floor", "shrine"][roll(2)]));
    const { fights: said, haul } = D.plan(G);
    const costs = finish(G);
    if (G.fight?.keeper) continue; // threat filled, so they never got to the end
    fights += costs.length;
    expect(costs).toEqual(said.map((f) => f.damage));
    expect([G.gold, G.finds, G.collars]).toEqual([haul.gold, haul.finds, haul.collars]);
  }
  expect(fights).toBeGreaterThan(1000);
});

test("threat can't drop below a level once you've reached it", () => {
  const give = (threat, seen) => {
    const G = board([Object.assign(make("potion", 2), { given: true })], { threat, seen });
    D.walk(G);
    return G.threat;
  };
  expect([give(30, 1), give(19, 0), give(59, 2)]).toEqual([20, 1, 41]);
});

test("tools you're still holding can help against the Keeper", () => {
  const G = board([make("door"), on(make("rats"), make("sword"))], { threat: 96, seen: 4 });
  G.hand = [make("holy"), make("cloak")];
  D.walk(G);
  expect([G.phase, G.hand.map((c) => c.id)]).toEqual(["keeper", ["holy", "cloak", "sword"]]);
  const [holy, cloak] = G.hand;
  const before = D.keeperCost(G, false);
  expect([D.useOnKeeper(G, cloak.uid), D.useOnKeeper(G, holy.uid)]).toEqual([false, true]);
  expect(before - D.keeperCost(G, false)).toBe(4);
});

test("every obstacle has a reward, and rope gets it without the price", () => {
  const face = (id, change = {}, level = 1) => {
    const G = board([make(id, level)], { threat: 50, seen: 2, health: 30, ...change });
    D.walk(G);
    return G;
  };
  expect([face("door").threat, face("door").phase]).toEqual([56, "choose"]);
  expect([face("flood", {}, 2).strain, face("flood").phase]).toEqual([2, "choose"]);
  for (const id of ["grave", "rust", "firetrap"]) expect(face(id).threat).toBe(40);

  const G = board([on(make("rust"), make("rope"))], { threat: 50, seen: 2 });
  D.walk(G);
  expect([G.power, G.threat]).toEqual([3, 40]);
});

test("once you've dealt with a card, it becomes something else", () => {
  const G = board([make("chasm", 1, "fixed"), make("door", 2)]);
  D.walk(G);
  expect([G.health, G.board[0].id, G.phase, G.threat]).toEqual([46, "chest", "choose", 0]);
  D.choose(G, null);
  D.step(G);
  expect(G.board[1].id + G.board[1].level).toBe("vault2");
});

test("both sides of an obstacle grow", () => {
  const G = board([make("chasm", 3)]);
  D.walk(G);
  expect([G.health, G.board[0].id, G.board[0].level]).toEqual([42, "chest", 3]);
  const door = board([make("door", 2)], { health: 20 });
  D.walk(door);
  expect(door.threat).toBe(9);
  const rust = board([make("rust", 2)], { threat: 50, seen: 1 });
  D.walk(rust);
  expect([rust.power, rust.threat]).toEqual([1, 35]);
});

test("clearing an obstacle offers three cards as strong as it was, and you can say no", () => {
  const G = board([on(make("flood", 3), make("cloak"))]);
  const before = G.deck.length + 1; // the cloak goes back in
  D.walk(G);
  expect(G.offer.length).toBe(3);
  for (const c of G.offer) expect(c.level).toBe(D.CARDS[c.id].grow === "never" ? 1 : 3);
  expect(D.step(G)).toBe(false);
  expect(D.choose(G, -1)).toBe(false);
  expect(D.price(make("potion", 3))).toBe(8);
  const picked = G.offer[0];
  D.choose(G, picked.uid);
  expect([G.deck.length, G.deck.includes(picked), G.phase]).toEqual([before + 1, true, "walk"]);

  const no = board([make("door")]);
  const size = no.deck.length;
  D.walk(no);
  D.choose(no, null);
  expect([no.deck.length, no.phase]).toEqual([size, "walk"]);
});

test("nasty cards don't offer you anything, and the Keeper doesn't wait for you to choose", () => {
  const nasty = board([make("rust")]);
  D.walk(nasty);
  expect(nasty.phase).toBe("walk");
  const full = board([make("door")], { threat: 95, seen: 4 });
  D.walk(full);
  expect([full.phase, full.offer]).toEqual(["keeper", null]);
});

test("every monster leaves its own treasure where it stood, as strong as it was", () => {
  const drops = { rats: "trinket", skeletons: "bones", ogre: "hoard", hound: "collar" };
  for (const [id, left] of Object.entries(drops)) {
    const G = board([null, make(id, 2)]);
    D.walk(G);
    D.fight(G, false);
    expect([G.board[1].id, G.board[1].level, G.phase]).toEqual([left, 2, "walk"]);
  }
  expect(() => D.start({ seed: 1, packed: { ...D.STARTER, cloak: 0, collar: 1 }, keeper: "bone" })).toThrow("can't pack");
});

test("each collar you gather makes the Keeper weaker", () => {
  const G = board([make("hound")]);
  finish(G);
  Object.assign(G, { threat: 100, hand: [], board: Array(D.PLACES).fill(null) });
  D.walk(G);
  expect([G.phase, G.collars]).toEqual(["keeper", 1]);
  expect(G.fight.attack).toBe(Math.round(D.KEEPERS.bone.attack * 0.9));
});

test("you can pack your own obstacles, but not nasty cards", () => {
  const packed = { ...D.STARTER, cloak: 0, holy: 0, chasm: 2 };
  const G = D.start({ seed: 1, packed, keeper: "bone" });
  expect([...G.hand, ...G.deck, ...G.delve].filter((c) => c.id === "chasm" && c.from === "delve").length).toBe(2);
  expect(() => D.start({ seed: 1, packed: { ...packed, chasm: 0, rust: 2 }, keeper: "bone" })).toThrow("can't pack");
});

test("hold an obstacle twice, and it blocks your way", () => {
  const G = begin({ fixed: 0, hold: 0 });
  G.hand = [make("chasm"), make("rats")];
  const [chasm, rats] = G.hand;
  D.walk(G);
  expect([chasm.level, G.hand.includes(chasm)]).toEqual([2, true]);
  D.walk(G);
  expect([chasm.level, G.hand.includes(chasm), G.board.includes(chasm)]).toEqual([3, false, true]);
  expect(D.takeBack(G, chasm.uid)).toBe(false);
  expect([rats.level, G.hand.includes(rats)]).toEqual([3, true]);
});

test("dying to an obstacle gives you nothing", () => {
  const G = board([make("chasm")], { health: 2, threat: 50, seen: 4 });
  D.walk(G);
  expect([G.outcome, G.threat]).toEqual(["dead", 50]);
});

test("pushing halves the damage, for a Strain", () => {
  const G = board([make("ogre")]);
  D.walk(G);
  expect([D.cost(G, false), D.cost(G, true)]).toEqual([8, 4]);
  D.fight(G, true);
  expect([G.health, G.strain, D.power(G)]).toEqual([46, 1, 2]);
});

test("a fight lowers threat by the health it costs, however you soften it", () => {
  const drop = (level) => {
    const G = board([make("skeletons", level)], { threat: 19 });
    D.walk(G);
    D.fight(G, false);
    return 19 - G.threat;
  };
  expect([drop(1), drop(3)]).toEqual([4, 8]);
});

test("fights don't lower threat unless you change the setting", () => {
  const G = begin();
  Object.assign(G, { threat: 15, hand: [], board: [make("ogre"), ...Array(D.PLACES - 1).fill(null)] });
  expect(D.plan(G).fights[0].calm).toBe(0);
  D.walk(G);
  D.fight(G, false);
  expect(G.threat).toBe(15);
});

test("softening a fight doesn't cost you any calm", () => {
  for (const [id, push] of [[null, true], ["rope", false], ["sword", false]]) {
    const G = board([on(make("ogre"), ...(id ? [make(id)] : []))], { threat: 19 });
    D.walk(G);
    D.fight(G, push);
    expect(G.threat).toBe(11);
    expect(G.health).toBeGreaterThan(42);
  }
});

test("monsters side by side fight together, and an empty place splits them up", () => {
  const apart = board([make("skeletons"), null, make("skeletons")]);
  expect(D.plan(apart).fights.map((f) => [f.cards.length, f.damage])).toEqual([[1, 4], [1, 4]]);
  const G = board([null, make("skeletons"), make("skeletons"), make("kit"), make("rats")]);
  expect(D.plan(G).fights.map((f) => [f.cards.length, f.damage])).toEqual([[2, 11], [1, 1]]);
  D.walk(G);
  expect(D.cost(G, false)).toBe(11);
  D.fight(G, false);
  expect([G.at, G.beaten, G.fights, G.pieces, G.health]).toEqual([2, 2, 1, 1, 39]);
  D.step(G);
  expect(G.board[G.at].id).toBe("kit");
});

test("some monsters are harder together, and different ones leave better treasure", () => {
  const won = (...ids) => {
    const G = board(ids.map((id) => make(id)));
    D.walk(G);
    const { strength } = G.fight;
    D.fight(G, false);
    return [strength, G.strain, G.board.filter(Boolean).map((c) => c.id + c.level)];
  };
  expect(won("rats", "skeletons")).toEqual([15, 0, ["trinket2", "bones2"]]);
  expect(won("ogre", "rats")).toEqual([15, 1, ["hoard2", "trinket2"]]);
  expect(won("hound", "ogre")).toEqual([22, 0, ["collar2", "hoard2"]]);
  expect(won("rats", "rats")).toEqual([8, 0, ["trinket1", "trinket1"]]);
});

test("monsters get stronger with each threat level, and deeper down", () => {
  const G = board([]);
  const rats = make("rats");
  expect(D.strengthOf(G, rats)).toBe(4);
  G.seen = 3;
  expect(D.strengthOf(G, rats)).toBe(7);
  G.seen = 0;
  G.level = 3;
  expect(D.strengthOf(G, rats)).toBe(8);
});

test("three fights or obstacles make a key, straight into your hand", () => {
  const G = board([make("rust"), make("rats"), make("grave"), make("rust")]);
  D.walk(G);
  expect([G.pieces, G.key]).toEqual([1, false]);
  D.step(G);
  D.fight(G, false);
  D.step(G);
  expect([G.key, G.hand.map((c) => c.id)]).toEqual([true, ["key"]]);
  D.step(G);
  expect(G.hand.length).toBe(1);
  expect(D.sacrifice(G, G.hand[0].uid)).toBe(false);
});

test("the key skips the dungeon's cards, but yours come back to your hand", () => {
  const G = board([make("key"), make("ogre", 1, "fixed"), make("rats"), Object.assign(make("sword"), { given: true })], { key: true });
  D.walk(G);
  expect([G.phase, G.hand.map((c) => c.id), G.threat, G.health]).toEqual(["between", ["rats", "sword"], 3, 50]);
  expect(G.hand[1].given).toBe(false);
  D.goDown(G);
  expect([G.level, G.pieces, G.key]).toEqual([2, 0, false]);

  const last = board([make("key")], { level: 3, key: true });
  D.walk(last);
  expect(last.phase).toBe("keeper");
});

test("with an empty deck, you go down anyway, but not having a key costs threat", () => {
  const without = board([], { deck: [] });
  D.walk(without);
  expect([without.phase, without.threat]).toEqual(["between", 10]);
  const spare = board([], { deck: [], key: true });
  spare.hand = [make("key")];
  D.walk(spare);
  expect([spare.phase, spare.threat, spare.hand.length]).toEqual(["between", 1, 0]);
});

test("five Strain become Exhaustion", () => {
  const G = board([make("flood", 2)], { strain: 3 });
  D.walk(G);
  expect([G.strain, G.exhaustion, G.maxHealth]).toEqual([0, 1, 40]);
});

test("a threat level adds two nasty cards, once, and they stay when it drops", () => {
  const G = board([make("door"), Object.assign(make("sword"), { given: true }), make("door")], { threat: 15 });
  const before = G.deck.length;
  D.walk(G);
  expect([G.seen, G.deck.length]).toEqual([1, before + 2]);
  D.choose(G, null);
  D.step(G);
  expect(G.threat).toBe(20);
  G.threat = 15;
  D.step(G);
  expect([G.seen, G.deck.length]).toEqual([1, before + 2]);
});

test("full threat brings the Keeper at once, with the monsters you never faced", () => {
  const G = board([make("door"), make("rats"), make("prayer")], { threat: 95, seen: 4 });
  G.hand = [make("ogre")];
  D.walk(G);
  expect(G.phase).toBe("keeper");
  expect(G.fight.extra).toBe(2);
});

test("you can only leave between levels", () => {
  const G = begin();
  expect(D.leave(G)).toBe(false);
  G.phase = "between";
  D.leave(G);
  expect(G.outcome).toBe("left");
});

test("you get the Keeper you chose", () => {
  for (const keeper of Object.keys(D.KEEPERS)) {
    const G = begin({}, 7, keeper);
    G.threat = 95;
    G.board = Array(D.PLACES).fill(null);
    D.walk(G);
    expect(G.fight.keeper).toBe(keeper);
  }
  expect(() => begin({}, 7, "nobody")).toThrow("no keeper");
});

test("each affix does what it says", () => {
  const G = begin({}, 7, "bone", ["restless", "crowded", "watched"]);
  expect(G.board.filter(Boolean).length).toBe(2);
  const growing = [...G.hand, ...G.deck].filter((c) => D.CARDS[c.id].grow === "round");
  expect(growing.every((c) => c.level === 2)).toBe(true);
  G.board = Array(D.PLACES).fill(null);
  const good = G.hand.find((c) => !D.bad(c));
  expect(D.holdCost(G, good)).toBe(2);
  const held = D.holding(G);
  D.walk(G);
  expect(G.threat).toBe(held);

  const hungry = board([on(make("rust"), make("rope"), make("potion"))], { health: 10, affixes: ["famine"] });
  D.walk(hungry);
  expect(hungry.health).toBe(14);

  const cursed = board([make("door")], { threat: 15, affixes: ["cursed"] });
  const before = cursed.deck.length;
  D.walk(cursed);
  expect(cursed.deck.length).toBe(before + 3);

  const furious = board([], { threat: 100, affixes: ["furious"] });
  D.walk(furious);
  expect(furious.fight.attack).toBe(Math.round(D.KEEPERS.bone.attack * 1.2));
});

test("only beating the Keeper fills the chest, and difficulty and finds add to it", () => {
  const win = (affixes, finds) => {
    const G = begin({}, 7, "bone", affixes);
    Object.assign(G, { threat: 95, power: 99, finds, board: Array(D.PLACES).fill(null) });
    D.walk(G);
    while (G.phase === "keeper") D.fight(G, false);
    expect(G.outcome).toBe("won");
    return G.loot;
  };
  const easy = win([], 0), greedy = win([], 2), hard = win(Object.keys(D.AFFIXES), 0);
  expect([easy.items.length, greedy.items.length, hard.items.length]).toEqual([4, 6, 10]);
  expect(new Set(greedy.items.map((it) => it.name)).size).toBe(6);
  expect(easy.items.at(-1).name).toBe("Crown of the Bone King");
  expect(hard.gold).toBeGreaterThan(easy.gold);
  const G = begin();
  G.phase = "between";
  D.leave(G);
  expect(G.loot).toBe(null);
});

test("holding cards adds threat, and bad ones add more as they grow", () => {
  const G = begin({ fixed: 0 });
  G.hand = [make("potion"), make("sword", 3), make("chasm", 2)];
  expect(D.holding(G)).toBe(6);
  D.walk(G);
  expect(G.threat).toBe(6);
  G.hand = [make("rats"), make("rats", 2), make("rats", 3)];
  expect(D.holding(G)).toBe(12);
  const empty = board([], { threat: 10 });
  D.walk(empty);
  expect(empty.threat).toBe(10);
});

test("a sacrificed card lowers threat instead of working, and makes the Keeper stronger", () => {
  const G = begin({ fixed: 0 });
  G.threat = 50;
  G.seen = 1;
  G.hand = [make("chest", 2), make("rats")];
  const [chest, rats] = G.hand;
  D.place(G, chest.uid, 0);
  D.place(G, rats.uid, 1);
  expect(D.sacrifice(G, rats.uid)).toBe(false);
  expect(D.sacrifice(G, chest.uid)).toBe(true);
  D.walk(G);
  expect([G.threat, G.power, G.fed]).toEqual([32, 3, 8]);

  const back = begin({ fixed: 0 });
  back.hand = [make("potion")];
  const [card] = back.hand;
  D.place(back, card.uid, 0);
  D.sacrifice(back, card.uid);
  D.takeBack(back, card.uid);
  expect(card.given).toBe(false);

  const fed = board([], { threat: 100, fed: 20 });
  D.walk(fed);
  expect(fed.fight.attack).toBe(Math.round(D.KEEPERS.bone.attack * 1.2));
});

test("the first place is always free, even from obstacles that block your way", () => {
  for (let seed = 1; seed <= 60; seed++) {
    const G = begin({ fixed: 5 }, seed);
    expect(G.board[0]).toBe(null);
    G.hand = [make("chasm", 2), make("door", 2), make("flood", 2)];
    G.board = Array(D.PLACES).fill(null);
    D.walk(G);
    expect(G.board[0]).toBe(null);
  }
});

test("you can't push for nothing", () => {
  const G = board([make("rats")]);
  D.walk(G);
  expect([D.cost(G, false), D.worthPushing(G), D.fight(G, true), G.strain]).toEqual([1, false, false, 0]);
  D.fight(G, false);
  expect(G.phase).toBe("walk");
});

test("the log says where threat got to, and it always adds up", () => {
  for (let seed = 1; seed <= 100; seed++) {
    let threat = 0;
    for (const { text } of play(seed).log) {
      const found = text.match(/Threat (\d+) → (\d+)/);
      if (!found) continue;
      expect(Number(found[1])).toBe(threat);
      threat = Number(found[2]);
    }
  }
});

// Plays without thinking, to check that nothing breaks or gets stuck. It says
// nothing about balance.
function play(seed) {
  const keepers = Object.keys(D.KEEPERS);
  const G = begin({ bane: 15, boon: 10, dread: 8 }, seed, keepers[seed % 3], Object.keys(D.AFFIXES).filter((_, i) => (seed >> i) & 1));
  belted(G, ...D.BELT);
  let turns = 0;
  while (G.phase !== "over") {
    if (++turns > 5000) throw new Error(`seed ${seed} never ends`);
    if (G.phase === "place") {
      G.board.forEach((c, i) => { if (!c && G.hand.length && (seed + i + turns) % 4) { const { uid } = G.hand[0]; const t = G.board.findIndex((b) => b && (D.canStack(G.hand[0], b) || D.canMerge(G.hand[0], b))); D.place(G, uid, t >= 0 ? t : i); if ((seed + turns + i) % 5 === 0) D.sacrifice(G, uid); } });
      D.walk(G);
    } else if (G.phase === "walk") {
      for (const t of G.belt) if (t) D.place(G, t.uid, G.board.findIndex((b, i) => b && i > G.at && D.canStack(t, b)));
      D.step(G);
    }
    else if (G.phase === "choose") D.choose(G, turns % 5 ? G.offer[turns % G.offer.length].uid : null);
    else if (G.phase === "between") D.goDown(G);
    else D.fight(G, turns % 2 === 0);
    if (G.health < 0 || G.strain > 4 || G.threat < 0 || G.threat > 100) throw new Error(`seed ${seed} went out of range`);
  }
  return G;
}

test("moving cards around never loses or copies one", () => {
  let seed = 5;
  const roll = (n) => { seed = (seed * 48271) % 2147483647; return seed % n; };
  const everything = (G) => [...G.hand, ...G.belt, ...G.board].filter(Boolean).flatMap((c) => [c, ...(c.stack ?? []), ...(c.pile ?? [])].map((x) => x.uid)).sort((a, b) => a - b);
  for (let i = 0; i < 300; i++) {
    const G = belted(begin({ fixed: 2 }, i + 1), "picks", "lure");
    G.hand = ["rats", "rats", "rats", "skeletons", "skeletons", "lure", "sword", "potion", "chest", "map"].map((id) => make(id, 1 + roll(3)));
    const before = everything(G);
    const levels = new Map([...G.hand, ...G.board].filter(Boolean).map((c) => [c.uid, c.level]));
    for (let n = 0; n < 60; n++) {
      const uid = before[roll(before.length)];
      [() => D.place(G, uid, roll(D.PLACES)), () => D.place(G, uid, roll(D.PLACES)), () => D.takeBack(G, uid), () => D.sacrifice(G, uid), () => D.buckle(G, uid)][roll(5)]();
      expect(everything(G)).toEqual(before);
      for (const c of G.board) if (c) expect([(c.stack?.length ?? 0) <= c.level, D.pile(c).length <= D.PILE]).toEqual([true, true]);
    }
    for (const c of [...before]) D.takeBack(G, c);
    for (const c of [...G.board]) if (c?.pile) for (const m of [...c.pile]) D.takeBack(G, m.uid);
    for (const c of [...G.board]) if (c?.stack) for (const t of [...c.stack]) D.takeBack(G, t.uid);
    for (const c of [...G.hand, ...G.board].filter(Boolean)) if (levels.has(c.uid)) expect(c.level).toBe(levels.get(c.uid));
  }
});

test("whole runs always finish, and the same seed gives the same run", () => {
  for (let seed = 1; seed <= 500; seed++) play(seed);
  expect(play(42).log).toEqual(play(42).log);
});
