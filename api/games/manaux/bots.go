package manaux

import (
	"math/rand/v2"
	"slices"
	"strconv"
)

// BotAction is what a bot does next, or nil when it has nothing to do. Bots play for
// groups: they stretch to buy a space that completes one of theirs or blocks someone
// else's, propose trades that complete their groups (paying, or completing the
// other side's too), build while keeping a cushion against the rents out there, and
// accept a trade when it is worth more to them than it costs, counting the groups it
// makes or hands over.
func BotAction(s *State, bot string, rng *rand.Rand) *Action { return botAction(s, bot, rng, false) }

// botAction is BotAction; with standIn it plays for a person who is away (standin.go), and
// leaves out what only they should decide: bets, savings and trade offers.
func botAction(s *State, bot string, rng *rand.Rand, standIn bool) *Action {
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
		if s.checkTrade(t) == nil && botAccepts(s, me, t) {
			return &Action{Type: "accept"}
		}
		return &Action{Type: "reject"}
	}
	if s.Players[s.Turn].ID != bot {
		return nil
	}
	// An offer to someone who didn't answer for a whole round is taken back.
	if t := s.Trade; t != nil && t.From == bot && t.Round < s.Round {
		return &Action{Type: "cancel"}
	}
	switch s.Phase {
	case PhaseRoll:
		if me.InJail {
			if slices.Contains(me.Hand, "habeas") {
				return &Action{Type: "play", Card: "habeas"}
			}
			// With the board full of constructions, jail is the safest place: stay and
			// try for doubles. Early on, pay to get back to buying.
			if me.Cash > 300*K && !dangerous(s, bot) {
				return &Action{Type: "pay_jail"}
			}
			return &Action{Type: "roll"}
		}
		if a := botManage(s, me, standIn); a != nil {
			return a
		}
		if !standIn {
			if a := botMoney(s, me, rng); a != nil {
				return a
			}
		}
		return &Action{Type: "roll"}
	case PhaseBuy:
		i := s.Pending
		cushion := max(100*K, danger(s, bot)/2)
		switch {
		case completesFor(s, bot, i):
			cushion = 10 * K
		case blocksRival(s, bot, i):
			cushion = 40 * K
		case Board[i].Kind == KindBoat && s.countKind(bot, KindBoat) > 0:
			cushion = 60 * K
		}
		if me.Cash-Board[i].Price >= cushion {
			return &Action{Type: "buy"}
		}
		return &Action{Type: "skip"}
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
		// Then mortgage what isn't part of a full group, then sell constructions, and only
		// then mortgage the groups.
		v := ViewFor(s, bot)
		for _, i := range v.Mine.Mortgage {
			if Board[i].Kind != KindProp || !s.OwnsGroup(bot, Board[i].Group) {
				return &Action{Type: "mortgage", Space: i}
			}
		}
		if len(v.Mine.Sell) > 0 {
			return &Action{Type: "sell", Space: v.Mine.Sell[0]}
		}
		if len(v.Mine.Mortgage) > 0 {
			return &Action{Type: "mortgage", Space: v.Mine.Mortgage[0]}
		}
		return &Action{Type: "bankrupt"}
	case PhaseDone:
		if a := botManage(s, me, standIn); a != nil {
			return a
		}
		return &Action{Type: "end"}
	}
	return nil
}

