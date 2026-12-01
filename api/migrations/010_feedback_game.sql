-- Which game the feedback was sent from (the button inside a room), NULL when sent from
-- the feedback page. Game ids are checked by the API against the registered games.
ALTER TABLE feedback ADD COLUMN game text CHECK (game IS NULL OR char_length(game) BETWEEN 1 AND 40);
