package castles

import (
	"math"
	"math/rand/v2"
	"slices"
	"time"
)

// Bot strategy: only what a person in the bot's seat could know (its own cards, the
// fallen ones, coins and the table's story), with some randomness. It mostly tells the
// truth, bluffs now and then, and doubts claims that the open cards make unlikely.

// BotAction is what bot wants to do now, or nil when it is waiting on others.
func BotAction(s *State, bot string, now time.Time, rng *rand.Rand) *Action {
	if s.Phase == PhaseOver || !slices.Contains(s.Players, bot) {
		return nil
	}
	switch s.Phase {
	case PhaseTurn:
		if s.Current() == bot && s.Alive(bot) {
			return botTurn(s, bot, rng)
		}
	case PhaseChallenge, PhaseBlockChallenge, PhaseBlock:
		if s.Pending != nil && s.late(now) && len(s.Waiting()) > 0 {
			return &Action{Type: "resolve"}
		}
		if !s.eligible(bot) {
			return nil
		}
		if s.Phase == PhaseBlock {
			if r := botBlock(s, bot, rng); r != "" {
				return &Action{Type: "block", Claim: r}
			}
		} else if botDoubts(s, bot, rng) {
			return &Action{Type: "challenge"}
		}
		return &Action{Type: "pass"}
	case PhaseLose:
		if len(s.Losses) > 0 && s.Losses[0].Player == bot {
			return &Action{Type: "lose", Card: botGiveUp(s, bot)}
		}
	case PhaseExchange:
		if s.Pending != nil && s.Pending.Actor == bot {
			return &Action{Type: "keep", Cards: botKeep(s, bot)}
		}
	}
	return nil
}

func (s *State) has(p string, r Role) bool { return s.holds(p, r) >= 0 }

// rivals are the other lords still in, the strongest first: more cards, then more coins.
func rivals(s *State, bot string, rng *rand.Rand) []string {
	out := s.others(bot)
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	slices.SortStableFunc(out, func(a, b string) int {
		if d := s.Hidden(b) - s.Hidden(a); d != 0 {
			return d
		}
		return s.Coins[b] - s.Coins[a]
	})
	return out
}

func botTurn(s *State, bot string, rng *rand.Rand) *Action {
	coins := s.Coins[bot]
	foes := rivals(s, bot, rng)
	leader := foes[0]
	if coins >= SiegeCost && (coins >= ForcedAt || rng.Float64() < 0.8) {
		return &Action{Type: Siege, Target: leader, Guess: botGuess(s, bot, leader, rng)}
	}
	bluff := func(p float64) bool { return rng.Float64() < p }
	if coins >= AmbushCost && (s.has(bot, Mercenary) || bluff(0.12)) {
		return &Action{Type: Ambush, Target: leader}
	}
	if s.has(bot, Baron) || bluff(0.15) {
		return &Action{Type: Tax}
	}
	if s.has(bot, Knight) || bluff(0.08) {
		rich := slices.Clone(foes)
		slices.SortStableFunc(rich, func(a, b string) int { return s.Coins[b] - s.Coins[a] })
		if s.Coins[rich[0]] >= 2 {
			return &Action{Type: Steal, Target: rich[0]}
		}
	}
	if s.has(bot, Herald) && rng.Float64() < 0.5 {
		return &Action{Type: Exchange}
	}
	if rng.Float64() < 0.5 {
		return &Action{Type: Aid}
	}
	return &Action{Type: Income}
}

// seen is how many cards of r the bot can see: its own standing cards and every
// fallen card at the table.
func seen(s *State, bot string, r Role) int {
	n := 0
	for _, p := range s.Players {
		for _, c := range s.Hands[p] {
			if c.Role == r && (c.Lost || p == bot) {
				n++
			}
		}
	}
	return n
}

