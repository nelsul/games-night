package manaux

import "slices"

// PlayerView is one player as everyone sees them. Hand is only filled for yourself;
// everyone sees how many cards the others keep.
type PlayerView struct {
	ID        string   `json:"id"`
	Char      string   `json:"char"`
	Cash      int      `json:"cash"`
	At        int      `json:"at"`
	InJail    bool     `json:"in_jail"`
	JailTries int      `json:"jail_tries"`
	Hand      []string `json:"hand,omitempty"`
	HandCount int      `json:"hand_count"`
	Out       bool     `json:"out"`
	Worth     int      `json:"worth"`
	Rank      int      `json:"rank"`
	// Behind: in the bottom half of the ranking (gets the comeback help).
	Behind bool `json:"behind"`
	// The Cofrinho CDB (public, like money on the table) and whether they already
	// played the Tigrinho this turn.
	Cofre     int  `json:"cofre"`
	CofreLock int  `json:"cofre_lock"`
	Bet       bool `json:"bet"`
	// Place is where they finished (1 is the winner), once the match is over: the
	// same places the history and the ranking keep, except for a match the host ended,
	// which isn't ranked and is only ordered here.
	Place int `json:"place,omitempty"`
}

// Mine is what the viewer can do with their own spaces right now.
type Mine struct {
	Build      []int `json:"build"`
	Sell       []int `json:"sell"`
	Mortgage   []int `json:"mortgage"`
	Unmortgage []int `json:"unmortgage"`
	MaxBet     int   `json:"max_bet"`  // the biggest Tigrinho bet now
	Raisable   int   `json:"raisable"` // the most money they could raise for a debt
}

type View struct {
	Phase     string `json:"phase"`
	Round     int    `json:"round"`
	MaxRounds int    `json:"max_rounds"`
	// Inflation is the price index in percent (100 at the start): rents and the cards'
	// money are corrected by it.
	Inflation int          `json:"inflation"`
	Turn      string       `json:"turn"`
	Players   []PlayerView `json:"players"`
	Owner     []string     `json:"owner"`
	Level     []int        `json:"level"`
	Mortgaged []bool       `json:"mortgaged"`
	// Rent is what landing on each space costs now (before the half rent of the last
	// player); for institutes it is what each point of the dice costs, in R$ mil; -1 for
	// unowned spaces.
	Rent      []int          `json:"rent"`
	Dice      [2]int         `json:"dice"`
	Again     bool           `json:"again"` // rolled doubles: this roll is the second (or third) of the turn
	Pending   int            `json:"pending"`
	Choice    []string       `json:"choice,omitempty"`
	Debt      *Debt          `json:"debt,omitempty"`
	Trade     *Trade         `json:"trade,omitempty"`
	Pot       int            `json:"pot"`
	Cheia     bool           `json:"cheia"`
	RiverIn   int            `json:"river_in"` // rounds until the river turns (counting this one)
	Embargo   *Embargo       `json:"embargo,omitempty"`
	Discount  bool           `json:"discount"`
	Tax       int            `json:"tax"` // what the IPTU would cost the viewer now
	Winner    string         `json:"winner,omitempty"`
	Events    []Event        `json:"events"`
	DeckSizes map[string]int `json:"deck_sizes"`
	Mine      Mine           `json:"mine"`
	Leader    string         `json:"leader"`
	Last      string         `json:"last"`

	// Refund is what selling one construction on each space gives back (0 when none).
	Refund []int `json:"refund"`

	// Cover is who the viewer could play for, as the host, once the table has been still
	// long enough (standin.go).
	Cover *CoverView `json:"cover,omitempty"`
}

// Static is the part of the rules that never changes during a match: the board, groups,
// levels, cards, characters, the extras' numbers and the pace of the animations. It
// isn't sent with every view; the web keeps a copy in
// web/src/lib/games/manaux/static.json, which TestWebStaticCopy keeps in sync (run it
// with UPDATE=1 to rewrite the copy).
type Static struct {
	Board      []Space  `json:"board"`
	Groups     []Group  `json:"groups"`
	Levels     []string `json:"levels"`
	Cards      []Card   `json:"cards"`
	Characters []string `json:"characters"`
	BoatRent   []int    `json:"boat_rent"`
	Extras     Extras   `json:"extras"`
	Pace       Pace     `json:"pace"`
}

func StaticData() Static {
	return Static{
		Board: Board, Groups: Groups, Levels: Levels, Cards: Cards, Characters: Characters, BoatRent: BoatRent,
		Extras: Extras{
			MinBet: MinBet, MinDeposit: MinDeposit, CofreRate: CofreRate, CofreLock: CofreLockTurns, CofreFee: CofreEarlyFee,
			InflationEvery: InflationEvery, InflationStep: InflationStep,
		},
		Pace: Pacing,
	}
}

