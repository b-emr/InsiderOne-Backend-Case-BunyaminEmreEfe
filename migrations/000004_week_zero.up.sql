-- Allow week 0 as the initial league state before any fixtures are played.

ALTER TABLE league_state
    DROP CONSTRAINT IF EXISTS league_state_current_week_check;

ALTER TABLE league_state
    ADD CONSTRAINT league_state_current_week_check CHECK (current_week BETWEEN 0 AND 6);

ALTER TABLE league_state
    ALTER COLUMN current_week SET DEFAULT 0;

UPDATE league_state
SET current_week = 0
WHERE completed_weeks = 0 AND NOT is_complete;
