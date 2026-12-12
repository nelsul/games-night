-- The phone apps (mobile/): where and what to push. A phone's push token (APNs on iOS, FCM
-- on Android) belongs to whoever signed in on it last. An iPhone may also give a start token,
-- so a match that begins puts its Live Activity on the lock screen with the app closed. A
-- Live Activity has a token of its own, so the server can keep a match on the lock screen up
-- to date while the app sleeps: one per phone, so a person may have several in a room.
CREATE TABLE devices (
    token       text PRIMARY KEY CHECK (char_length(token) BETWEEN 8 AND 400),
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform    text NOT NULL CHECK (platform IN ('ios', 'android')),
    app         text NOT NULL CHECK (char_length(app) BETWEEN 3 AND 120), -- the bundle id: APNs's topic
    sandbox     boolean NOT NULL DEFAULT false,                           -- APNs's development host (debug builds)
    live_start  text CHECK (char_length(live_start) BETWEEN 8 AND 400),     -- iOS: starts a Live Activity by push
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX devices_user_idx ON devices(user_id);

CREATE TABLE live_activities (
    room_id     uuid NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token       text NOT NULL CHECK (char_length(token) BETWEEN 8 AND 400),
    sandbox     boolean NOT NULL DEFAULT false,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (token)
);
CREATE INDEX live_activities_room_user_idx ON live_activities(room_id, user_id);

-- A Live Activity the server started (devices.live_start) reports its own token with the key
-- it came with: iOS may wake the app for that in the background, with no session. A key is
-- good while its match runs.
CREATE TABLE live_starts (
    key         text PRIMARY KEY,
    room_id     uuid NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sandbox     boolean NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX live_starts_room_idx ON live_starts(room_id);

-- Pushes waiting to go out. Requests only add rows; one loop sends them (notify.go), so a
-- slow push service never holds a request up and a restart loses nothing. Sent rows go away.
CREATE TABLE push_queue (
    id          bigserial PRIMARY KEY,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    -- Match pushes name their room: they are dropped if the person has it open by then.
    room_id     uuid REFERENCES rooms(id) ON DELETE CASCADE,
    title       text NOT NULL,
    body        text NOT NULL,
    path        text NOT NULL,              -- the page a tap opens, like /sala/WJT2
    thread      text NOT NULL DEFAULT '',   -- groups a room's or a group's notifications
    collapse    text NOT NULL DEFAULT '',   -- a newer push with the same one replaces it
    channel     text NOT NULL,              -- the Android notification channel
    live        boolean NOT NULL DEFAULT false, -- a match starting: iPhones that can get its Live Activity get that
    send_after  timestamptz NOT NULL,
    expires_at  timestamptz NOT NULL        -- dropped after this, here and at Apple and Google
);
CREATE INDEX push_queue_due_idx ON push_queue(send_after);

-- Whom each match waits on, as the hub last saw it (games.Glancer), so "sua vez" goes out at
-- most once per turn, restarts included.
CREATE TABLE push_turns (
    room_id    uuid NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text       text NOT NULL,   -- the game's push text
    since      timestamptz NOT NULL,
    pushed_at  timestamptz,     -- NULL until it went out
    PRIMARY KEY (room_id, user_id)
);
