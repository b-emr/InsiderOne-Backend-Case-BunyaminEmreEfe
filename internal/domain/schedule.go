package domain

import (
	"fmt"
	"math/rand"
	"sort"
)

// ScheduledFixture is a generated home/away pairing for one week.
type ScheduledFixture struct {
	Week         int
	HomeTeamID   int64
	AwayTeamID   int64
	HomeTeamIdx  int
	AwayTeamIdx  int
}

type pairKey struct {
	a, b int
}

func pairOf(i, j int) pairKey {
	if i > j {
		i, j = j, i
	}
	return pairKey{a: i, b: j}
}

// perfectMatchings lists the three ways to split four team indices into two matches.
var perfectMatchings = [][][2]int{
	{{0, 1}, {2, 3}},
	{{0, 2}, {1, 3}},
	{{0, 3}, {1, 2}},
}

// GenerateSchedule builds a 6-week double round-robin (12 matches) for exactly four teams.
// Week 1 uses a random valid pairing from seed; later weeks avoid consecutive rematches.
func GenerateSchedule(teams []Team, seed int64) ([]ScheduledFixture, error) {
	if len(teams) != TeamCount {
		return nil, fmt.Errorf("schedule: need %d teams, got %d", TeamCount, len(teams))
	}

	sorted := append([]Team(nil), teams...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].ID == sorted[j].ID {
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].ID < sorted[j].ID
	})

	teamIDs := make([]int64, TeamCount)
	for i, t := range sorted {
		teamIDs[i] = t.ID
	}

	rng := rand.New(rand.NewSource(seed))
	order := []int{0, 1, 2}
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	for try := 0; try < len(perfectMatchings); try++ {
		w1 := perfectMatchings[order[try%len(order)]]
		weeks := make([][][2]int, TotalWeeks)
		weeks[0] = w1

		counts := make(map[pairKey]int)
		for _, p := range w1 {
			counts[pairOf(p[0], p[1])]++
		}

		prev := pairsInWeek(w1)
		if fillScheduleWeeks(2, weeks, counts, prev, rng) {
			return fixturesFromWeeks(weeks, teamIDs, rng), nil
		}
	}

	return nil, fmt.Errorf("schedule: could not build valid %d-week fixture list", TotalWeeks)
}

func fillScheduleWeeks(
	week int,
	weeks [][][2]int,
	counts map[pairKey]int,
	prev map[pairKey]bool,
	rng *rand.Rand,
) bool {
	if week > TotalWeeks {
		return scheduleComplete(counts)
	}

	order := []int{0, 1, 2}
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	for _, idx := range order {
		matching := perfectMatchings[idx]
		if !weekMatchingValid(matching, counts, prev) {
			continue
		}

		weeks[week-1] = matching
		nextCounts := copyCounts(counts)
		for _, p := range matching {
			key := pairOf(p[0], p[1])
			nextCounts[key]++
		}

		if fillScheduleWeeks(week+1, weeks, nextCounts, pairsInWeek(matching), rng) {
			return true
		}
	}
	return false
}

func weekMatchingValid(matching [][2]int, counts map[pairKey]int, prev map[pairKey]bool) bool {
	for _, p := range matching {
		key := pairOf(p[0], p[1])
		if prev[key] {
			return false
		}
		if counts[key] >= 2 {
			return false
		}
	}
	return true
}

func scheduleComplete(counts map[pairKey]int) bool {
	for i := 0; i < TeamCount; i++ {
		for j := i + 1; j < TeamCount; j++ {
			if counts[pairOf(i, j)] != 2 {
				return false
			}
		}
	}
	return true
}

func pairsInWeek(matching [][2]int) map[pairKey]bool {
	prev := make(map[pairKey]bool, len(matching))
	for _, p := range matching {
		prev[pairOf(p[0], p[1])] = true
	}
	return prev
}

