ALTER TABLE league_state
    DROP CONSTRAINT IF EXISTS league_state_current_week_check;

ALTER TABLE league_state
    ADD CONSTRAINT league_state_current_week_check CHECK (current_week BETWEEN 1 AND 7);

ALTER TABLE league_state
    ALTER COLUMN current_week SET DEFAULT 1;

UPDATE league_state
SET current_week = 1
WHERE current_week = 0;
