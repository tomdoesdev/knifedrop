# Build memory fragments, one step at a time

This is how to build the [redesign](talent-redesign.md). Each step leaves a game you can play, and ends with a question to answer by playing. If the answer is no, change the design before the next step.

Every number is an [Example]. **My pick** marks a choice that isn’t settled yet, so you can change it.

## The order

| Step | What you can do when it’s done | What it answers |
|---|---|---|
| 1 | Put a fragment into one card | Is one changed card exciting? |
| 2 | Play as a Pugilist, with no talents | Is the class fun without them? |
| 3 | Choose a card or memories after each fight | Do you ever say no to a card? |
| 4 | Heal at a camp, forget a card, or give one another star | Do you make different choices at different camps? |
| 5 | Plan a path across a bigger map | Do you plan several stops ahead? |
| 6 | Fight elites for fragments and slots | Do you change your path to reach one? |
| 7 | Spend memories with a merchant, and find events | Do memories run out before you’ve bought everything you want? |
| 8 | Play a full, balanced run | Does it take 30 to 40 minutes? |

Fragments come first because everything else depends on them. Step 1 only adds to the game, so it’s cheap to undo.

## 1. Put a fragment into one card

- A fragment belongs to one copy of a card, and stays until the run ends. Each copy already has [its own number](../sim/cards.go), so the others don’t change.
- Write fragments in Lua, with the same [hooks](content.md) that effects use. Make 3: one that hits the enemies beside the target, one that helps you defend, and one that helps you draw.
- Show the fragment on the card, and explain it when you point at it.
- To try it, start a run by picking 1 of 3 fragments and a card. Step 6 replaces this.

**Check:** only that copy changes. It keeps its fragment after a fight, a save and a reload. The preview shows the extra damage.

## 2. One class, no talents

- Make the Pugilist a class, with today’s Striker deck and 2 more cards, to make 12. **My pick:** it keeps “Hard to hurt” and extra damage towards breaking a move.
- Delete talents, trees, keepsakes and experience, with their screens, commands and rules. Delete the cards only they gave you, such as Uppercut.
- Keep the Heavy hands and Grappler cards for the rewards in step 3. **My pick**, until you’ve designed the wider set.
- Replace the card builder’s Talents tab with one for classes and fragments. Decks no longer list talents.
- About 76 [scenarios](tech.md#runs-as-files) start with a talent. Give each one the effect it needs in another way, or delete it if the rule has gone.

**Check:** nothing in the game, the terminal or the guides mentions a talent. Old saves explain that they no longer work.

This step makes the game smaller for a while, so do step 3 straight after it.

## 3. A card or memories after each fight

- After a fight, show 3 cards from your class. Take one, or take memories.
- Every fight gives a few memories, and turning the cards down gives more. **My pick.** Harder fights give more of both.
- Unknown memories offer common cards.
- Memories are a number with no limit, shown while you travel.

**Check:** the 3 cards are always different. You can always say no.

## 4. Camps where you dream

- Choose one: heal a large part of your health, spend memories to add a star to 1 card, or forget 1 card.
- A card has [up to 3 stars](talent-redesign.md#cards-have-up-to-3-stars), and each star can change anything about it: its cost, numbers, effects, keywords and wording.
- In Lua, a star says only what’s different from the one before. The card shows its stars, and the camp shows the card before and after.
- In the card builder, choose 1, 2 or 3 stars at the top of a card, and change that version. Each one gets its own preview and score.
- A card with no second star can’t be upgraded yet, so you can add them a few at a time. Start with the Pugilist’s starting deck.
- A card with more stars can hold a fragment too.
- A Quiet Corner heals 15% of the health you’ve lost on that stair, and still removes Strain.
- Camps keep offering an equipment slot until step 7 gives you another way to get one.

**Check:** only the copy you chose gains a star. A card stops at 3 stars. You can’t forget your last attack.

## 5. A bigger map

- Each level has about 9 stops from start to end, and 4 of those are fights. Today it has 4 stops, and every one needs a trip across the stair.
- Camps, merchants and events happen as soon as you arrive. Each one adds 1 threat, and using a camp adds nothing more.
- You can see every stop and path on the level, and scroll if they don’t fit.
- Every path passes at least 1 camp. **My pick.**

**Check:** make thousands of maps. Each one has a way through, and no path has too many fights.

## 6. Elites

- Every path passes at least 5 elites. **My pick:** 2 on level 1 and 3 on level 2. The map has more than you can reach.
- The first elites are on paths that split, so you choose between them. The map shows their classes.
- Beating one gives you an imbue slot and a pick of 1 from 3 fragments. You can re-roll once. **My pick.**
- Your first fragment sets your secondary class. After that, an elite from another class gives only the slot.
- At least 3 of the 5 elites on a path share a class you can use. **My pick.**
- A fragment with no slot waits in your inventory.
- Make 3 secondary classes, with 6 fragments and 1 elite each. The Shaman is one. You mentioned a Berserker and a Trapper.

**Check:** make thousands of runs. Every path has at least 5 elites, and enough fragments to fill 5 slots. You can never use more fragments than you have slots. You can never win a fragment from a third class.

## 7. Merchants and events

- A merchant sells stars, cards from either class, equipment, equipment slots and forgetting a card.
- A merchant also sells up to 2 **imbue slots**, and the second costs more. **My pick.** With 5 from elites, that makes 7.
- Events include one that copies a fragment, one that gives an equipment slot, and a strange merchant.
- Take equipment slots out of camps.

**Check:** you can’t spend memories you don’t have. A copied fragment waits in your inventory if you have no slot.

## 8. Balance a full run

- Measure fights with computer-played decks, then ask for real runs.
- Watch run length, threat at the end, deck size, and how many memories go unspent.
- Give fragments a price in the [power budget](content.md#power-budget), so the card builder can score them.
- [Record new full runs](tech.md#recorded-runs), and rewrite the guides to match.

## Not in this plan

- A wider set of cards for the Pugilist, with stars for each one
- Playing as the Shaman with a full set of cards
- Things you keep between runs, such as more re-rolls
- A stronger elite at the end of level 1. Try it if merchants don’t give enough slots.
