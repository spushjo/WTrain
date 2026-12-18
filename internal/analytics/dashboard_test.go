package analytics

import (
	"slices"
	"testing"
)

// Rules of 03-analytics.md, "Insight cards", that the fixture does not reach.

// once is an exercise trained once, on day, with value.
func once(id string, day int, value int64) (Exercise, []Session) {
	return Exercise{ID: id, NameKey: id, DefaultSets: 5}, []Session{valued(day, int64(day), value)}
}

func trained(exercises map[string][]Session) History {
	h := History{Sessions: exercises}
	for id := range exercises {
		h.Exercises = append(h.Exercises, Exercise{ID: id, NameKey: id, DefaultSets: 5})
	}
	return h
}

func ofKind(cards []Insight, kind InsightKind) []Insight {
	var out []Insight
	for _, c := range cards {
		if c.Kind == kind {
			out = append(out, c)
		}
	}
	return out
}

func TestDashboardCards(t *testing.T) {
	t.Run("long_break_cards_longest_first_with_the_last_total", func(t *testing.T) {
		h := History{Sessions: map[string][]Session{}}
		for _, e := range []struct {
			id    string
			day   int
			value int64
		}{{"short", 19, 40}, {"fifteen", 5, 12}, {"twenty", 0, 30}} {
			ex, sessions := once(e.id, e.day, e.value)
			h.Exercises, h.Sessions[e.id] = append(h.Exercises, ex), sessions
		}
		cards := Dashboard(h, Date{}.AddDays(20)).Insights
		type card struct {
			id         string
			days       int
			last       int64
			priorities int
		}
		var got []card
		for _, c := range ofKind(cards, InsightLongBreak) {
			got = append(got, card{c.Ranked.Exercise.ID, c.Ranked.DaysSince, c.Ranked.Last.Value, c.Priority})
		}
		want := []card{{"twenty", 20, 30, 2}, {"fifteen", 15, 12, 2}}
		if !slices.Equal(got, want) || len(cards) != 2 {
			t.Errorf("with breaks of 20, 15 and 1 days the long-break cards are %+v of %d cards, want %+v: 14 days or more, longest first", got, len(cards), want)
		}
	})

	t.Run("at_most_five_cards_counting_the_next_session", func(t *testing.T) {
		sessions := map[string][]Session{}
		for i, id := range []string{"a", "b", "c", "d", "e", "f"} {
			_, sessions[id] = once(id, i, 10)
		}
		d := Dashboard(trained(sessions), Date{}.AddDays(30))
		var kept []string
		for _, c := range d.Insights {
			kept = append(kept, c.Ranked.Exercise.ID)
		}
		if !d.HasNext || !slices.Equal(kept, []string{"a", "b", "c", "d"}) {
			t.Errorf("six long breaks give a next session %v and cards %v, want the next session and the four longest breaks: five cards in all",
				d.HasNext, kept)
		}
	})

	t.Run("new_pr_within_14_days_newest_first_never_a_baseline", func(t *testing.T) {
		h := trained(map[string][]Session{
			"fourteen_days": {valued(0, 0, 10), valued(16, 16, 11)},
			"fifteen_days":  {valued(0, 0, 10), valued(15, 15, 12)},
			"baseline_only": {valued(29, 29, 5)},
			"ten_days":      {valued(10, 10, 10), valued(20, 20, 12), valued(25, 25, 11)},
		})
		cards := ofKind(Dashboard(h, Date{}.AddDays(30)).Insights, InsightNewPR)
		var got []string
		if len(cards) == 1 {
			for _, pr := range cards[0].PRs {
				got = append(got, pr.Exercise.ID+" "+pr.LocalDate.String())
			}
		}
		want := []string{"ten_days 1970-01-21", "fourteen_days 1970-01-17"}
		if len(cards) != 1 || !slices.Equal(got, want) || cards[0].Priority != 3 {
			t.Errorf("the new-PR cards are %+v with %v, want one card of priority 3 with %v: PRs up to 14 days old, newest first, no baseline", cards, got, want)
		}
	})

	t.Run("consistency_states_a_change_of_half_a_workout_a_week", func(t *testing.T) {
		const firstMonday = 4 // 1970-01-05
		workouts := func(perWeek ...int) History {
			var h History
			for week, n := range perWeek {
				for i := range n {
					day := Date{}.AddDays(firstMonday + 7*week + 2*i)
					h.Workouts = append(h.Workouts, WorkoutDay{ID: day.String(), StartedAtMS: int64(day.days) * 86400000, LocalDate: day})
				}
			}
			return h
		}
		asOf := Date{}.AddDays(firstMonday + 7*8)
		for _, c := range []struct {
			name    string
			perWeek []int
			want    []bool // the card's Down, if it is shown
		}{
			{"up_from_one_to_two", []int{1, 1, 1, 1, 2, 2, 2, 2}, []bool{false}},
			{"down_from_two_to_one", []int{2, 2, 2, 2, 1, 1, 1, 1}, []bool{true}},
			{"a_quarter_is_no_change", []int{1, 1, 1, 1, 1, 1, 1, 2}, nil},
		} {
			var got []bool
			for _, card := range ofKind(Dashboard(workouts(c.perWeek...), asOf).Insights, InsightConsistency) {
				got = append(got, card.Down)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("%s: workouts a week %v give consistency cards with down %v, want %v", c.name, c.perWeek, got, c.want)
			}
		}
	})
}
