# Castles

A medieval bluffing game for 3 to 7 people, each on their own phone. It belongs to the genre of hidden-character bluffing games, with its own characters, names, art and a new Siege rule.

## The table

- Each lord holds **2 cards** dealt face down, each a character only its owner sees. A lost card turns face up for everyone. A lord with no cards left is out; the last lord with a card wins.
- The deck holds the 5 characters, **3 copies each** (15 cards) for 3 to 5 lords and **4 copies each** (20 cards) for 6 or 7, so the Herald always has 2 cards to draw.
- Everyone starts with 2 coins (the host can pick 1 to 3). The treasury never runs out.

## Characters

| Character | Action | Blocks |
|---|---|---|
| **Barão** (Baron) | *Tributo*: +3 coins | the *Dízimo do Povo* |
| **Mercenário** (Mercenary) | *Emboscada*: pay 3, the target loses a card | — |
| **Cavaleiro** (Knight) | *Saque*: take up to 2 coins from the target | the *Saque* |
| **Arauto** (Herald) | *Diplomacia*: draw 2 cards, keep as many as you had standing, return the rest | the *Saque* |
| **Guardiã** (Guardian) | — | the *Emboscada* |

Actions anyone may take, claiming no character:

- **Colheita**: +1 coin. Nobody can stop it.
- **Dízimo do Povo**: +2 coins. Anyone may block it by claiming the Baron.
- **Cerco**: pay 7 coins (see below). Nobody can doubt or block it. With 10 coins or more it is the only action allowed (host option).

## A turn

1. The lord picks an action (and a target).
2. If the action claims a character, everyone else may **doubt** it.
3. If the action can be blocked, the **target** may block it by claiming the right character (for the Dízimo, anyone may).
4. If someone blocked, everyone but the blocker may **doubt the block**.
5. The action happens, unless it was stopped.

Each window closes as soon as everyone who may react passes, or when its timer (host option: 10, 20 or 30 seconds, or no limit) runs out; any phone asks the server to close it then, again and again until it does. An answer names the moment it was given to (`step` in the view and the action), and the server refuses it if the table has moved on, so a second tap never answers a question nobody read. When two people doubt at once, the first to reach the server counts.

**Doubting.** If the claimer really has the character, they show it, shuffle it back into the deck and draw a new card; the doubter loses a card. If not, the claimer loses a card and their action (or block) fails. A lord with two cards picks which one to lose; with one, it goes at once.

**Coins.** The Ambush's 3 coins are spent even if it is blocked or doubted. A target who loses a doubt against a real Mercenary may still block, and may lose both cards that turn.

## The Siege (Cerco)

The rule this game adds, on by default:

- The attacker pays 7, picks a target and **names a character**.
- If the target has that character face down, they lose that card (that one, not the target's pick).
- If not, the Siege fails: the coins are gone, and everyone sees the wrong guess.

With the option off, the Siege is the classic one: the target picks which card to lose.

## Host options

| Option | Values | Default |
|---|---|---|
| Cerco com palpite | on / off | on |
| Moedas no começo | 1, 2, 3 | 2 |
| Cerco obrigatório com 10 moedas | on / off | on |
| Tempo para duvidar e bloquear | no limit, 10, 20, 30 s | 20 s |
| Dicas para iniciantes | on / off | on |

## Beginner help

- **Walkthrough**: four short steps in the first match a phone sees, on that player's first turn (which has no timer, so no window runs out behind it), again from the `?` button.
- **Floating tips**: a balloon pointing at the part of the screen that matters the first time each moment comes up (your turn, you can be ambushed, someone claimed a character, a card must be lost, the Siege unlocks, and so on). Each shows once per phone; a player can turn them off, and the host can turn them off for the table.
- **Guess notes**: tapping a rival's face-down card spins it and lets a player note which character they think it is (a `?` until they do; never required). Notes stay on that phone: the server never sees them. When a card is lost, the note that matches it goes; when one is proved and shuffled back, its note is cleared. In the Siege, the guess grid marks the characters the player noted for the target.
- **Reference**: the `?` button lists every character with its action and block, and the rules in force.

## Mechanics considered

| Mechanic | In? | Why |
|---|---|---|
| Two hidden influence cards | Yes | The core of the game |
| Income +1, unblockable | Yes | The safe action (Colheita) |
| Foreign aid +2, blocked by the tax character | Yes | A block without a target (Dízimo do Povo) |
| Coup at 7, forced at 10 | Changed | The Siege needs a right guess |
| Tax, assassination, stealing, exchanging characters | Yes | Baron, Mercenary, Knight, Herald |
| A character that only blocks assassination | Yes | Guardian |
| Doubting claims and blocks | Yes | The heart of the bluffing |
| A proven card goes back for a new one | Yes | Otherwise a shown card is tracked forever |
| Fallen cards face up | Yes | Public information to reason with |
| Factions and a shared treasury (expansion) | No | Complex and meant for big tables; maybe later |
| An inspector replacing the exchanger | No, for now | Could become a host option |
| Special two-player variant | No | Castles starts at 3 |

## Bots

The host can fill seats with bots. They only use what their seat could know: their own cards, fallen cards, coins and the table's story. They mostly tell the truth, bluff now and then, doubt claims the open cards make unlikely (less eagerly the more lords there are to doubt: the chance is divided by the square root of how many may), and weigh a Siege guess by what the target claimed or was caught without, until those cards change. When a window only waits on bots passing, they all pass in one step so the table doesn't wait.

They keep the table's pace (`api/games/castles/pace.go`): no bot moves until the screens had time to show the last result, and while a person may still answer a window every bot waits 4 seconds before answering it.
