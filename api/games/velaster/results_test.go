package velaster

import (
	"regexp"
	"slices"
	"testing"

	"github.com/nelsul/games-night/api/games"
)

func earned(o *games.Outcome, u, id string) bool { return slices.Contains(o.Earned[u], id) }

// ended plays the ending of a final chapter with these flags, as the epilogue job would.
func ended(t *testing.T, flags ...string) *State {
	t.Helper()
	s := at(t, "santuario")
	s.Flags = flags
	s.epilogo(nil)
	return s
}

func TestNoOutcomeBeforeTheEnd(t *testing.T) {
	if o := started(t).Outcome(); o != nil {
		t.Fatalf("outcome mid-campaign: %+v", o)
	}
}

func TestACampaignEndedByTheHostHasNoWinners(t *testing.T) {
	s := started(t)
	if err := Apply(s, "id-ana", Action{Type: "encerrar"}, true, rng()); err != nil {
		t.Fatal(err)
	}
	o := s.Outcome()
	if o == nil || o.Ranked || o.Summary != "Campanha encerrada no capítulo 1" || len(o.Results) != 2 {
		t.Fatalf("outcome: %+v", o)
	}
	for _, r := range o.Results {
		if r.Won || r.Place != 0 || len(o.Earned[r.UserID]) > 0 {
			t.Fatalf("%s won or earned something: %+v %v", r.UserID, r, o.Earned)
		}
	}
}

func TestThePartyWinsOrLosesTogether(t *testing.T) {
	s := ended(t, "coroa_destruida", "juramento_das_casas", "paz_selada")
	o := s.Outcome()
	if o.Ranked || o.Summary != "Final: "+s.Final || o.Summary != "Final: A Aliança das Três Casas · Reinos em paz" {
		t.Fatalf("outcome: %+v", o)
	}
	for i, r := range o.Results {
		if r.UserID != s.Jogadores[i] || !r.Won || r.Place != 0 {
			t.Fatalf("result %d: %+v", i, r)
		}
		for _, id := range []string{achAteOFim, achAlianca, achPaz, achDePe} {
			if !earned(o, r.UserID, id) {
				t.Errorf("%s did not earn %s: %v", r.UserID, id, o.Earned[r.UserID])
			}
		}
	}

	s = ended(t, "derrota", "paz_selada")
	o = s.Outcome()
	if o.Summary != "Final: A Noite sem Fim" {
		t.Fatalf("summary: %q", o.Summary)
	}
	for _, r := range o.Results {
		if r.Won || !earned(o, r.UserID, achNoite) || !earned(o, r.UserID, achAteOFim) ||
			earned(o, r.UserID, achPaz) || earned(o, r.UserID, achDePe) {
			t.Fatalf("after the endless night: %+v %v", r, o.Earned[r.UserID])
		}
	}
}

func TestSomeAchievementsAreEachPlayersOwn(t *testing.T) {
	s := ended(t, "coroa_selada")
	s.Fichas["id-ana"].Attrs["forca"] = MaxAtributo
	s.Afinidade["lys"] = map[string]int{s.alias("id-bia"): afinidadeMaxima}
	s.Fichas["id-bia"].Vigor = 0
	o := s.Outcome()
	if !earned(o, "id-ana", achLenda) || earned(o, "id-bia", achLenda) {
		t.Errorf("legend: %v", o.Earned)
	}
	if !earned(o, "id-bia", achAmizade) || earned(o, "id-ana", achAmizade) {
		t.Errorf("friendship: %v", o.Earned)
	}
	if earned(o, "id-ana", achDePe) {
		t.Errorf("nobody left behind although Lis fell: %v", o.Earned)
	}
}

// The ids are stored for everyone who earns them, and the endings they name must exist.
func TestTheAchievementsHoldTogether(t *testing.T) {
	kebab := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	seen := map[string]bool{}
	for _, a := range (&Game{}).Achievements() {
		if !kebab.MatchString(a.ID) || seen[a.ID] || a.Name == "" || a.Description == "" {
			t.Errorf("bad achievement %+v", a)
		}
		seen[a.ID] = true
	}
	if !slices.ContainsFunc(C.Epilogos, func(e Epilogo) bool { return e.Titulo == tituloAlianca }) ||
		!slices.ContainsFunc(C.Epilogos, func(e Epilogo) bool { return e.Titulo == tituloNoite && e.SemExtras }) ||
		!slices.ContainsFunc(C.Mundos, func(m Mundo) bool { return m.Sub == subReinosEmPaz }) {
		t.Fatal("an achievement names an ending the campaign doesn't have")
	}
}
