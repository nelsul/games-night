-- Games an admin took off the table for a while (maintenance.go). A game listed here stays
-- in the catalog and its page stays open, but nobody can create a room for it or start a
-- match of it; matches already being played finish as usual. A game is back once its row
-- is gone. game is a game id (games.All()), not a reference: games aren't hub rows.
CREATE TABLE game_maintenance (
    game    text PRIMARY KEY,
    note    text NOT NULL DEFAULT '' CHECK (char_length(note) <= 200), -- pt-BR, shown to players
    since   timestamptz NOT NULL DEFAULT now(),
    set_by  uuid REFERENCES users(id) ON DELETE SET NULL
);
