package domain

import (
	"testing"
)

func TestGenerateSchedule_Invariants(t *testing.T) {
	teams := []Team{
		{ID: 10, Name: "Arsenal"},
		{ID: 20, Name: "Chelsea"},
		{ID: 30, Name: "Liverpool"},
		{ID: 40, Name: "Manchester City"},
	}

	fixtures, err := GenerateSchedule(teams, 42)
	if err != nil {
		t.Fatalf("GenerateSchedule: %v", err)
	}
	if err := ValidateSchedule(fixtures); err != nil {
		t.Fatalf("ValidateSchedule: %v", err)
	}
}

func TestGenerateSchedule_DeterministicWithSeed(t *testing.T) {
	teams := []Team{
		{ID: 1, Name: "A"},
		{ID: 2, Name: "B"},
		{ID: 3, Name: "C"},
		{ID: 4, Name: "D"},
	}

	a, err := GenerateSchedule(teams, 99)
	if err != nil {
		t.Fatalf("first GenerateSchedule: %v", err)
	}
	b, err := GenerateSchedule(teams, 99)
	if err != nil {
		t.Fatalf("second GenerateSchedule: %v", err)
	}
	if len(a) != len(b) {
		t.Fatalf("length mismatch: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("fixture %d differs: %+v vs %+v", i, a[i], b[i])
		}
	}
}

func TestGenerateSchedule_WeekCounts(t *testing.T) {
	teams := []Team{
		{ID: 1, Name: "A"},
		{ID: 2, Name: "B"},
		{ID: 3, Name: "C"},
		{ID: 4, Name: "D"},
	}

	fixtures, err := GenerateSchedule(teams, 7)
	if err != nil {
		t.Fatalf("GenerateSchedule: %v", err)
	}

	byWeek := make(map[int]int)
	for _, fx := range fixtures {
		byWeek[fx.Week]++
	}
	if len(byWeek) != TotalWeeks {
		t.Fatalf("expected %d weeks, got %d", TotalWeeks, len(byWeek))
	}
	for week := 1; week <= TotalWeeks; week++ {
		if byWeek[week] != MatchesPerWeek {
			t.Fatalf("week %d: want %d matches, got %d", week, MatchesPerWeek, byWeek[week])
		}
	}
}

func TestGenerateSchedule_RejectsWrongTeamCount(t *testing.T) {
	_, err := GenerateSchedule([]Team{{ID: 1}}, 1)
	if err == nil {
		t.Fatal("expected error for wrong team count")
	}
}
