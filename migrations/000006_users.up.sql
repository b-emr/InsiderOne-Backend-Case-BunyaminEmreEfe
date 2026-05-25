-- Demo users for authentication (bcrypt hashes only; no plaintext passwords).

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL CHECK (role IN ('super_admin', 'team_admin')),
    team_id       BIGINT      REFERENCES teams (id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT users_role_team_check CHECK (
        (role = 'super_admin' AND team_id IS NULL)
        OR (role = 'team_admin' AND team_id IS NOT NULL)
    )
);

CREATE INDEX users_team_id_idx ON users (team_id);

-- Demo password for all seeded users (local testing only): user1234
-- bcrypt cost 10 — never store plaintext passwords in the database.
INSERT INTO users (email, password_hash, role, team_id)
VALUES
    (
        'superadmin@league.local',
        '$2a$10$iOEVSG0hXlBys.MUuga.UeQjwjsMUV8YQ7bp6d.A4LCLLdA3ukiIW',
        'super_admin',
        NULL
    ),
    (
        'arsenal.admin@league.local',
        '$2a$10$iOEVSG0hXlBys.MUuga.UeQjwjsMUV8YQ7bp6d.A4LCLLdA3ukiIW',
        'team_admin',
        (SELECT id FROM teams WHERE name = 'Arsenal')
    ),
    (
        'chelsea.admin@league.local',
        '$2a$10$iOEVSG0hXlBys.MUuga.UeQjwjsMUV8YQ7bp6d.A4LCLLdA3ukiIW',
        'team_admin',
        (SELECT id FROM teams WHERE name = 'Chelsea')
    ),
    (
        'liverpool.admin@league.local',
        '$2a$10$iOEVSG0hXlBys.MUuga.UeQjwjsMUV8YQ7bp6d.A4LCLLdA3ukiIW',
        'team_admin',
        (SELECT id FROM teams WHERE name = 'Liverpool')
    ),
    (
        'mancity.admin@league.local',
        '$2a$10$iOEVSG0hXlBys.MUuga.UeQjwjsMUV8YQ7bp6d.A4LCLLdA3ukiIW',
        'team_admin',
        (SELECT id FROM teams WHERE name = 'Manchester City')
    );