// Extras are the numbers of the Tigrinho, the Cofrinho CDB and the IPCA.
type Extras struct {
	MinBet         int `json:"min_bet"`
	MinDeposit     int `json:"min_deposit"`
	CofreRate      int `json:"cofre_rate"`
	CofreLock      int `json:"cofre_lock"`
	CofreFee       int `json:"cofre_fee"`
	InflationEvery int `json:"inflation_every"`
	InflationStep  int `json:"inflation_step"`
}

func ViewFor(s *State, me string) View {
	v := View{
		Phase: s.Phase, Round: s.Round, MaxRounds: s.MaxRounds, Turn: s.Players[s.Turn].ID,
		Owner: slices.Clone(s.Owner), Level: slices.Clone(s.Level), Mortgaged: slices.Clone(s.Mortgaged),
		Dice: s.Dice, Again: s.Phase == PhaseRoll && s.Doubles > 0, Pending: s.Pending, Debt: s.Debt, Trade: s.Trade,
		Pot: s.Pot, Cheia: s.Cheia(), RiverIn: 3 - (s.Round-1)%3, Embargo: s.Embargo, Discount: s.Discount,
		Winner: s.Winner, Events: append([]Event{}, s.Events...), DeckSizes: map[string]int{},
		Leader: s.leader(), Last: s.last(), Inflation: s.Infl(),
		Mine: Mine{Build: []int{}, Sell: []int{}, Mortgage: []int{}, Unmortgage: []int{}},
	}
	if s.Players[s.Turn].ID == me && len(s.Choice) == 2 {
		v.Choice = slices.Clone(s.Choice)
	}
	for d, cards := range s.Decks {
		v.DeckSizes[d] = len(cards)
	}
	var places map[string]int
	if s.Phase == PhaseOver {
		places = s.places()
	}
	for _, p := range s.Players {
		pv := PlayerView{Place: places[p.ID], ID: p.ID, Char: p.Char, Cash: p.Cash, At: p.At, InJail: p.InJail, JailTries: p.JailTries, HandCount: len(p.Hand), Out: p.Out, Cofre: p.Cofre, CofreLock: p.CofreLock, Bet: p.Bet}
		if !p.Out {
			pv.Worth, pv.Rank, pv.Behind = s.Worth(p.ID), s.Rank(p.ID), s.Behind(p.ID)
		}
		if p.ID == me {
			pv.Hand = slices.Clone(p.Hand)
		}
		v.Players = append(v.Players, pv)
	}
	if s.player(me) != nil {
		v.Tax = s.Tax(me)
	}
	for i, sp := range Board {
		r := -1
		if s.Owner[i] != "" {
			switch sp.Kind {
			case KindInst:
				r = 4
				if s.countKind(s.Owner[i], KindInst) == 2 {
					r = 10
				}
				r = s.inflate(r*K) / K
				if s.Mortgaged[i] {
					r = 0
				}
			default:
				r = s.Rent(i, "", 1)
			}
		}
		v.Rent = append(v.Rent, r)
		v.Refund = append(v.Refund, s.SellRefund(i))
	}
	if p := s.player(me); p != nil && !p.Out {
		v.Mine.MaxBet = s.MaxBet(p)
		v.Mine.Raisable = s.Raisable(p)
	}
	// What the viewer may do with their spaces right now.
	if p := s.player(me); p != nil && !p.Out && s.Players[s.Turn].ID == me {
		canBuild := s.Phase == PhaseRoll || s.Phase == PhaseDone
		canRaise := canBuild || s.Phase == PhaseDebt || s.Phase == PhaseBuy
		for i, sp := range Board {
			if s.Owner[i] != me {
				continue
			}
			if canBuild && sp.Kind == KindProp && s.CanBuild(i) == nil && p.Cash >= s.BuildCost(i) {
				v.Mine.Build = append(v.Mine.Build, i)
			}
			if canRaise && sp.Kind == KindProp && s.Level[i] > 0 {
				top := true
				for _, j := range s.groupSpaces(sp.Group) {
					if s.Level[j] > s.Level[i] {
						top = false
					}
				}
				if top {
					v.Mine.Sell = append(v.Mine.Sell, i)
				}
			}
			if canRaise && !s.Mortgaged[i] && (sp.Kind != KindProp || !s.groupBuilt(sp.Group)) {
				v.Mine.Mortgage = append(v.Mine.Mortgage, i)
			}
			if canBuild && s.Mortgaged[i] && p.Cash >= UnmortgageCost(i) {
				v.Mine.Unmortgage = append(v.Mine.Unmortgage, i)
			}
		}
	}
	return v
}
