-- When each person last used the site: any request with their session, written at most every
-- few minutes (stats.go). Only counted, for the admins' statistics page ("how many people used
-- it in the last 24 hours, 7 days, 30 days"); never shown next to anyone's name.
ALTER TABLE users ADD COLUMN last_seen_at timestamptz;

-- A starting point from what is already known: the last time each person signed up, sat in a
-- room, started a match, wrote in a chat or joined a Secret Santa group or a retrospective.
UPDATE users u SET last_seen_at = greatest(
    u.created_at,
    (SELECT max(p.joined_at) FROM room_players p WHERE p.user_id = u.id),
    (SELECT max(m.started_at) FROM match_players mp JOIN matches m ON m.id = mp.match_id WHERE mp.user_id = u.id),
    (SELECT max(x.created_at) FROM room_messages x WHERE x.user_id = u.id),
    (SELECT max(s.joined_at) FROM secret_santa_members s WHERE s.user_id = u.id),
    (SELECT max(r.joined_at) FROM retro_members r WHERE r.user_id = u.id)
) WHERE NOT u.is_bot;

CREATE INDEX users_last_seen_idx ON users(last_seen_at) WHERE NOT is_bot;
