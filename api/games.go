package main

import (
	"net/http"

	"github.com/nelsul/games-night/api/games"
	_ "github.com/nelsul/games-night/api/games/all" // registers every game
)

// Game is a catalog entry as the site sees it: the game's own Info, whether bots can sit
// at its table (only a games.BotPlayer knows how to play them) and, in the catalog and in a
// room's view, whether it is in maintenance (maintenance.go). Elsewhere maintenance is
// left out.
type Game struct {
	games.Info
	Bots        bool         `json:"bots"`
	Maintenance *Maintenance `json:"maintenance,omitempty"`
}

func gameOf(e games.Engine) Game {
	_, bots := e.(games.BotPlayer)
	return Game{Info: e.Info(), Bots: bots}
}

func findEngine(id string) (games.Engine, bool) {
	for _, e := range games.All() {
		if e.Info().ID == id {
			return e, true
		}
	}
	return nil, false
}

func findGame(id string) (Game, bool) {
	e, ok := findEngine(id)
	if !ok {
		return Game{}, false
	}
	return gameOf(e), true
}

func (a *App) handleListGames(w http.ResponseWriter, r *http.Request) {
	maint, err := a.maintenanceByGame(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	out := []Game{}
	for _, e := range games.All() {
		g := gameOf(e)
		g.Maintenance = maint[g.ID]
		out = append(out, g)
	}
	writeJSON(w, 200, out)
}
