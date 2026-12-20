-- Fundo do Poço's own schema. It only points at the hub's rooms and users.

CREATE TABLE poco.matches (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id     uuid NOT NULL REFERENCES public.rooms(id) ON DELETE CASCADE,
    state       jsonb NOT NULL,          -- the engine's State: the whole run
    version     int NOT NULL DEFAULT 0,  -- number of actions applied
    score       int,                     -- the run's score; null while playing
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    closed_at   timestamptz
);
CREATE UNIQUE INDEX matches_current_idx ON poco.matches(room_id) WHERE closed_at IS NULL;
