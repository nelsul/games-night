-- Secret Santa (amigo oculto): a group of friends draws names to swap gifts on an exchange
-- date. Each member gives a gift to exactly one other member (giftee_id); only the giver ever
-- sees it. The photos and videos of the exchange live in an album of the Albums app.
CREATE TABLE secret_santas (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name          text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    exchange_on   date NOT NULL,
    budget        int CHECK (budget IS NULL OR budget BETWEEN 1 AND 100000), -- suggested value, whole reais
    note          text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),  -- the organizer's message: place, time…
    organizer_id  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    drawn_at      timestamptz,   -- NULL until the draw
    album_id      uuid,          -- the album at Albums, created by the first draw
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE secret_santa_members (
    secret_santa_id  uuid NOT NULL REFERENCES secret_santas(id) ON DELETE CASCADE,
    user_id          uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    wishlist         text NOT NULL DEFAULT '' CHECK (char_length(wishlist) <= 500),
    giftee_id        uuid REFERENCES users(id) ON DELETE SET NULL, -- whom this member gives to; secret
    album_joined     boolean NOT NULL DEFAULT false,               -- already a member of the album at Albums
    joined_at        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (secret_santa_id, user_id),
    CHECK (giftee_id IS NULL OR giftee_id <> user_id)
);
CREATE INDEX secret_santa_members_user_idx ON secret_santa_members(user_id);
-- Everyone gets exactly one gift: nobody is drawn twice in a group.
CREATE UNIQUE INDEX secret_santa_members_giftee_idx ON secret_santa_members(secret_santa_id, giftee_id) WHERE giftee_id IS NOT NULL;

-- A member asking a friend to join their group. Joining accepts it.
CREATE TABLE secret_santa_invites (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    secret_santa_id  uuid NOT NULL REFERENCES secret_santas(id) ON DELETE CASCADE,
    from_id          uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_id            uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status           text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'declined')),
    created_at       timestamptz NOT NULL DEFAULT now(),
    CHECK (from_id <> to_id)
);
CREATE UNIQUE INDEX secret_santa_invites_pending_idx ON secret_santa_invites(secret_santa_id, to_id) WHERE status = 'pending';
CREATE INDEX secret_santa_invites_to_idx ON secret_santa_invites(to_id, status);
