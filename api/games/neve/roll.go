package neve

import (
	"math/rand/v2"
	"slices"
)

// Attr is one of a hero's six attributes. Its value is the chance, in percent, that a slot
// of a roll using it succeeds.
type Attr int

const (
	For Attr = iota // Força
	Des             // Destreza
	Arc             // Arcano
	Dev             // Devoção
	Vig             // Vigor
	Pre             // Presteza
)

var attrNames = [6]string{"Força", "Destreza", "Arcano", "Devoção", "Vigor", "Presteza"}

const (
	minChance = 5
	maxChance = 90
	// sparksPerBrasa is how many failed rolls it takes to get an ember back.
	sparksPerBrasa = 4
)

func clampChance(c int) int { return min(max(c, minChance), maxChance) }

// Slot is one of a roll's slots.
type Slot struct {
	OK  bool `json:"ok"`
	Lit bool `json:"lit,omitempty"` // it had failed: a Brasa lit it again
}

// Kinds of roll.
const (
	RollAbility = "habilidade"
	RollFlee    = "fuga"
	RollAmbush  = "emboscada"
	RollMarch   = "marcha"
	RollChoice  = "escolha" // an event, a landmark or a site's room
)

// Roll is a row of slots that was rolled. While it waits for its owner to spend Brasa or
// let it be, it stays in the state as it fell: reconnecting never rolls it again.
type Roll struct {
	Kind   string `json:"kind"`
	Hero   string `json:"hero"`
	Label  string `json:"label"`
	Attr   Attr   `json:"attr"`
	Chance int    `json:"chance"`
	Need   int    `json:"need"` // successes needed; 0 when every one counts
	Slots  []Slot `json:"slots"`
	Burned int    `json:"burned"`         // Brasa spent on it
	Sure   bool   `json:"sure,omitempty"` // Sem Pressa: nobody rolled it
	// What it is for.
	Ability string `json:"ability,omitempty"`
	Target  int    `json:"target,omitempty"`
	Ally    string `json:"ally,omitempty"`
	Option  string `json:"option,omitempty"`
	Place   int    `json:"place,omitempty"`  // the event or site the test is for
	Pierce  bool   `json:"pierce,omitempty"` // Golpe de Passagem: past all armor
}

func (r *Roll) hits() int {
	n := 0
	for _, s := range r.Slots {
		if s.OK {
			n++
		}
	}
	return n
}

func (r *Roll) perfect() bool { return r.hits() == len(r.Slots) }

// throw rolls n slots at the given chance.
func throw(n, chance int, rng *rand.Rand) []Slot {
	out := make([]Slot, n)
	for i := range out {
		out[i].OK = rng.IntN(100) < chance
	}
	return out
}

// atLeast is the chance, from 0 to 1, of k or more successes in n slots.
func atLeast(k, n, chance int) float64 {
	p := float64(chance) / 100
	total := 0.0
	for i := max(k, 0); i <= n; i++ {
		c := 1.0
		for j := 0; j < i; j++ {
			c = c * float64(n-j) / float64(j+1)
		}
		for range i {
			c *= p
		}
		for range n - i {
			c *= 1 - p
		}
		total += c
	}
	return total
}

func percent(p float64) int { return int(p*100 + 0.5) }

// share is amount times hits over slots, to the nearest whole number.
func share(amount, hits, slots int) int {
	if slots == 0 {
		return amount
	}
	return (2*amount*hits + slots) / (2 * slots)
}

// quarterMore is a Perfect's damage: a quarter more, rounded up.
func quarterMore(n int) int { return (n*5 + 3) / 4 }

// addSpark gives h what a failed slot is worth: four of them are a Brasa. With no room for
// another Brasa (or under the Silêncio Branco) they stop at three.
func (s *State) addSpark(h *Hero) {
	h.Sparks++
	if h.Sparks < sparksPerBrasa {
		s.emit(Event{Type: EvSpark, Hero: h.ID, Amount: h.Sparks})
		return
	}
	if h.Brasa >= h.maxBrasa() || s.omen("silencio_branco") {
		h.Sparks = sparksPerBrasa - 1
		return
	}
	h.Sparks = 0
	s.addBrasa(h, 1)
}

// addBrasa gives h n embers, up to what they can carry.
func (s *State) addBrasa(h *Hero, n int) {
	n = min(n, h.maxBrasa()-h.Brasa)
	if n <= 0 {
		return
	}
	h.Brasa += n
	s.emit(Event{Type: EvBrasa, Hero: h.ID, Amount: n, HP: h.Brasa})
}

// takeBrasa takes an ember from h; false when there was none.
func (s *State) takeBrasa(h *Hero) bool {
	if h.Brasa <= 0 {
		return false
	}
	h.Brasa--
	s.emit(Event{Type: EvBrasa, Hero: h.ID, Amount: -1, HP: h.Brasa})
	return true
}

