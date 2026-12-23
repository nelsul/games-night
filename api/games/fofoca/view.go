package fofoca

import "time"

// WindowView is a window as one player sees it. Owner is only set when the window is
// open, for the Fontes (they know the whole building), and for everyone once it's over.
type WindowView struct {
	Word   string `json:"word"`
	Owner  string `json:"owner,omitempty"`
	Open   bool   `json:"open"`
	OpenBy string `json:"open_by,omitempty"`
}

type TeamView struct {
	Players []string `json:"players"`
	Fonte   string   `json:"fonte"`
	Left    int      `json:"left"`  // neighbors still behind closed windows
	Total   int      `json:"total"` // windows the group has
}

// View is what one player may see of a match.
type View struct {
	Phase   string       `json:"phase"`
	Turn    int          `json:"turn"`
	Teams   []TeamView   `json:"teams"`
	Windows []WindowView `json:"windows"`
	Clue    *Clue        `json:"clue,omitempty"`
	Clues   []Clue       `json:"clues"`
	Events  []Event      `json:"events"`
	Winner  int          `json:"winner"`
	Reason  string       `json:"reason,omitempty"`
	// MyTeam is -1 for someone watching who isn't playing.
	MyTeam  int  `json:"my_team"`
	IsFonte bool `json:"is_fonte"`
	// Idle is how many seconds ago the last move was when this was sent: from SkipAfter on,
	// the host may skip the turn. A length, not a time of day, so phones with a wrong clock
	// count right.
	Idle int `json:"idle"`
}

func ViewFor(s *State, p string, idle time.Duration) View {
	knows := s.IsFonte(p) || s.Phase == PhaseOver
	v := View{
		Phase:   s.Phase,
		Turn:    s.Turn,
		Clue:    s.Clue,
		Clues:   append([]Clue{}, s.Clues...),
		Events:  append([]Event{}, s.Events...),
		Winner:  s.Winner,
		Reason:  s.Reason,
		MyTeam:  s.TeamOf(p),
		IsFonte: s.IsFonte(p),
		Idle:    max(0, int(idle.Seconds())),
	}
	for t, team := range s.Teams {
		total := 0
		for _, w := range s.Windows {
			if w.Owner == TeamOwner(t) {
				total++
			}
		}
		v.Teams = append(v.Teams, TeamView{Players: append([]string{}, team.Players...), Fonte: team.Fonte, Left: s.Left(t), Total: total})
	}
	for _, w := range s.Windows {
		wv := WindowView{Word: w.Word, Open: w.Open, OpenBy: w.OpenBy}
		if w.Open || knows {
			wv.Owner = w.Owner
		}
		v.Windows = append(v.Windows, wv)
	}
	return v
}
