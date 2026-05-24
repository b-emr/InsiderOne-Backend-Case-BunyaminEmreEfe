# SQL schema and useful queries

## Connection

```bash
export DATABASE_URL="postgres://league:league@localhost:5433/league?sslmode=disable"
psql "$DATABASE_URL"
```

Apply migrations:

```bash
make migrate
# or manually:
psql "$DATABASE_URL" -f migrations/000001_init.up.sql
psql "$DATABASE_URL" -f migrations/000002_seed_fixtures.up.sql
```

## Schema overview

### `teams`

| Column | Type | Notes |
|--------|------|-------|
| `id` | BIGSERIAL | Primary key |
| `name` | TEXT | Unique team name |
| `attack_power` | DOUBLE PRECISION | Offensive strength (1–100) |
| `defense_power` | DOUBLE PRECISION | Defensive strength (1–100) |
| `created_at` | TIMESTAMPTZ | |

Seeded teams: Arsenal, Chelsea, Liverpool, Manchester City.

### `matches`

| Column | Type | Notes |
|--------|------|-------|
| `id` | BIGSERIAL | Primary key |
| `week` | INT | 1–4 |
| `home_team_id` | BIGINT | FK → `teams` |
| `away_team_id` | BIGINT | FK → `teams` |
| `home_goals` | INT | NULL when scheduled |
| `away_goals` | INT | NULL when scheduled |
| `status` | `match_status` | `scheduled` or `played` |
| `played_at` | TIMESTAMPTZ | Set when played |

12 fixtures seeded (double round-robin, 3 per week).

### `league_state`

Singleton row (`id = 1`):

| Column | Type | Notes |
|--------|------|-------|
| `current_week` | INT | 1–5 (5 when season complete) |
| `completed_weeks` | INT | 0–4 |
| `is_complete` | BOOLEAN | |
| `updated_at` | TIMESTAMPTZ | |

## Useful queries

### All teams with strengths

```sql
SELECT id, name, attack_power, defense_power
FROM teams
ORDER BY id;
```

### All matches with team names

```sql
SELECT
    m.id,
    m.week,
    ht.name AS home_team,
    at.name AS away_team,
    m.home_goals,
    m.away_goals,
    m.status
FROM matches m
JOIN teams ht ON ht.id = m.home_team_id
JOIN teams at ON at.id = m.away_team_id
ORDER BY m.week, m.id;
```

### Matches for a specific week

```sql
SELECT m.id, ht.name AS home, at.name AS away, m.home_goals, m.away_goals, m.status
FROM matches m
JOIN teams ht ON ht.id = m.home_team_id
JOIN teams at ON at.id = m.away_team_id
WHERE m.week = 1
ORDER BY m.id;
```

### Unplayed fixtures

```sql
SELECT m.id, m.week, ht.name AS home, at.name AS away
FROM matches m
JOIN teams ht ON ht.id = m.home_team_id
JOIN teams at ON at.id = m.away_team_id
WHERE m.status = 'scheduled'
ORDER BY m.week, m.id;
```

### League progress

```sql
SELECT current_week, completed_weeks, is_complete, updated_at
FROM league_state
WHERE id = 1;
```

### Standings (points and goal difference)

```sql
WITH results AS (
    SELECT
        t.id,
        t.name,
        SUM(CASE
            WHEN m.home_team_id = t.id AND m.home_goals > m.away_goals THEN 3
            WHEN m.away_team_id = t.id AND m.away_goals > m.home_goals THEN 3
            WHEN m.home_goals = m.away_goals THEN 1
            ELSE 0
        END) AS points,
        SUM(CASE WHEN m.home_team_id = t.id THEN m.home_goals ELSE m.away_goals END) AS gf,
        SUM(CASE WHEN m.home_team_id = t.id THEN m.away_goals ELSE m.home_goals END) AS ga
    FROM teams t
    LEFT JOIN matches m ON m.status = 'played'
        AND (m.home_team_id = t.id OR m.away_team_id = t.id)
    GROUP BY t.id, t.name
)
SELECT
    name,
    points,
    gf,
    ga,
    (gf - ga) AS goal_diff
FROM results
ORDER BY points DESC, goal_diff DESC, gf DESC, name;
```

### Reset match results (manual maintenance)

```sql
UPDATE matches
SET home_goals = NULL,
    away_goals = NULL,
    status = 'scheduled',
    played_at = NULL;

UPDATE league_state
SET current_week = 1,
    completed_weeks = 0,
    is_complete = FALSE,
    updated_at = NOW()
WHERE id = 1;
```

Full reset is available via `POST /api/v1/league/reset`.
