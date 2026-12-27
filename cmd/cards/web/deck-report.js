// What there is to say about a deck. docs/decks.md explains each of these.
import { make } from "./make.js";

const whole = (n) => `${Math.round(n)}%`;
const one = (n) => n.toFixed(1);
const chance = (n) => (n > 0 && n < 1 ? "under 1%" : whole(n));

const leans = { attack: "It’s attack-heavy.", defense: "It’s defense-heavy.", "": "It’s even." };
const shorts = {
  draws: "You’ll run out of cards while you still have exertion, so cards that cost more would make better use of each draw.",
  exertion: "That isn’t many, so some cheaper cards would help.",
  "": "Discarding the rest helps you recover for the next turn.",
};

// Why a deck's score moves, in one card's words, and then in the whole deck's.
const because = {
  "better draws": "it’s worth more than your average draw",
  "worse draws": "it’s worth less than your average draw",
  "more plays": "you could afford to play more cards each turn",
  "fewer plays": "you couldn’t afford to play as many cards each turn",
};
const lately = {
  "better draws": ({ draw }, was) => `Your average draw is worth more: ${apart(draw, was.draw)} points, up from ${apart(was.draw, draw)}.`,
  "worse draws": ({ draw }, was) => `Your average draw is worth less: ${apart(draw, was.draw)} points, down from ${apart(was.draw, draw)}.`,
  "more plays": ({ plays }, was) => `You can afford to play more cards: ${apart(plays, was.plays)} each turn, up from ${apart(was.plays, plays)}.`,
  "fewer plays": ({ plays }, was) => `You can’t afford to play as many cards: ${apart(plays, was.plays)} each turn, down from ${apart(was.plays, plays)}.`,
};

// apart shows enough of a number that you can tell it from another one.
const apart = (n, other) => (one(n) === one(other) ? n.toFixed(2) : one(n));

// withOneMore is what another copy of a card would do to a deck's score.
export function withOneMore(score, { by, why }) {
  const next = whole(score.percent + by);
  if (!why) return `The deck would stay at ${next}`;
  const moves = next === whole(score.percent) ? `stay at about ${next}, or slightly ${by > 0 ? "more" : "less"}` : `go ${by > 0 ? "up" : "down"} to ${next}`;
  return `The deck would ${moves}, because ${because[why]}`;
}

// since is what your changes did to the score, if the deck was scored before them.
function since(score) {
  if (!score.since) return "";
  const { since: { why }, before } = score;
  return make("p", {}, why ? `It was ${whole(before.percent)} before your changes. ${lately[why](score, before)}` : "Your changes don’t move the score.");
}

// report answers the questions in docs/decks.md, in the same order.
export function report({ score, nameOf, toneOf, unpriced, trained }) {
  const title = make("p", { class: `verdict ${toneOf(score)}` }, score.percent === null ? score.verdict : `${score.verdict}: ${whole(score.percent)}`);
  return [title,
    part("Is it strong enough?", `It’s worth ${one(score.points)} points each turn. A fair deck is worth ${one(score.budget)}.`,
      since(score),
      make("p", { class: "quiet small" }, "This is for an average turn. You draw the same number of cards however big your deck is, so a bigger deck isn’t always a stronger one."),
      trained ? make("p", {}, "This doesn’t count what its talents do in a fight, so it could be far off. Trust the test fights more.") : "", unpriced),
    part("Can you keep it up?", `Cards cost ${one(score.cost)} on average, so you can play about ${one(score.plays)} each turn. ${shorts[score.short]}`),
    part("Is each draw worth having?", `A draw is worth ${one(score.draw)} points.`, weakLinks(score, nameOf)),
    part("Does it lean one way?", `${count(score.attack, "attack")}, ${count(score.defend, "defense")} and ${score.size - score.attack - score.defend} other. ${leans[score.lean]}`),
    part("Will the first hand let you down?", `No attack: ${chance(score.no_hit)}. No defense: ${chance(score.no_guard)}.`,
      score.dud ? make("p", { class: "weak" }, dud(score)) : ""),
    ...score.combos.map((combo) => part("Do its cards work together?",
      `${combo.cards.map(nameOf).join(", then ")} earns you ${nameOf(combo.earns)}. You’ll start with all of them in ${chance(combo.chance)} of fights. The score doesn’t count this, but the test fights do.`))];
}

