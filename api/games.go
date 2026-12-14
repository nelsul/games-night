package main

import (
	"net/http"

	"github.com/nelsul/games-night/api/games"
	_ "github.com/nelsul/games-night/api/games/all" // registers every game
)

// Game is a catalog entry as the site sees it: the game's own Info, and whether bots can sit
// at its table (only a games.BotPlayer knows how to play them).
type Game struct {
	games.Info
	Bots bool `json:"bots"`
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
	out := []Game{}
	for _, e := range games.All() {
		out = append(out, gameOf(e))
	}
	writeJSON(w, 200, out)
}
