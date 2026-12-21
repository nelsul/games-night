package folia

// MatchView is the run as its player sees it: what the app needs to lay out the next
// street. A run has one player and nothing hidden.
type MatchView struct {
	Seed    uint32 `json:"seed"`
	Streets int    `json:"streets"`
	Cleared int    `json:"cleared"`
	// Stage is the street to play next, 1...Streets.
	Stage    int            `json:"stage"`
	Score    int            `json:"score"`
	Upgrades map[string]int `json:"upgrades"`
	Phase    string         `json:"phase"`
	Won      bool           `json:"won"`
	// Best is the player's best finished run before this one; nil when there is none.
	Best *int `json:"best"`
}

// ViewOf is the run's view. best is filled in by the caller, who can ask the database.
func ViewOf(s *State, best *int) *MatchView {
	upgrades := map[string]int{}
	for kind, level := range s.Upgrades {
		upgrades[kind] = level
	}
	return &MatchView{
		Seed: s.Seed, Streets: Streets, Cleared: s.Cleared, Stage: min(s.Cleared+1, Streets),
		Score: s.Score, Upgrades: upgrades, Phase: s.Phase, Won: s.Won, Best: best,
	}
}
