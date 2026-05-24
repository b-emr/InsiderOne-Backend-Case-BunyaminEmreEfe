-- Initial schema for 4-team league simulation (6 weeks, 2 matches per week).

CREATE TABLE teams (
    id            BIGSERIAL PRIMARY KEY,
    name          TEXT             NOT NULL UNIQUE,
    attack_power  DOUBLE PRECISION NOT NULL DEFAULT 50 CHECK (attack_power BETWEEN 1 AND 100),
    defense_power DOUBLE PRECISION NOT NULL DEFAULT 50 CHECK (defense_power BETWEEN 1 AND 100),
    created_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE TYPE match_status AS ENUM ('scheduled', 'played');

CREATE TABLE matches (
    id            BIGSERIAL PRIMARY KEY,
    week          INT         NOT NULL CHECK (week BETWEEN 1 AND 6),
    home_team_id  BIGINT      NOT NULL REFERENCES teams (id),
    away_team_id  BIGINT      NOT NULL REFERENCES teams (id),
    home_goals    INT,
    away_goals    INT,
    status        match_status NOT NULL DEFAULT 'scheduled',
    played_at     TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT matches_distinct_teams CHECK (home_team_id <> away_team_id),
    CONSTRAINT matches_goals_when_played CHECK (
        (status = 'scheduled' AND home_goals IS NULL AND away_goals IS NULL)
        OR (status = 'played' AND home_goals IS NOT NULL AND away_goals IS NOT NULL)
    )
);

CREATE UNIQUE INDEX matches_week_home_away_uq ON matches (week, home_team_id, away_team_id);

CREATE TABLE league_state (
    id               SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    current_week     INT         NOT NULL DEFAULT 0 CHECK (current_week BETWEEN 0 AND 6),
    completed_weeks  INT         NOT NULL DEFAULT 0 CHECK (completed_weeks BETWEEN 0 AND 6),
    is_complete      BOOLEAN     NOT NULL DEFAULT FALSE,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO league_state (id) VALUES (1);

-- Seed teams (strengths are placeholders; tune during simulation implementation).
INSERT INTO teams (name, attack_power, defense_power) VALUES
    ('Arsenal', 80, 73),
    ('Chelsea', 75, 75),
    ('Liverpool', 78, 75),
    ('Manchester City', 83, 70);
