-- Invite links: a link someone shares outside the site (WhatsApp, e-mail…) that brings
-- whoever opens it into a room or a Secret Santa group, even people who don't have an
-- account yet. Each person has one link per room or group, the same however often they
-- share it. A room link points at the room itself, not its code: codes are reused once a
-- room closes.
CREATE TABLE invite_links (
    token            text PRIMARY KEY CHECK (token ~ '^[a-hjkmnp-z2-9]{12}$'),
    inviter_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    room_id          uuid REFERENCES rooms(id) ON DELETE CASCADE,
    secret_santa_id  uuid REFERENCES secret_santas(id) ON DELETE CASCADE,
    created_at       timestamptz NOT NULL DEFAULT now(),
    CHECK ((room_id IS NULL) <> (secret_santa_id IS NULL))
);
CREATE UNIQUE INDEX invite_links_room_idx ON invite_links(room_id, inviter_id) WHERE room_id IS NOT NULL;
CREATE UNIQUE INDEX invite_links_santa_idx ON invite_links(secret_santa_id, inviter_id) WHERE secret_santa_id IS NOT NULL;

-- People the organizer took out of a Secret Santa group. A link doesn't bring them back (it
-- could be one shared long before); only a new invite from a member does.
CREATE TABLE secret_santa_removals (
    secret_santa_id  uuid NOT NULL REFERENCES secret_santas(id) ON DELETE CASCADE,
    user_id          uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    removed_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (secret_santa_id, user_id)
);
