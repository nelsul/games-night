package pipas

import (
	"slices"
	"time"
)

// PlayerView is what everyone sees of a player: how many kites they hold, never which.
type PlayerView struct {
	ID     string `json:"id"`
	Tiles  int    `json:"tiles"`
	Flying bool   `json:"flying"`         // has taken off
	Hand   []Tile `json:"hand,omitempty"` // once the match is over, every hand opens
}

// SetView is a set in the sky, in reading order, with what each tile counts as.
type SetView struct {
	ID    int    `json:"id"`
	Kind  string `json:"kind"`
	Tiles []Tile `json:"tiles"`
	Faces []Face `json:"faces"`
}

// Me is what only this player sees.
type Me struct {
	Hand []Tile `json:"hand"`
	// Can lists what this player may do right now: "play", "draw" or "pass".
	Can []string `json:"can"`
	// HasPlay says whether there is something to play, for beginners; only on this
	// player's turn and with the tips on.
	HasPlay *bool `json:"has_play,omitempty"`
}

// View is what one player may see. The basket's order and other people's kites never
// leave the server (until the end, when every hand opens).
type View struct {
	ID         string       `json:"id"` // of the match: a phone that slept may wake up in the next one
	Phase      string       `json:"phase"`
	Players    []PlayerView `json:"players"`
	Turn       string       `json:"turn"`
	TurnNo     int          `json:"turn_no"`
	Deadline   *time.Time   `json:"deadline,omitempty"`
	Clock      int          `json:"clock"` // seconds this turn was given
	Sky        []SetView    `json:"sky"`
	Varal      []Tile       `json:"varal"`
	Basket     int          `json:"basket"`
	Gone       int          `json:"gone"` // how many flew away
	Day        float64      `json:"day"`  // 0 at dawn, 1 at night: how far the match has come
	Events     []Event      `json:"events"`
	Options    Options      `json:"options"`
	ServerTime time.Time    `json:"server_time"`
	Me         Me           `json:"me"`
	Winner     string       `json:"winner,omitempty"`
	Standings  []Standing   `json:"standings,omitempty"`
}

func ViewFor(s *State, p string, now time.Time) View {
	over := s.Phase == PhaseOver
	v := View{
		Phase:      s.Phase,
		Turn:       s.Current(),
		TurnNo:     s.TurnNo,
		Clock:      s.Clock,
		Sky:        []SetView{},
		Varal:      nonNil(slices.Clone(s.Varal)),
		Basket:     len(s.Basket),
		Gone:       len(s.Gone),
		Day:        s.Day,
		Events:     nonNil(slices.Clone(s.Events)),
		Options:    s.Options,
		ServerTime: now,
		Winner:     s.Winner,
		Me:         Me{Hand: []Tile{}, Can: []string{}},
	}
	for _, id := range s.Players {
		pv := PlayerView{ID: id, Tiles: len(s.Hands[id]), Flying: s.Flying[id]}
		if over {
			pv.Hand = slices.Clone(s.Hands[id])
		}
		v.Players = append(v.Players, pv)
	}
	for _, set := range s.Sky {
		l, _ := Arrange(set.Tiles) // every set in the sky is valid
		v.Sky = append(v.Sky, SetView{ID: set.ID, Kind: l.Kind, Tiles: l.Tiles, Faces: l.Faces})
	}
	if over {
		v.Standings = s.Standings()
	} else if !s.Deadline.IsZero() {
		d := s.Deadline
		v.Deadline = &d
	}
	if !slices.Contains(s.Players, p) {
		return v // someone watching gets public information only
	}
	v.Me.Hand = nonNil(slices.Clone(s.Hands[p]))
	if !over && s.Current() == p {
		v.Me.Can = append(v.Me.Can, "play")
		if s.CanPass() {
			v.Me.Can = append(v.Me.Can, "pass")
		} else {
			v.Me.Can = append(v.Me.Can, "draw")
		}
		if s.Options.Tips {
			has := hasPlay(s, p)
			v.Me.HasPlay = &has
		}
	}
	return v
}

func nonNil[T any](xs []T) []T {
	if xs == nil {
		return []T{}
	}
	return xs
}
