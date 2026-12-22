-- Antes da Neve's own schema. It only points at the hub's rooms.

CREATE TABLE neve.matches (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id     uuid NOT NULL REFERENCES public.rooms(id) ON DELETE CASCADE,
    state       jsonb NOT NULL,          -- the engine's State: the whole journey
    version     int NOT NULL DEFAULT 0,  -- number of actions applied
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    closed_at   timestamptz
);
-- One open match per room at a time.
CREATE UNIQUE INDEX matches_current_idx ON neve.matches(room_id) WHERE closed_at IS NULL;
