-- Match history, rankings and achievements (history.go, achievements.go). A match is written
-- when it starts, with who sat down (room membership is gone once people leave), and completed
-- when it ends, with each player's result as the game tells it (games.Resulter). Bots stay in
-- as opponents but are never ranked and never earn achievements. History starts here: games
-- keep their past matches in their own schemas, which the hub can't read.
CREATE TABLE matches (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id     uuid REFERENCES rooms(id) ON DELETE SET NULL,
    room_code   text NOT NULL,
    game        text NOT NULL,
    host_id     uuid REFERENCES users(id) ON DELETE SET NULL,
    status      text NOT NULL DEFAULT 'playing' CHECK (status IN ('playing', 'finished', 'stopped')),
    ranked      boolean NOT NULL DEFAULT false,  -- had winners and losers: counts for the ranking
    summary     text NOT NULL DEFAULT '',        -- the game's public one-liner, pt-BR
    started_at  timestamptz NOT NULL DEFAULT now(),
    ended_at    timestamptz
);
-- A room plays one match at a time.
CREATE UNIQUE INDEX matches_open_room_idx ON matches(room_id) WHERE status = 'playing';
CREATE INDEX matches_game_idx ON matches(game, ended_at DESC) WHERE status = 'finished';

CREATE TABLE match_players (
    match_id  uuid NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    user_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    seat      int NOT NULL,
    is_bot    boolean NOT NULL DEFAULT false,
    place     int,                    -- 1 = winners; 0 = not placed (cooperative); NULL until it ends
    won       boolean,
    team      text NOT NULL DEFAULT '',
    score     bigint,
    PRIMARY KEY (match_id, user_id)
);
CREATE INDEX match_players_user_idx ON match_players(user_id, match_id);

-- Who has which achievement: "geral/<id>" (any game), "<game>/<id>" (the hub's first match,
-- first win and veteran for every game, and each game's own, games.Achiever). seen_at stays
-- NULL until the person has been told.
CREATE TABLE achievements (
    user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key          text NOT NULL CHECK (char_length(key) BETWEEN 3 AND 100),
    match_id     uuid REFERENCES matches(id) ON DELETE SET NULL,
    unlocked_at  timestamptz NOT NULL DEFAULT now(),
    seen_at      timestamptz,
    PRIMARY KEY (user_id, key)
);
CREATE INDEX achievements_unseen_idx ON achievements(user_id) WHERE seen_at IS NULL;
