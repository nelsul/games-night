package main

import (
	"context"
	"net/http"
)

// PublicUser is what other people see about someone.
type PublicUser struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Handle    string `json:"handle"`
	AvatarURL string `json:"avatar_url"`
}

type Me struct {
	PublicUser
	Email         string `json:"email"`
	Onboarded     bool   `json:"onboarded"`
	PhotosEnabled bool   `json:"photos_enabled"`
	IsAdmin       bool   `json:"is_admin"`
}

// publicUser builds the JSON for a person from scanned columns. Name, @ and photo are the
// local copy of the person's account (see linkUser).
func (a *App) publicUser(_ context.Context, id, name string, handle, avatar *string) PublicUser {
	return PublicUser{ID: id, Name: name, Handle: deref(handle), AvatarURL: deref(avatar)}
}

func (a *App) loadMe(ctx context.Context, id string) (Me, error) {
	var m Me
	var name string
	var handle, avatar *string
	err := a.db.QueryRow(ctx, `SELECT id, email, name, handle, avatar_url, is_admin FROM users WHERE id = $1`, id).
		Scan(&m.ID, &m.Email, &name, &handle, &avatar, &m.IsAdmin)
	if err != nil {
		return m, err
	}
	m.PublicUser = a.publicUser(ctx, m.ID, name, handle, avatar)
	m.Onboarded = m.Name != "" && m.Handle != ""
	m.PhotosEnabled = true // photos live at the account service
	return m, nil
}

func (a *App) handleMe(w http.ResponseWriter, r *http.Request) {
	me, err := a.loadMe(r.Context(), currentUser(r.Context()))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, me)
}

type UserWithRelation struct {
	PublicUser
	Relation string `json:"relation"` // self, friend or none (requests live at the account service)
}

// handleGetUser is someone's card: who they are and how they relate to you (for the
// player card in a room). Only what everyone may see; bots have no friendship.
func (a *App) handleGetUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	var name string
	var handle, avatar *string
	var isBot bool
	err := a.db.QueryRow(ctx, `SELECT name, handle, avatar_url, is_bot FROM users WHERE id = $1`, id).Scan(&name, &handle, &avatar, &isBot)
	if isNoRows(err) {
		writeError(w, 404, "Não encontramos essa pessoa.")
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	out := struct {
		UserWithRelation
		IsBot bool `json:"is_bot"`
	}{UserWithRelation: UserWithRelation{PublicUser: a.publicUser(ctx, id, name, handle, avatar), Relation: "none"}, IsBot: isBot}
	switch me := currentUser(ctx); {
	case isBot:
	case id == me:
		out.Relation = "self"
	default:
		friends, err := a.areFriends(ctx, me, id)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		if friends {
			out.Relation = "friend"
		}
	}
	writeJSON(w, 200, out)
}