// begin shows a roll that was just thrown. It settles at once when there is nothing to
// mend, nothing to mend it with, or nothing to gain by it; otherwise it waits for its owner
// (reignite). It reports whether the roll is waiting.
func (s *State) begin(h *Hero, r *Roll) (waiting bool) {
	s.emit(Event{Type: EvRoll, Hero: h.ID, Foe: r.Target, Ally: r.Ally, Text: r.Label, Slots: slices.Clone(r.Slots), Amount: r.Chance, Perfect: r.perfect()})
	return !r.perfect() && h.Brasa > 0 && !s.moot(h, r)
}

// moot says that lighting every failed slot of a roll again would change nothing: there is
// nothing to ask its owner.
func (s *State) moot(h *Hero, r *Roll) bool {
	done, but := s.enough(h, r)
	return done != "" && but == ""
}

// enough says in words that a roll already did all it is for, or "" when it didn't; and what
// lighting the rest again is still worth, besides that.
func (s *State) enough(h *Hero, r *Roll) (done, but string) {
	hits, all := r.hits(), len(r.Slots)
	if r.Kind != RollAbility {
		if r.Need > 0 && s.outcomeOf(h, r, hits) == s.outcomeOf(h, r, all) {
			return "Já deu certo.", ""
		}
		return "", ""
	}
	ab := h.rolled(r)
	if hits == 0 {
		return "", ""
	}
	if ab.helps() {
		for _, o := range s.standing() {
			if room := o.maxHP() - o.HP; (ab.All || o.ID == r.Ally) && min(s.mended(o, s.mend(h, ab, hits)), room) != min(s.mended(o, s.mend(h, ab, all)), room) {
				return "", ""
			}
		}
		done = "Já cura tudo."
		if ab.Perfect != nil {
			return "", ""
		}
	} else {
		done = "Já derruba."
		for _, e := range s.foesUp() {
			if ab.All && !s.reachable(h, e) || !ab.All && e.ID != r.Target {
				continue
			}
			now, then := s.blow(h, ab, e, hits, r.Burned > 0, r.Pierce), s.blow(h, ab, e, all, true, r.Pierce)
			if min(now, e.HP) != min(then, e.HP) {
				return "", ""
			}
			if now < e.HP {
				done = "O dano já é o mesmo."
			}
			// The last ember spent on a guardian's last blow is an achievement.
			if now >= e.HP && e.def().Guardian > 0 && all-hits >= h.Brasa && !slices.Contains(s.Stats.LastEmber, h.Owner) {
				but = "A última Brasa aqui vale uma conquista."
			}
		}
		// Nothing is worth more than the end of the fight.
		if but == "" && done == "Já derruba." && !slices.ContainsFunc(s.foesUp(), func(e *Foe) bool {
			return !(ab.All && s.reachable(h, e) || !ab.All && e.ID == r.Target)
		}) && !slices.ContainsFunc(s.foesUp(), func(e *Foe) bool { return bosses[e.Def] != "" }) {
			return "Já acaba com a luta.", ""
		}
		// What a Perfeito does to a creature that falls anyway is nothing.
		if p := ab.Perfect; p != nil && (done != "Já derruba." || p.To != "alvo" && p.To != "inimigos") {
			return "", ""
		}
	}
	if but == "" {
		// A Bardo shares a spark when somebody rolls a Perfeito.
		for _, o := range s.standing() {
			if o != h && h.is(ClassBard) {
				but = "Perfeito: 1 Faísca para cada aliado."
			} else if o != h && o.is(ClassBard) {
				but = "Perfeito: 1 Faísca para " + o.name() + "."
			}
		}
	}
	return done, but
}

// rolled is the ability of h's weapon that a roll is for.
func (h *Hero) rolled(r *Roll) *Ability {
	if r.Ability == "especial" {
		return &h.arm().Abilities[1]
	}
	return &h.arm().Abilities[0]
}

// reignite spends Brasa on the slots the player chose.
func (s *State) reignite(h *Hero, r *Roll, slots []int) error {
	seen := map[int]bool{}
	for _, i := range slots {
		if i < 0 || i >= len(r.Slots) || r.Slots[i].OK || seen[i] {
			return ruleErr("Só dá para reacender um slot que falhou.")
		}
		seen[i] = true
	}
	if len(slots) > h.Brasa {
		return ruleErr("%s não tem Brasa para isso.", h.name())
	}
	for _, i := range slots {
		r.Slots[i] = Slot{OK: true, Lit: true}
	}
	if n := len(slots); n > 0 {
		h.Brasa -= n
		r.Burned += n
		s.emit(Event{Type: EvReignite, Hero: h.ID, Amount: n, HP: h.Brasa, Slots: slices.Clone(r.Slots)})
	}
	return nil
}

// settleRoll is what every roll does once it is final: a failure left on the table is worth
// a spark, and a four-slot Perfect with no Brasa is remembered.
func (s *State) settleRoll(h *Hero, r *Roll) {
	if !r.perfect() {
		s.addSpark(h)
		return
	}
	s.Stats.Perfects++
	if len(r.Slots) >= 4 && r.Burned == 0 && !r.Sure && !slices.Contains(s.Stats.SureHand, h.Owner) {
		s.Stats.SureHand = append(s.Stats.SureHand, h.Owner)
	}
}
