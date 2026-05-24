-- Rename team strength columns to attack_power / defense_power (1-100 scale).

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'teams'
          AND column_name = 'attack'
    ) THEN
        ALTER TABLE teams RENAME COLUMN attack TO attack_power;
        ALTER TABLE teams RENAME COLUMN defense TO defense_power;

        UPDATE teams
        SET
            attack_power = LEAST(100, GREATEST(1, ROUND(attack_power * 50 + 25))),
            defense_power = LEAST(100, GREATEST(1, ROUND(defense_power * 50 + 25)));
    END IF;
END $$;

ALTER TABLE teams
    DROP CONSTRAINT IF EXISTS teams_attack_power_check;

ALTER TABLE teams
    DROP CONSTRAINT IF EXISTS teams_defense_power_check;

ALTER TABLE teams
    ADD CONSTRAINT teams_attack_power_check CHECK (attack_power BETWEEN 1 AND 100),
    ADD CONSTRAINT teams_defense_power_check CHECK (defense_power BETWEEN 1 AND 100);

ALTER TABLE teams
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
