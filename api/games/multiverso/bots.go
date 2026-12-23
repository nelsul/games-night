package multiverso

import "slices"

// BotAction is what a bot does next, or nil when it is not its turn. A bot plays the most
// expensive card it can pay, then attacks with creatures that can win a fight or hit a
// player, and ends its turn. It never needs the timer: it takes one step at a time.
func BotAction(s *State, bot string, env Env) *Action {
	me := s.index(bot)
	switch s.Phase {
	case PhasePick:
		if s.Players[me].Collection == "" {
			return &Action{Type: "deck", Collection: Collections[env.Rng.IntN(len(Collections))].ID, Draft: false}
		}
		if p := s.Players[me]; p.Drafting && len(p.Offer) > 0 {
			return &Action{Type: "pick", Card: p.Offer[env.Rng.IntN(len(p.Offer))]}
		}
		return nil
	case PhasePlay:
	default:
		return nil
	}
	if s.Turn != me {
		return nil
	}
	pl := &s.Players[me]

	best := -1
	bestScore := 0.0
	var bestAt *Aim
	var bestOwn *int
	for i, id := range pl.Hand {
		def := Cards[id]
		if s.Quick {
			if pl.Plays <= 0 {
				break
			}
		} else if def.Cost > pl.Energy {
			continue
		}
		at, own, ok := botAim(s, me, def, env)
		if !ok {
			continue
		}
		if def.Kind == KindCreature && len(pl.Field) >= s.Slots {
			continue
		}
		if def.Kind == KindReaction && len(pl.Support) >= s.Support {
			continue
		}
		score := botScore(s, me, def, at)
		if !s.Quick {
			score += float64(def.Cost) * 0.3
		}
		if score > 0 && (best < 0 || score > bestScore) {
			best, bestScore, bestAt, bestOwn = i, score, at, own
		}
	}
	if best >= 0 {
		return &Action{Type: "play", Hand: best, At: bestAt, Own: bestOwn}
	}

	// A finishing blow beats everything else.
	for _, p := range botFoes(s, me, env) {
		foe := s.Players[p]
		if slices.ContainsFunc(foe.Field, func(t *Creature) bool { return t.has(KwProtector) && !t.Hidden }) {
			continue
		}
		total, first := 0, -1
		for ci, c := range pl.Field {
			if canAttack(s, me, c) {
				total += c.power()
				if first < 0 {
					first = ci
				}
			}
		}
		if first >= 0 && total >= foe.Hp {
			return &Action{Type: "attack", From: first, Player: p, Target: -1}
		}
	}

	for ci, c := range pl.Field {
		if !canAttack(s, me, c) {
			continue
		}
		if a := botAttack(s, me, ci, c, env); a != nil {
			return a
		}
	}
	return &Action{Type: "end"}
}

// botFoes are the opponents still in the match, in a random order: when two are as good a
// target, the bot must not always pick the one who sat down first.
func botFoes(s *State, me int, env Env) []int {
	var out []int
	for p, f := range s.Players {
		if p != me && f.Alive && !s.allied(me, p) {
			out = append(out, p)
		}
	}
	env.Rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// boardValue is how strong the creatures of a player are.
func boardValue(pl Player) float64 {
	v := 0.0
	for _, c := range pl.Field {
		v += float64(c.power()+c.Hp) * 0.5
	}
	return v
}

// botScore says how much a bot wants to play a card right now; zero or less means not now.
func botScore(s *State, me int, def *CardDef, at *Aim) float64 {
	pl := s.Players[me]
	mine := boardValue(pl)
	foes := 0.0
	foeCreatures := 0
	for p, f := range s.Players {
		if p != me && f.Alive && !s.allied(me, p) {
			foes += boardValue(f)
			foeCreatures += len(f.Field)
		}
	}
	switch def.Kind {
	case KindCreature:
		v := float64(def.Atk)*1.2 + float64(def.Hp)
		if len(pl.Field) == 0 {
			v += 3
		}
		if def.OnPlay != nil || def.OnEnd != nil {
			v += 1.5
		}
		return v
	case KindReaction:
		return 3
	}
	switch def.ID {
	case "buraco_negro":
		return (foes-mine)*0.8 - 1
	case "reativar", "do_fundo":
		for _, id := range pl.Discard {
			if Cards[id].Kind == KindCreature && len(pl.Field) < s.Slots {
				return 4.5
			}
		}
		return 0
	case "meteoros":
		return float64(foeCreatures) * 1.3
	case "tocaia":
		return foes * 0.7
	case "boiada":
		return mine * 0.5
	case "sopa":
		return 3.5
	case "troca_coleira":
		if len(pl.Field) >= s.Slots {
			return 0
		}
	}
	v := 3.0
	if at != nil {
		t := s.Players[at.Player].Field[at.Creature]
		v += float64(t.power()+t.Hp) * 0.5
	}
	return v
}

// botAim picks the targets a card needs: the strongest enemy creature that fits, and one
// of its own creatures. It says no when the card needs a target that is not there.
func botAim(s *State, me int, def *CardDef, env Env) (*Aim, *int, bool) {
	var at *Aim
	var own *int
	if def.AimPlayer {
		best, bestV := -1, -1.0
		for _, p := range botFoes(s, me, env) {
			if f := s.Players[p]; len(f.Field) > 0 && boardValue(f) > bestV {
				best, bestV = p, boardValue(f)
			}
		}
		if best < 0 {
			return nil, nil, false
		}
		at = &Aim{Player: best, Creature: -1}
	}
	if def.Aim != nil {
		best := -1
		for _, p := range botFoes(s, me, env) {
			for ci, c := range s.Players[p].Field {
				if def.Aim(c) && c.power()+c.Hp > best {
					best = c.power() + c.Hp
					at = &Aim{Player: p, Creature: ci}
				}
			}
		}
		if at == nil {
			return nil, nil, false
		}
	}
	if def.AimMine != nil {
		best := -1
		for ci, c := range s.Players[me].Field {
			if def.AimMine(c) && c.power()+c.Hp > best {
				best = c.power() + c.Hp
				i := ci
				own = &i
			}
		}
		if own == nil {
			return nil, nil, false
		}
	}
	return at, own, true
}

// botAttack finds an attack worth making with a creature, or nil. When it goes for a player it
// picks whoever was hit the least since their last turn, and then whoever has more life: little
// life only decides when it is enough to knock them out (see BotAction). Otherwise every bot would
// gang up on the first person who got hurt, who could be out before playing twice.
func botAttack(s *State, me, ci int, c *Creature, env Env) *Action {
	bet := !s.Quick && !s.Players[me].BetUsed && env.Rng.Float64() < 0.3
	power := c.power()
	var face *Action
	for _, p := range botFoes(s, me, env) {
		foe := s.Players[p]
		protected := slices.ContainsFunc(foe.Field, func(t *Creature) bool { return t.has(KwProtector) && !t.Hidden })
		for ti, t := range foe.Field {
			if t.Hidden || (protected && !t.has(KwProtector)) {
				continue
			}
			// A fight it wins: it destroys the creature and survives the answer.
			if power >= t.Hp && t.power() < c.Hp {
				return &Action{Type: "attack", From: ci, Player: p, Target: ti, Bet: bet}
			}
		}
		if protected {
			continue
		}
		if face != nil {
			if best := s.Players[face.Player]; foe.Hits > best.Hits || (foe.Hits == best.Hits && foe.Hp <= best.Hp) {
				continue
			}
		}
		face = &Action{Type: "attack", From: ci, Player: p, Target: -1, Bet: bet}
	}
	return face
}