func copyCounts(in map[pairKey]int) map[pairKey]int {
	out := make(map[pairKey]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func fixturesFromWeeks(weeks [][][2]int, teamIDs []int64, rng *rand.Rand) []ScheduledFixture {
	var out []ScheduledFixture
	for w, matching := range weeks {
		for _, p := range matching {
			homeIdx, awayIdx := p[0], p[1]
			if rng.Intn(2) == 1 {
				homeIdx, awayIdx = awayIdx, homeIdx
			}
			out = append(out, ScheduledFixture{
				Week:        w + 1,
				HomeTeamID:  teamIDs[homeIdx],
				AwayTeamID:  teamIDs[awayIdx],
				HomeTeamIdx: homeIdx,
				AwayTeamIdx: awayIdx,
			})
		}
	}
	return out
}

// ValidateSchedule checks league schedule invariants for tests and seeding.
func ValidateSchedule(fixtures []ScheduledFixture) error {
	if len(fixtures) != TotalMatches {
		return fmt.Errorf("schedule: want %d matches, got %d", TotalMatches, len(fixtures))
	}

	pairCounts := make(map[pairKey]int)
	teamsPerWeek := make(map[int]map[int]int)

	for _, fx := range fixtures {
		if fx.Week < 1 || fx.Week > TotalWeeks {
			return fmt.Errorf("schedule: invalid week %d", fx.Week)
		}
		if fx.HomeTeamIdx == fx.AwayTeamIdx {
			return fmt.Errorf("schedule: team cannot play itself in week %d", fx.Week)
		}
		key := pairOf(fx.HomeTeamIdx, fx.AwayTeamIdx)
		pairCounts[key]++
		if pairCounts[key] > 2 {
			return fmt.Errorf("schedule: pair %v played more than twice", key)
		}

		if teamsPerWeek[fx.Week] == nil {
			teamsPerWeek[fx.Week] = make(map[int]int)
		}
		teamsPerWeek[fx.Week][fx.HomeTeamIdx]++
		teamsPerWeek[fx.Week][fx.AwayTeamIdx]++
	}

	for week := 1; week <= TotalWeeks; week++ {
		usage := teamsPerWeek[week]
		if len(usage) != TeamCount {
			return fmt.Errorf("schedule: week %d does not include all teams", week)
		}
		matches := 0
		for _, n := range usage {
			if n != 1 {
				return fmt.Errorf("schedule: week %d team played %d times", week, n)
			}
			matches += n
		}
		if matches/2 != MatchesPerWeek {
			return fmt.Errorf("schedule: week %d has %d matches, want %d", week, matches/2, MatchesPerWeek)
		}
	}

	for i := 0; i < TeamCount; i++ {
		for j := i + 1; j < TeamCount; j++ {
			if pairCounts[pairOf(i, j)] != 2 {
				return fmt.Errorf("schedule: pair (%d,%d) played %d times", i, j, pairCounts[pairOf(i, j)])
			}
		}
	}

	var prevPairs map[pairKey]bool
	for week := 1; week <= TotalWeeks; week++ {
		weekPairs := make(map[pairKey]bool)
		for _, fx := range fixtures {
			if fx.Week != week {
				continue
			}
			key := pairOf(fx.HomeTeamIdx, fx.AwayTeamIdx)
			if prevPairs != nil && prevPairs[key] {
				return fmt.Errorf("schedule: pair %v plays in consecutive weeks %d and %d", key, week-1, week)
			}
			weekPairs[key] = true
		}
		prevPairs = weekPairs
	}

	return nil
}

// ValidateStoredFixtures checks persisted matches against 6-week league rules.
func ValidateStoredFixtures(teams []Team, matches []Match) error {
	if len(teams) != TeamCount {
		return fmt.Errorf("fixtures: need %d teams, got %d", TeamCount, len(teams))
	}
	if len(matches) != TotalMatches {
		return fmt.Errorf("fixtures: want %d matches, got %d", TotalMatches, len(matches))
	}

	sorted := append([]Team(nil), teams...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].ID == sorted[j].ID {
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].ID < sorted[j].ID
	})

	teamIdx := make(map[int64]int, TeamCount)
	for i, t := range sorted {
		teamIdx[t.ID] = i
	}

	pairCounts := make(map[pairKey]int)
	weekCounts := make(map[int]int)
	teamsPerWeek := make(map[int]map[int]int)

	for _, m := range matches {
		if m.Week < 1 || m.Week > TotalWeeks {
			return fmt.Errorf("fixtures: invalid week %d", m.Week)
		}
		homeIdx, ok := teamIdx[m.HomeTeamID]
		if !ok {
			return fmt.Errorf("fixtures: unknown home team %d", m.HomeTeamID)
		}
		awayIdx, ok := teamIdx[m.AwayTeamID]
		if !ok {
			return fmt.Errorf("fixtures: unknown away team %d", m.AwayTeamID)
		}
		if homeIdx == awayIdx {
			return fmt.Errorf("fixtures: team cannot play itself in week %d", m.Week)
		}

		weekCounts[m.Week]++
		key := pairOf(homeIdx, awayIdx)
		pairCounts[key]++
		if pairCounts[key] > 2 {
			return fmt.Errorf("fixtures: pair %v played more than twice", key)
		}

		if teamsPerWeek[m.Week] == nil {
			teamsPerWeek[m.Week] = make(map[int]int)
		}
		teamsPerWeek[m.Week][homeIdx]++
		teamsPerWeek[m.Week][awayIdx]++
	}

	for week := 1; week <= TotalWeeks; week++ {
		if weekCounts[week] != MatchesPerWeek {
			return fmt.Errorf("fixtures: week %d has %d matches, want %d", week, weekCounts[week], MatchesPerWeek)
		}
		usage := teamsPerWeek[week]
		if len(usage) != TeamCount {
			return fmt.Errorf("fixtures: week %d does not include all teams", week)
		}
		for _, n := range usage {
			if n != 1 {
				return fmt.Errorf("fixtures: week %d team played %d times", week, n)
			}
		}
	}

	for i := 0; i < TeamCount; i++ {
		for j := i + 1; j < TeamCount; j++ {
			if pairCounts[pairOf(i, j)] != 2 {
				return fmt.Errorf("fixtures: pair (%d,%d) played %d times", i, j, pairCounts[pairOf(i, j)])
			}
		}
	}

	return nil
}
