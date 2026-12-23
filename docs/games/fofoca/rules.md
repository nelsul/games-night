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

1. **Clue.** The playing group's Fonte types one word and a number from 1 to 9. The word has to be a single word (2 to 24 characters, at least 2 of them letters; a hyphen only between letters, as in *beija-flor*), and it can't be, contain or be contained in a word on a closed window. Accents, case and hyphens don't matter. The containment check only counts words with 4+ letters; a shorter window word (*sol*) only bars clues that start with it (*solar*, not *girassol*). Once a window is open, its word is free to use.
2. **Guesses.** The group's vizinhos (not the Fonte) open windows, one at a time, up to **number + 1**:
   - one of their own neighbors: they may keep going;
   - nobody home, or a neighbor of the other group: the turn ends (the other group's neighbor counts for that group);
   - the síndico: the group loses at once.
3. **Pass.** After opening at least one window, a vizinho can pass the turn.

**Nobody moves.** After 60 seconds without a move, in either step, the room's host can skip the turn (`skip_turn`): it goes to the other group, as if passed. That keeps the table going when the Fonte, or a group's only vizinho, is gone. There is no other clock.

The group that finds all its neighbors first wins, even if the other group opened the last one by mistake. When the match ends, everyone sees the whole building.

## Conquistas

At the end of a match the history shows how it ended and who won. These are Fofoca's own achievements (on top of the ones every game gets from the hub):

| Conquista | Como ganhar |
|---|---|
| **Fonte confiável** | Seja a Fonte de uma turma que vence achando todos os seus vizinhos. |
| **Fofoca certeira** | Como Fonte, solte uma fofoca de 3 ou mais e veja sua turma achar todos esses vizinhos. |
| **Chave de ouro** | Abra a janela do último vizinho da sua turma e garanta a vitória. |
| **Olho de lince** | Abra 4 ou mais janelas numa partida, todas de vizinhos da sua turma. |
| **Lavada no prédio** | Vença achando todos os seus vizinhos com 5 ou mais da outra turma ainda escondidos. |
| **Vizinho intrometido** | Abra 3 janelas de vizinhos da outra turma na mesma partida. |
| **Gol contra** | Abra a janela do último vizinho da outra turma e entregue a vitória a ela. |
| **Chamou o síndico** | Abra a janela do síndico e faça sua turma perder na hora. |

The rules are in `api/games/fofoca/results.go`. Matches are ranked: the winning group shares first place.

## Notes

- No lobby options and no bots yet: giving clues needs people.
- "Jogar de novo" draws new groups, Fontes and words.
