ALTER TABLE league_state
    DROP CONSTRAINT IF EXISTS league_state_completed_weeks_check;

ALTER TABLE league_state
    ADD CONSTRAINT league_state_completed_weeks_check CHECK (completed_weeks BETWEEN 0 AND 4);

ALTER TABLE league_state
    DROP CONSTRAINT IF EXISTS league_state_current_week_check;

ALTER TABLE league_state
    ADD CONSTRAINT league_state_current_week_check CHECK (current_week BETWEEN 1 AND 5);

ALTER TABLE matches
    DROP CONSTRAINT IF EXISTS matches_week_check;

ALTER TABLE matches
    ADD CONSTRAINT matches_week_check CHECK (week BETWEEN 1 AND 4);
