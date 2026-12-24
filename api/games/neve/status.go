package neve

// Statuses, on heroes and creatures alike.
const (
	StBleed     = "sangrando"
	StPoison    = "envenenado"
	StStunned   = "atordoado"
	StSlow      = "lento"
	StExposed   = "exposto"
	StWeak      = "fraco"
	StRattled   = "atrapalhado"
	StInspired  = "inspirado"
	StProtected = "protegido"
	StMuted     = "calado" // can't use the class ability
)

var statusNames = map[string]string{
	StBleed: "Sangrando", StPoison: "Envenenado", StStunned: "Atordoado", StSlow: "Lento", StExposed: "Exposto",
	StWeak: "Fraco", StRattled: "Atrapalhado", StInspired: "Inspirado", StProtected: "Protegido", StMuted: "Calado",
}

var statusTexts = map[string]string{
	StBleed: "Perde vida no começo do turno.", StPoison: "Perde vida no começo do turno. Na estrada, perde uma vez por dia até ser tratado.",
	StStunned: "Perde o próximo turno.", StSlow: "−20 de Presteza e −10% em cada slot.",
	StExposed: "−2 de Armadura e de Resistência.", StWeak: "Causa 25% menos dano.",
	StRattled: "−10% em cada slot.", StInspired: "+10% em cada slot.",
	StProtected: "+2 de Armadura e de Resistência.", StMuted: "Não usa a habilidade de classe.",
}

var statusTurns = map[string]int{
	StBleed: 3, StPoison: 4, StStunned: 1, StSlow: 2, StExposed: 3, StWeak: 2, StRattled: 2, StInspired: 2, StProtected: 2, StMuted: 2,
}

// Status is one on someone, with the turns it still has.
type Status struct {
	ID    string `json:"id"`
	N     int    `json:"n,omitempty"`
	Turns int    `json:"turns"`
	Fresh bool   `json:"fresh,omitempty"` // put on during its bearer's own turn: that turn doesn't count
}

func bad(id string) bool { return id != StInspired && id != StProtected }

func hasStatus(list []Status, id string) bool {
	for _, s := range list {
		if s.ID == id {
			return true
		}
	}
	return false
}

// put adds a status; the same one again starts over and keeps the larger number.
func put(list []Status, id string, n int, fresh bool) []Status {
	for i := range list {
		if list[i].ID == id {
			list[i].N, list[i].Turns, list[i].Fresh = max(list[i].N, n), statusTurns[id], fresh
			return list
		}
	}
	return append(list, Status{ID: id, N: n, Turns: statusTurns[id], Fresh: fresh})
}

func drop(list []Status, ids ...string) []Status {
	var out []Status
	for _, s := range list {
		gone := false
		for _, id := range ids {
			gone = gone || s.ID == id
		}
		if !gone {
			out = append(out, s)
		}
	}
	return out
}

// cleanse takes up to n bad statuses away, the oldest first.
func cleanse(list []Status, n int) (out []Status, gone int) {
	for _, s := range list {
		if bad(s.ID) && gone < n {
			gone++
			continue
		}
		out = append(out, s)
	}
	return out, gone
}

// age is the end of the bearer's turn.
func age(list []Status) []Status {
	var out []Status
	for _, s := range list {
		if s.Fresh {
			s.Fresh = false
		} else {
			s.Turns--
		}
		if s.Turns > 0 {
			out = append(out, s)
		}
	}
	return out
}

// guarded is what the statuses do to armor and resistance.
func guarded(list []Status) int {
	n := 0
	if hasStatus(list, StProtected) {
		n += 2
	}
	if hasStatus(list, StExposed) {
		n -= 2
	}
	return n
}

// Types of Event.
const (
	EvPick     = "pick"
	EvRoll     = "roll"
	EvReignite = "reignite"
	EvSpark    = "spark"
	EvBrasa    = "brasa"
	EvAct      = "act"  // a creature starts a move
	EvHit      = "hit"  // life lost to a blow
	EvBurn     = "burn" // life lost to a status, the cold or the road
	EvHeal     = "heal"
	EvMiss     = "miss"
	EvStatus   = "status"
	EvCleanse  = "cleanse"
	EvStunned  = "stunned" // a turn lost
	EvGuard    = "guard"
	EvCover    = "cover"
	EvClass    = "class"
	EvUse      = "use"
	EvSummon   = "summon"
	EvFled     = "fled"
	EvDown     = "down"
	EvUp       = "up"
	EvCandle   = "candle"
	EvDaysLost = "days_lost"
	EvRound    = "round"
	EvFight    = "fight"
	EvWin      = "win"
	EvLost     = "lost_fight"
	EvLevel    = "level"
	EvGold     = "gold"
	EvItem     = "item"
	EvMove     = "move"
	EvDay      = "day"
	EvSeason   = "season"
	EvCold     = "cold_night"
	EvOmen     = "omen"
	EvOmenDown = "omen_down"
	EvBlessing = "blessing"
	EvQuest    = "quest"
	EvPhase2   = "phase2"
	EvBell     = "bell"
	EvRing     = "ring"
	EvOver     = "over"
	EvStory    = "story"  // a scene of the story: its id in Text
	EvVote     = "vote"   // somebody said what to do with her
	EvIce      = "ice"    // the ice came down: rows in Amount, its edge in Y
	EvFrozen   = "frozen" // and took a village
	EvHeld     = "held"   // or didn't
	EvProwl    = "prowl"  // something walked in the night
	EvWood     = "wood"   // a village sent firewood up: the ice loses a day
	EvBreak    = "break"  // a thing broke in somebody's hands
	EvMend     = "mend"
	EvRow      = "row"  // a hero changed rows
	EvLoad     = "load" // a crossbow loaded again
	EvArm      = "arm"  // something else out of the bag, in the middle of a fight
)
