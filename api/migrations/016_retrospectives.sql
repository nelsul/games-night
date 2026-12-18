-- Retrospectives (retrospectivas): friends hand out awards to each other. Someone opens a
-- retrospective and brings friends in; while it is open anyone adds awards ("who sleeps the
-- most"). The host closes it and everyone votes, in each award, for one of the members. Then
-- the host reveals the winners, one award at a time, in the order they choose.
CREATE TABLE retros (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name            text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    host_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    -- open: people join and add awards. voting: closed by the host, everyone votes.
    -- reveal: the votes are in and the host shows the winners (over once every award is shown).
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'voting', 'reveal')),
    -- The award on stage during the reveal (retro_awards, below): first in suspense, then,
    -- once its revealed_at is set, with its winner. NULL between awards.
    stage_award_id  uuid,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE retro_members (
    retro_id   uuid NOT NULL REFERENCES retros(id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    joined_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (retro_id, user_id)
);
CREATE INDEX retro_members_user_idx ON retro_members(user_id);

CREATE TABLE retro_awards (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    retro_id     uuid NOT NULL REFERENCES retros(id) ON DELETE CASCADE,
    title        text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 60),
    created_by   uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    revealed_at  timestamptz, -- NULL until the host reveals its winner: until then its votes stay on the server
    UNIQUE (retro_id, id)
);
CREATE INDEX retro_awards_retro_idx ON retro_awards(retro_id, created_at);
-- The same award isn't handed out twice in a retrospective.
CREATE UNIQUE INDEX retro_awards_title_idx ON retro_awards(retro_id, lower(title));

ALTER TABLE retros ADD CONSTRAINT retros_stage_award_fkey
    FOREIGN KEY (stage_award_id) REFERENCES retro_awards(id) ON DELETE SET NULL;

-- One vote per member per award, for a member of the same retrospective (themselves included).
-- Who voted for whom is secret: a vote is only ever read for its own voter, and counted, per
-- nominee, once its award is revealed.
CREATE TABLE retro_votes (
    retro_id    uuid NOT NULL,
    award_id    uuid NOT NULL,
    voter_id    uuid NOT NULL,
    nominee_id  uuid NOT NULL,
    voted_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (award_id, voter_id),
    FOREIGN KEY (retro_id, award_id) REFERENCES retro_awards(retro_id, id) ON DELETE CASCADE,
    FOREIGN KEY (retro_id, voter_id) REFERENCES retro_members(retro_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (retro_id, nominee_id) REFERENCES retro_members(retro_id, user_id) ON DELETE CASCADE
);
CREATE INDEX retro_votes_voter_idx ON retro_votes(retro_id, voter_id);
CREATE INDEX retro_votes_nominee_idx ON retro_votes(retro_id, nominee_id);

-- A member asking a friend to join their retrospective. Joining accepts it.
CREATE TABLE retro_invites (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    retro_id    uuid NOT NULL REFERENCES retros(id) ON DELETE CASCADE,
    from_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status      text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'declined')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (from_id <> to_id)
);
CREATE UNIQUE INDEX retro_invites_pending_idx ON retro_invites(retro_id, to_id) WHERE status = 'pending';
CREATE INDEX retro_invites_to_idx ON retro_invites(to_id, status);

-- People the host took out of a retrospective. A link doesn't bring them back (it could be one
-- shared long before); only a new invite from a member does.
CREATE TABLE retro_removals (
    retro_id    uuid NOT NULL REFERENCES retros(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    removed_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (retro_id, user_id)
);

-- Invite links bring people into a retrospective too: one link per member per retrospective.
ALTER TABLE invite_links ADD COLUMN retro_id uuid REFERENCES retros(id) ON DELETE CASCADE;
ALTER TABLE invite_links DROP CONSTRAINT invite_links_check;
ALTER TABLE invite_links ADD CONSTRAINT invite_links_check CHECK (num_nonnulls(room_id, secret_santa_id, retro_id) = 1);
CREATE UNIQUE INDEX invite_links_retro_idx ON invite_links(retro_id, inviter_id) WHERE retro_id IS NOT NULL;
