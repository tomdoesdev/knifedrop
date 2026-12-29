// New classes have no source yet. Their deck and fragments belong to
// the class draft until they can all be validated and saved together.
import { deckCard } from "./decks.js";
import { make } from "./make.js";
import { picker } from "./picker.js";

const suggestions = [
  ["Guard", "block", 2, "gain 2 block"],
  ["Insight", "draw", 1, "draw 1 card"],
  ["Resolve", "recover", 1, "recover 1 exertion"],
];

export function newClass() {
  return {
    new: true,
    name: "",
    id: "",
    text: "",
    always: [],
    gone: [],
    deck: [],
    fragments: suggestions.map(([name, action, amount, words]) => ({
      id: "starter " + action,
      name,
      fits: "",
      text: "when you play this card, " + words,
      when: "on_play",
      does: [{ name: action, args: [amount] }],
      was: "",
    })),
  };
}

const suggestedID = (name) =>
  name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^[0-9_]+|_+$/g, "");
const titled = (name, suffix) => [name.trim(), suffix].filter(Boolean).join(" ");

// Fragment names become global Lua IDs on save. Prefix the suggestions
// with the class name, but leave any names the author typed alone.
export function nameClass(draft, name) {
  if (draft.id === suggestedID(draft.name)) draft.id = suggestedID(name);
  for (const [suffix, action] of suggestions) {
    const row = draft.fragments.find((f) => f.id === "starter " + action);
    if (row && row.name === titled(draft.name, suffix)) row.name = titled(name, suffix);
  }
  draft.name = name;
}

const hint = (text) => make("p", { class: "quiet small" }, text);

// Copy IDs from saved decks, never the adventurer, unsaved edits or
// ownership of a card. Only permanent cards can enter a starting deck.
export function starterDeck(state, deck, change, openCard) {
  const allowed = new Set(state.decks.starters);
  const available = state.cards.filter((c) => allowed.has(c.draft.id));
  const update = (cards, focus) => {
    change((d) => {
      d.deck = cards;
    });
    if (focus) document.getElementById(focus)?.focus();
  };
  const choices = available.map(({ draft, faces }) => ({
    id: draft.id,
    name: draft.name,
    says: `Costs ${draft.cost}. ${faces[0].aloud}`,
  }));
  const add = picker("Add a card", [{ id: "", name: "Choose a card" }, ...choices], "", (id) => {
    if (id) update([...deck, id]);
  });
  const sources = [
    ...state.decks.game.map((d) => ({ ...d, group: "Game decks" })),
    ...state.decks.mine.map((d) => ({ ...d, group: "My decks" })),
  ].filter((d) => d.cards.every((id) => allowed.has(id)));
  const copy = picker(
    "Copy a saved deck",
    [
      { id: "", name: "Choose a deck" },
      ...sources.map((d, i) => ({
        id: String(i),
        name: d.name,
        group: d.group,
        says: `${d.cards.length} cards · ${d.group}`,
      })),
    ],
    "",
    (id) => {
      if (!id) return;
      if (!deck.length || confirm("Replace this draft’s starting cards with a copy of " + sources[id].name + "?")) {
        update([...sources[id].cards]);
      } else change(() => {});
    }
  );
  const rows = [...new Set(deck)].map((id) => {
    const card = state.cards.find((c) => c.draft.id === id);
    return deckCard(deck, id, card, card?.draft.name ?? id, update, openCard);
  });
  return [
    hint("Optional. Copy a deck or add individual cards. Leave it empty for a class with fragments only."),
    make("div", { class: "class-pair" }, copy, add),
    rows.length ? make("div", { class: "deck-contents" }, ...rows) : null,
  ];
}

// Keep a readable overview visible while editing longer fragment forms.
export function classPreview(draft, trial, state, sentence) {
  const deck = draft.deck;
  const cards = [...new Set(deck)].map((id) => {
    const n = deck.filter((c) => c === id).length;
    const name = state.decks.names[id] ?? id;
    return make(
      "div",
      { class: "starter-art", title: name },
      make("img", { alt: name, src: "/pictures/cards/" + encodeURIComponent(id) }),
      make("b", {}, "×" + n)
    );
  });
  return [
    make(
      "h3",
      {},
      deck.length ? `Starting deck · ${deck.length} card${deck.length === 1 ? "" : "s"}` : "No starting deck"
    ),
    cards.length ? make("div", { class: "starter-gallery" }, ...cards) : null,
    hint("Saving leaves adventurers and elite rewards unchanged."),
    make("h3", {}, `Memory fragments · ${draft.fragments.length}`),
    ...draft.fragments.map((f) =>
      make(
        "div",
        { class: "fragment-summary" },
        make("b", {}, f.name || "New fragment"),
        hint(sentence(trial?.says?.[f.id] || f.text || "no wording yet"))
      )
    ),
  ];
}
