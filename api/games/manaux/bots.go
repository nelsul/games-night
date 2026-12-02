package manaux

import (
	"math/rand/v2"
	"slices"
)

// BotAction is what a bot does next, or nil when it has nothing to do. Bots keep a
// cash cushion, buy what they can afford, build when they own a full group, bid up to
// the price in auctions and only accept trades that are clearly good for them.
func BotAction(s *State, bot string, rng *rand.Rand) *Action {
	me := s.player(bot)
	if me == nil || me.Out || s.Phase == PhaseOver {
		return nil
	}
	if s.Phase == PhasePick {
		if me.Char != "" {
			return nil
		}
		var free []string
		for _, c := range Characters {
			taken := false
			for _, p := range s.Players {
				if p.Char == c {
					taken = true
				}
			}
			if !taken {
				free = append(free, c)
			}
		}
		return &Action{Type: "pick", Char: free[rng.IntN(len(free))]}
	}
	if t := s.Trade; t != nil && t.To == bot {
		if s.checkTrade(t) == nil && botLikes(s, t) {
			return &Action{Type: "accept"}
		}
		return &Action{Type: "reject"}
	}
	if s.Phase == PhaseAuction && s.Auction != nil {
		au := s.Auction
		if slices.Contains(au.Out, bot) || au.Bidder == bot {
			return nil
		}
		// A bot says its price at once (so the bids don't race people's taps), a little
		// under the space's price.
		next := max(MinBid, au.High+MinBid)
		limit := min(Board[au.Space].Price*(8+rng.IntN(3))/10/MinBid*MinBid, me.Cash-100*K)
		if next <= limit {
			return &Action{Type: "bid", Amount: limit}
		}
		return &Action{Type: "pass"}
	}
	if s.Players[s.Turn].ID != bot {
		return nil
	}
	switch s.Phase {
	case PhaseRoll:
		if me.InJail {
			if slices.Contains(me.Hand, "habeas") {
				return &Action{Type: "play", Card: "habeas"}
			}
			if me.Cash > 300*K {
				return &Action{Type: "pay_jail"}
			}
			return &Action{Type: "roll"}
		}
		if a := botManage(s, me); a != nil {
			return a
		}
		if a := botMoney(s, me, rng); a != nil {
			return a
		}
		return &Action{Type: "roll"}
	case PhaseBuy:
		if me.Cash-Board[s.Pending].Price >= 100*K {
			return &Action{Type: "buy"}
		}
		return &Action{Type: "decline"}
	case PhaseCard:
		best, score := 0, -1000
		for k, id := range s.Choice {
			if v := cardScore(s, bot, id); v > score {
				best, score = k, v
			}
		}
		return &Action{Type: "choose", Index: best}
	case PhaseDebt:
		if me.Cash >= s.Debt.Amount {
			return &Action{Type: "pay"}
		}
		// The cofrinho first, even locked: its 10% fee costs less than selling buildings.
		if me.Cofre > 0 {
			return &Action{Type: "withdraw"}
		}
		v := ViewFor(s, bot)
		if len(v.Mine.Sell) > 0 {
			return &Action{Type: "sell", Space: v.Mine.Sell[0]}
		}
		if len(v.Mine.Mortgage) > 0 {
			return &Action{Type: "mortgage", Space: v.Mine.Mortgage[0]}
		}
		return &Action{Type: "bankrupt"}
	case PhaseDone:
		if a := botManage(s, me); a != nil {
			return a
		}
		return &Action{Type: "end"}
	}
	return nil
}

// botManage builds, plays a kept card or pays a mortgage back when the bot can spare it.
func botManage(s *State, me *Player) *Action {
	v := ViewFor(s, me.ID)
	if len(v.Mine.Build) > 0 {
		if slices.Contains(me.Hand, "promo") && !s.Discount {
			return &Action{Type: "play", Card: "promo"}
		}
		i := v.Mine.Build[0]
		if me.Cash-s.BuildCost(i) >= 250*K {
			return &Action{Type: "build", Space: i}
		}
	}
	if slices.Contains(me.Hand, "embargo") && s.Embargo == nil {
		if lead := s.leader(); lead != "" && lead != me.ID {
			for g := len(Groups) - 1; g >= 0; g-- {
				if s.OwnsGroup(lead, g) {
					return &Action{Type: "play", Card: "embargo", Group: g}
				}
			}
		}
	}
	for _, i := range v.Mine.Unmortgage {
		if me.Cash-UnmortgageCost(i) >= 400*K {
			return &Action{Type: "unmortgage", Space: i}
		}
	}
	return nil
}

func cardScore(s *State, bot string, id string) int {
	switch id {
	case "habeas", "promo", "embargo", "catraia":
		return 80
	case "rifa", "projeto", "incubadora", "hackathon":
		return 150
	case "cupuacu", "bolsa", "contrato", "devolucao", "aniversario", "patente":
		return 90
	case "tambaqui", "vaquinha", "mutirao", "carona":
		return 60
	case "chuva", "show", "aeroporto", "visita", "atraso":
		return 0
	case "onibus":
		return -100
	}
	return -50 // the ones that cost money
}

// botLikes accepts a trade that gives the bot clearly more than it gives away, and
// never one that hands the other player a full group for less than half again its value.
func botLikes(s *State, t *Trade) bool {
	value := func(spaces []int) int {
		v := 0
		for _, i := range spaces {
			v += Board[i].Price
			if s.Mortgaged[i] {
				v -= Board[i].Price / 2
			}
		}
		return v
	}
	get := value(t.GiveSpaces) + t.GiveMoney
	give := value(t.GetSpaces) + t.GetMoney
	need := give*11/10 + 20*K
	for _, i := range t.GetSpaces {
		if Board[i].Kind != KindProp {
			continue
		}
		g := Board[i].Group
		full := true
		for _, j := range s.groupSpaces(g) {
			if s.Owner[j] != t.From && !slices.Contains(t.GetSpaces, j) {
				full = false
			}
		}
		if full {
			need = max(need, give*5/2)
		}
		// Breaking up a full group of its own costs a lot more.
		if s.OwnsGroup(t.To, g) {
			need = max(need, give*2)
		}
	}
	return get >= need
}

// botMoney uses the cofrinho and, now and then, the Tigrinho before rolling: it takes
// the cofrinho out when it's free and cash runs low, saves some when it's rich, and
// bets a little when it's behind.
func botMoney(s *State, me *Player, rng *rand.Rand) *Action {
	if me.Cofre > 0 && me.CofreLock == 0 && (me.Cash < 300*K || rng.IntN(3) == 0) {
		return &Action{Type: "withdraw"}
	}
	if me.Cofre == 0 && me.Cash > 900*K && rng.IntN(4) == 0 {
		return &Action{Type: "deposit", Amount: 200 * K}
	}
	if !me.Bet && s.Behind(me.ID) && me.Cash > 200*K && rng.IntN(7) == 0 {
		return &Action{Type: "bet", Amount: 20 * K}
	}
	return nil
}