// botDoubts: a claim whose every copy is already in sight is a sure bluff. Otherwise the
// more copies in sight, the likelier a doubt, shared with the rest of the table: every
// lord may doubt the same claim, so a full table would contest nearly all of them. A bot
// about to lose its last card to an Ambush gambles.
func botDoubts(s *State, bot string, rng *rand.Rand) bool {
	pd := s.Pending
	claimant, role := pd.Actor, pd.Claim
	if s.Phase == PhaseBlockChallenge {
		claimant, role = pd.Blocker, pd.BlockClaim
	}
	copies := Copies(len(s.Players))
	k := seen(s, bot, role)
	if k >= copies {
		return true
	}
	p := (0.05 + 0.18*float64(k)) / math.Sqrt(float64(len(s.others(claimant))))
	if s.Phase == PhaseChallenge && pd.Kind == Ambush && pd.Target == bot && s.Hidden(bot) == 1 && !s.has(bot, Guardian) {
		p = 0.6
	}
	if s.Phase == PhaseBlockChallenge && pd.Actor == bot {
		p += 0.1 // it's my action they're stopping
	}
	if claimant == bot {
		return false
	}
	return rng.Float64() < p
}

// botBlock is the character the bot blocks with, or "" to let the action through.
func botBlock(s *State, bot string, rng *rand.Rand) Role {
	pd := s.Pending
	for _, r := range blockersOf[pd.Kind] {
		if s.has(bot, r) {
			return r
		}
	}
	var p float64
	switch pd.Kind {
	case Ambush:
		p = 0.25
		if s.Hidden(bot) == 1 {
			p = 0.55 // nothing left to lose
		}
	case Steal:
		p = 0.2
	case Aid:
		p = 0.06
	}
	if rng.Float64() >= p {
		return ""
	}
	options := blockersOf[pd.Kind]
	return options[rng.IntN(len(options))]
}

// botGuess names a character for a Siege on target: the ones the target claimed weigh
// more, and those whose every copy is in sight, or that the target was shown not to have,
// are left out. What the table learned lasts only while the target keeps the same cards.
func botGuess(s *State, bot, target string, rng *rand.Rand) Role {
	copies := Copies(len(s.Players))
	claimed := map[Role]float64{}
	absent := map[Role]bool{}
	for _, e := range s.Events {
		switch {
		case (e.Type == "declare" || e.Type == "block") && e.Player == target && e.Role != "":
			claimed[e.Role] += 3
		case e.Type == "challenge" && e.Target == target && e.OK,
			e.Type == "siege" && e.Target == target && !e.OK && e.Role != "":
			claimed[e.Role] = 0
			absent[e.Role] = true
		case e.Type == "lose" && e.Player == target:
			claimed[e.Role] = 0 // the card behind the claim may be the one that fell
		case e.Type == "proved" && e.Player == target:
			claimed[e.Role] = 0 // that card went back into the deck
			clear(absent)       // and the new one may be any character
		case e.Type == "exchange" && e.Player == target:
			clear(claimed)
			clear(absent)
		}
	}
	weight := map[Role]float64{}
	for _, r := range Roles {
		if left := copies - seen(s, bot, r); left > 0 && !absent[r] {
			weight[r] = float64(left) + claimed[r]
		}
	}
	total := 0.0
	for _, w := range weight {
		total += w
	}
	if total == 0 {
		return Roles[rng.IntN(len(Roles))]
	}
	x := rng.Float64() * total
	for _, r := range Roles {
		x -= weight[r]
		if weight[r] > 0 && x < 0 {
			return r
		}
	}
	return Roles[0]
}

// botValue is how much the bot likes holding r.
var botValue = map[Role]int{Baron: 5, Mercenary: 4, Guardian: 3, Knight: 3, Herald: 2}

// botGiveUp is the standing card the bot minds losing least.
func botGiveUp(s *State, bot string) int {
	best, id := 1<<30, 0
	for _, c := range s.Hands[bot] {
		if !c.Lost && botValue[c.Role] < best {
			best, id = botValue[c.Role], c.ID
		}
	}
	return id
}

// botKeep keeps the best characters, avoiding a pair of the same one.
func botKeep(s *State, bot string) []int {
	var pool []Card
	for _, c := range s.Hands[bot] {
		if !c.Lost {
			pool = append(pool, c)
		}
	}
	n := len(pool)
	pool = append(pool, s.Drawn...)
	slices.SortStableFunc(pool, func(a, b Card) int { return botValue[b.Role] - botValue[a.Role] })
	var ids []int
	var roles []Role
	for _, c := range pool {
		if len(ids) < n && !slices.Contains(roles, c.Role) {
			ids, roles = append(ids, c.ID), append(roles, c.Role)
		}
	}
	for _, c := range pool {
		if len(ids) < n && !slices.Contains(ids, c.ID) {
			ids = append(ids, c.ID)
		}
	}
	return ids
}
