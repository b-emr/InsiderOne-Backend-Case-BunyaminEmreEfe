-- Initial schema draft for 4-team league simulation (4 weeks, 3 matches per week).

CREATE TABLE teams (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT        NOT NULL UNIQUE,
    attack      DOUBLE PRECISION NOT NULL DEFAULT 1.0,
    defense     DOUBLE PRECISION NOT NULL DEFAULT 1.0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TYPE match_status AS ENUM ('scheduled', 'played');

CREATE TABLE matches (
    id            BIGSERIAL PRIMARY KEY,
    week          INT         NOT NULL CHECK (week BETWEEN 1 AND 4),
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
    current_week     INT         NOT NULL DEFAULT 1 CHECK (current_week BETWEEN 1 AND 5),
    completed_weeks  INT         NOT NULL DEFAULT 0 CHECK (completed_weeks BETWEEN 0 AND 4),
    is_complete      BOOLEAN     NOT NULL DEFAULT FALSE,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO league_state (id) VALUES (1);

-- Seed teams (strengths are placeholders; tune during simulation implementation).
INSERT INTO teams (name, attack, defense) VALUES
    ('Arsenal', 1.10, 0.95),
    ('Chelsea', 1.00, 1.00),
    ('Liverpool', 1.05, 1.00),
    ('Manchester City', 1.15, 0.90);
