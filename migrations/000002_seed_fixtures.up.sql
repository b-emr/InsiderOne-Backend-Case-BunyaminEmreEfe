-- Seed 12 scheduled fixtures (4 weeks x 3 matches, double round-robin).

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 1, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Arsenal' AND a.name = 'Chelsea';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 1, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Liverpool' AND a.name = 'Manchester City';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 1, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Arsenal' AND a.name = 'Liverpool';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 2, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Manchester City' AND a.name = 'Chelsea';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 2, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Arsenal' AND a.name = 'Manchester City';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 2, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Chelsea' AND a.name = 'Liverpool';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 3, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Liverpool' AND a.name = 'Arsenal';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 3, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Manchester City' AND a.name = 'Arsenal';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 3, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Manchester City' AND a.name = 'Liverpool';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 4, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Chelsea' AND a.name = 'Arsenal';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 4, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Manchester City' AND a.name = 'Chelsea';

INSERT INTO matches (week, home_team_id, away_team_id)
SELECT 4, h.id, a.id
FROM teams h, teams a
WHERE h.name = 'Liverpool' AND a.name = 'Chelsea';
