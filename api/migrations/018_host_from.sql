-- Who the host role goes back to. When a host's phone is gone for a while, somebody else in the
-- room hosts meanwhile (host.go): host_id is whoever hosts now, and host_from the host who is
-- away. NULL while the room's own host is the one hosting.
ALTER TABLE rooms ADD COLUMN host_from uuid REFERENCES users(id) ON DELETE SET NULL;
