# Fofoca

A team word game for 4 to 12 people, each on their own phone, in the same room. Inspired by the genre of "one-word clue" games, with its own theme: a building full of gossip.

## The building

- People are split at random into two groups, **Turma do 301** (pink) and **Turma do 302** (green). Each group gets a **Fonte**, drawn at random; everyone else is a **vizinho**.
- The building has **25 windows**, each with a word (drawn from `api/games/fofoca/words.go`). Behind them live:
  - 9 neighbors of the group that starts (drawn at random) and 8 of the other;
  - 7 windows with **nobody home**;
  - 1 window with the **síndico**.
- The Fontes see who lives behind every window. Vizinhos only see the windows already opened.

## A turn

1. **Clue.** The playing group's Fonte types one word and a number from 1 to 9. The word has to be a single word (letters and hyphens, 2 to 24 letters), and it can't be, contain or be contained in a word on a closed window (accents and case don't matter; the containment check only counts words with 4+ letters). Once a window is open, its word is free to use.
2. **Guesses.** The group's vizinhos (not the Fonte) open windows, one at a time, up to **number + 1**:
   - one of their own neighbors: they may keep going;
   - nobody home, or a neighbor of the other group: the turn ends (the other group's neighbor counts for that group);
   - the síndico: the group loses at once.
3. **Pass.** After opening at least one window, a vizinho can pass the turn.

The group that finds all its neighbors first wins, even if the other group opened the last one by mistake. When the match ends, everyone sees the whole building.

## Notes

- No lobby options and no bots yet: giving clues needs people.
- "Jogar de novo" draws new groups, Fontes and words.