// botManage builds, plays a kept card, proposes a trade or pays a mortgage back.
func botManage(s *State, me *Player, standIn bool) *Action {
	v := ViewFor(s, me.ID)
	// Build while what is left covers about half the worst rent it could land on.
	if len(v.Mine.Build) > 0 {
		if slices.Contains(me.Hand, "promo") && !s.Discount {
			return &Action{Type: "play", Card: "promo"}
		}
		cushion := max(120*K, danger(s, me.ID)/2)
		for _, i := range v.Mine.Build {
			if me.Cash-s.BuildCost(i) >= cushion {
				return &Action{Type: "build", Space: i}
			}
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
	if !standIn {
		if a := botOffer(s, me); a != nil {
			return a
		}
	}
	// Pay mortgages back when rich, the spaces of a full group first (so it can build).
	best := -1
	for _, i := range v.Mine.Unmortgage {
		if me.Cash-UnmortgageCost(i) < 300*K {
			continue
		}
		if best < 0 || (Board[i].Kind == KindProp && s.OwnsGroup(me.ID, Board[i].Group)) {
			best = i
		}
	}
	if best >= 0 {
		return &Action{Type: "unmortgage", Space: best}
	}
	return nil
}

// ---------- what a space and a trade are worth to a bot ----------

// groupValue is what completing a group adds: the price of all its spaces again, since a
// full group charges double and can be built on.
func groupValue(g int) int {
	v := 0
	for _, sp := range Board {
		if sp.Kind == KindProp && sp.Group == g {
			v += sp.Price
		}
	}
	return v
}

// completesFor reports whether space i would give id a full group.
func completesFor(s *State, id string, i int) bool {
	if Board[i].Kind != KindProp {
		return false
	}
	for _, j := range s.groupSpaces(Board[i].Group) {
		if j != i && s.Owner[j] != id {
			return false
		}
	}
	return true
}

// blocksRival reports whether someone else owns every other space of i's group.
func blocksRival(s *State, id string, i int) bool {
	if Board[i].Kind != KindProp {
		return false
	}
	rival := ""
	for _, j := range s.groupSpaces(Board[i].Group) {
		if j == i {
			continue
		}
		o := s.Owner[j]
		if o == "" || o == id || (rival != "" && o != rival) {
			return false
		}
		rival = o
	}
	return rival != ""
}

// danger is the worst rent id could pay now on someone else's space (a 7 on the dice).
func danger(s *State, id string) int {
	worst := 0
	for i := range Board {
		if o := s.Owner[i]; o != "" && o != id {
			worst = max(worst, s.Rent(i, id, 7))
		}
	}
	return worst
}

// dangerous: late enough, with enough built around, that staying in jail pays off.
func dangerous(s *State, id string) bool {
	levels := 0
	for i := range Board {
		if o := s.Owner[i]; o != "" && o != id {
			levels += s.Level[i]
		}
	}
	return levels >= 8
}

// tradeGain is what a trade is worth to me (positive is good): the spaces and money I
// get minus what I give, plus a group it completes for me, minus one it breaks, and minus
// part of a group it completes for the other side: more when they are well ahead of me,
// less when they are well behind.
func tradeGain(s *State, me, other string, gets []int, getMoney int, gives []int, giveMoney int) int {
	worth := func(i int) int {
		if s.Mortgaged[i] {
			return Board[i].Price / 2
		}
		return Board[i].Price
	}
	gain := getMoney - giveMoney
	after := slices.Clone(s.Owner)
	touched := map[int]bool{}
	for _, i := range gets {
		gain += worth(i)
		after[i] = me
		if Board[i].Kind == KindProp {
			touched[Board[i].Group] = true
		}
	}
	for _, i := range gives {
		gain -= worth(i)
		after[i] = other
		if Board[i].Kind == KindProp {
			touched[Board[i].Group] = true
		}
	}
	full := func(owner []string, id string, g int) bool {
		for _, i := range s.groupSpaces(g) {
			if owner[i] != id {
				return false
			}
		}
		return true
	}
	// Handing a group to someone well ahead hurts more than to someone well behind.
	threat := 60
	switch wMe, wOther := s.Worth(me), s.Worth(other); {
	case wOther*4 > wMe*5:
		threat = 100
	case wOther*4 < wMe*3:
		threat = 30
	}
	for g := range touched {
		v := groupValue(g)
		switch mineBefore, mineAfter := full(s.Owner, me, g), full(after, me, g); {
		case mineAfter && !mineBefore:
			gain += v
		case mineBefore && !mineAfter:
			gain -= v
		}
		switch theirsBefore, theirsAfter := full(s.Owner, other, g), full(after, other, g); {
		case theirsAfter && !theirsBefore:
			gain -= v * threat / 100
		case theirsBefore && !theirsAfter:
			gain += v / 2
		}
	}
	return gain
}

// margin is how much better than even a trade must be: a little, so trades happen.
func margin(gets, gives []int, money int) int {
	v := money
	for _, i := range append(slices.Clone(gets), gives...) {
		v += Board[i].Price
	}
	return max(10*K, v/20)
}

// botAccepts takes a trade worth more to the bot than it costs, without going broke.
func botAccepts(s *State, me *Player, t *Trade) bool {
	if t.GetMoney > me.Cash-50*K {
		return false
	}
	gain := tradeGain(s, me.ID, t.From, t.GiveSpaces, t.GiveMoney, t.GetSpaces, t.GetMoney)
	return gain >= margin(t.GiveSpaces, t.GetSpaces, t.GiveMoney+t.GetMoney)
}

// The groups from Centro-Oeste on are dear: a bot only trades for one with at least
// dearRounds rounds still to come. (In simulations of 12 rounds, whoever closed one first
// won 3% to 9% of the matches.)
const (
	dearGroup  = 4
	dearRounds = 12
)

func askKey(from, to string, space int) string {
	return from + ">" + to + ":" + strconv.Itoa(space)
}

// botOffer proposes the best trade that completes one of the bot's groups: where it
// misses spaces that one other player has, it offers money, or one of its own spaces
// (best one that completes a group for them) plus money, as little as the other side
// would take. Not the same offer to the same player twice in three rounds. Near the end
// (always, in a short match) it leaves the dear groups alone: there is no time for their
// rents to pay back what closing them costs.
func botOffer(s *State, me *Player) *Action {
	if s.Trade != nil || s.Round < 2 {
		return nil
	}
	var best *Action
	bestGain := 0
	for g := range Groups {
		if s.groupBuilt(g) || (g >= dearGroup && s.MaxRounds-s.Round < dearRounds) {
			continue
		}
		var missing []int
		mine, other := 0, ""
		ok := true
		for _, i := range s.groupSpaces(g) {
			switch o := s.Owner[i]; {
			case o == me.ID:
				mine++
			case o == "" || (other != "" && o != other):
				ok = false
			default:
				other = o
				missing = append(missing, i)
			}
		}
		if !ok || mine == 0 || len(missing) == 0 {
			continue
		}
		if p := s.player(other); p == nil || p.Out {
			continue
		}
		if r, asked := s.Asked[askKey(me.ID, other, missing[0])]; asked && s.Round-r < 3 {
			continue
		}
		// What the bot can give besides money: one of its spaces outside its full groups
		// and outside groups with constructions.
		options := [][]int{nil}
		for j := range Board {
			if s.Owner[j] != me.ID || Board[j].Price == 0 {
				continue
			}
			if Board[j].Kind == KindProp && (Board[j].Group == g || s.groupBuilt(Board[j].Group) || s.OwnsGroup(me.ID, Board[j].Group)) {
				continue
			}
			options = append(options, []int{j})
		}
		for _, gives := range options {
			// The least money (in R$ 10 mil steps) the other side would take.
			theirs := tradeGain(s, other, me.ID, gives, 0, missing, 0)
			money := 0
			for theirs+money < margin(gives, missing, money) {
				money += 10 * K
			}
			if money > me.Cash-150*K {
				continue
			}
			gain := tradeGain(s, me.ID, other, missing, 0, gives, money)
			if gain < margin(missing, gives, money) || gain <= bestGain {
				continue
			}
			bestGain = gain
			best = &Action{Type: "offer", To: other, GiveMoney: money, GiveSpaces: slices.Clone(gives), GetSpaces: slices.Clone(missing)}
			if best.GiveSpaces == nil {
				best.GiveSpaces = []int{}
			}
		}
	}
	return best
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