const count = (n, what) => `${n} ${what}${n === 1 ? "" : "s"}`;
const part = (title, text, ...more) => make("section", {}, make("h3", {}, title), make("p", {}, text), ...more);

const dud = ({ no_hit: hit, no_guard: guard }) => `That’s too often. Add ${hit > guard ? "an attack" : "a defense"}, or take out some other cards.`;

function weakLinks({ cards, percent }, nameOf) {
  const weak = cards.filter((card) => card.weak).sort((a, b) => b.less.by - a.less.by);
  if (weak.length === 0) return make("p", { class: "quiet" }, "Nothing’s holding it back.");
  return make("div", {}, make("p", {}, "These cards hold it back. Here’s its score with 1 fewer:"),
    make("table", { class: "numbers" }, ...weak.map((card) => make("tr", {}, make("th", { scope: "row" }, nameOf(card.id)), make("td", { class: "weak" }, whole(percent + card.less.by))))));
}

// exporting says what putting a deck in the game would change, before it does.
export function exporting({ name, changes, offered }, everyone, difference) {
  const list = new Intl.ListFormat("en", { type: "conjunction" });
  return make("section", {}, make("h3", {}, "What will change in the game"),
    make("p", {}, everyone ? "Everyone will start with this deck. Each class changes it, so their decks will change too." : `Anyone who chooses ${name} will start with this deck. Talents they choose later still change it.`),
    offered.length > 0 ? make("p", { class: "weak" }, `Nothing else gives you ${list.format(offered)}, so an unknown memory will offer ${offered.length === 1 ? "it" : "them"} instead.`) : "",
    ...changes.flatMap(({ file, was, lua }) => [make("p", { class: "quiet small" }, `assets/content/${file}`), difference(was, lua)]));
}

// fights is how a deck did, next to another one.
export function fights({ result, against, saves }, other, heading) {
  const row = (name, mine, theirs, tag = "td") => make("tr", {}, make("th", { scope: "row" }, name), make(tag, {}, mine), make(tag, {}, theirs));
  return [make("p", { class: saves.sure ? (saves.saves > 0 ? "fine" : "strong") : "" }, compared(saves, other)),
    make("table", { class: "numbers" }, row("Health lost", "This deck", heading, "th"),
      ...result.fights.map((fight, i) => row(fight.name, one(fight.lost), one(against.fights[i].lost))),
      row("Average", one(result.lost), one(against.lost)), row("Turns", one(result.turns), one(against.turns)), row("Wins", whole(result.wins), whole(against.wins)))];
}

function compared({ saves, sure }, other) {
  if (!sure) return `It does about as well as ${other}.`;
  return `It loses ${one(Math.abs(saves))} ${saves > 0 ? "less" : "more"} health a fight than ${other}.`;
}

// without is how the deck does with 1 fewer of each card, worst cards first.
export function without(tests, nameOf) {
  const says = ({ saves, sure }) => {
    if (!sure) return ["No clear difference", "quiet"];
    return saves > 0 ? [`Better: loses ${one(saves)} less`, "weak"] : [`Worse: loses ${one(-saves)} more`, "fine"];
  };
  return make("table", { class: "numbers" }, ...[...tests].sort((a, b) => b.saves.saves - a.saves.saves).map(({ id, saves }) => {
    const [text, tone] = says(saves);
    return make("tr", {}, make("th", { scope: "row" }, nameOf(id)), make("td", { class: tone }, text));
  }));
}
