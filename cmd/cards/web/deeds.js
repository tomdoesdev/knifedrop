// What a card or an effect can do. A kind is what happens, such as dealing damage, and a kind can
// have several ways, such as to your target or to some ranks. Each way is one word in a card's Lua.

export const kindOf = (kinds, name) => kinds.find((kind) => kind.ways.some((way) => way.name === name));
export const wayOf = (kinds, name) => kindOf(kinds, name).ways.find((way) => way.name === name);

// titleOf is for when there's no choice beside it to say which way it is.
export function titleOf(kinds, name) {
  const { label, ways } = kindOf(kinds, name);
  return ways.length > 1 ? `${label}: ${wayOf(kinds, name).label.toLowerCase()}` : label;
}

// Parameter names are stable across variants. Keep wording local so a
// label change cannot discard values when switching targets.
export const argLabel = ({key}) => key[0].toUpperCase() + key.slice(1).replaceAll("_", " ");

// starts are the smallest numbers, and an aura that has a price.
const starts = { card: "", aura: "vulnerability", number: 1, rank: 1 };

export const newDeed = ({ name, args }) => tidy({ name, args: args.map((arg) => (arg.optional ? null : starts[arg.kind])) });

// inWay changes which way it happens, and keeps whatever both of them ask for.
export function inWay(kinds, deed, name) {
  const from = wayOf(kinds, deed.name).args;
  const to = wayOf(kinds, name);
  const fresh = newDeed(to).args;
  return tidy({ name, args: to.args.map(({ key }, i) => {
    const at = from.findIndex((arg) => arg.key === key);
    return (at < 0 ? fresh[i] : parametersOf(deed)[at]) ?? null;
  }) });
}

// setArg fills in a box. The first rank can't be after the last one, so one of them can move the other.
export function setArg(kinds, deed, i, value) {
  const options = settingsOf(deed);
  if (options) deed.args.pop();
  while (deed.args.length < i) deed.args.push(null);
  deed.args[i] = value;
  if (wayOf(kinds, deed.name).args[i].kind === "rank") {
    if (i === 0) deed.args[1] = Math.max(deed.args[1], value);
    else deed.args[0] = Math.min(deed.args[0], value);
  }
  tidy(deed);
  if (options) deed.args.push(options);
}

export const settingsOf = deed => { const v = deed.args.at(-1); return v && typeof v === "object" ? v : null; };
export const parametersOf = deed => settingsOf(deed) ? deed.args.slice(0,-1) : deed.args;

// tidy drops empty boxes from the end, so it matches a card that never had them.
function tidy(deed) {
  while (deed.args.length > 0 && deed.args.at(-1) === null) deed.args.pop();
  return deed;
}

export const ranks = [1, 2, 3, 4, 5, 6];

// ranksIn is how a card says which ones, such as "ranks 1 to 3".
export function ranksIn(kinds, deed) {
  const [first, last] = deed.args.filter((_, i) => wayOf(kinds, deed.name).args[i]?.kind === "rank");
  if (first === last) return `rank ${first}`;
  return last === first + 1 ? `ranks ${first} and ${last}` : `ranks ${first} to ${last}`;
}

// Select a specific parameter, or the first value of a kind.
export const argOf = (kinds, deed, sort) => parametersOf(deed)[wayOf(kinds, deed.name).args.findIndex((arg) => arg.key === sort || arg.kind === sort)];

// upToDate is for unsaved work from before you could choose the ranks.
const before = { wide_swing: ["damage_ranks", 1, 2], burn_front: ["apply_ranks", 1, 3] };
export function upToDate({ name, args }) {
  const [now, ...reaches] = before[name] ?? [name];
  return { name: now, args: [...reaches, ...args] };
}
