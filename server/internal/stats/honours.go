package stats

import (
	"context"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type best struct{ key, label string }

type award struct {
	kind   string
	label  string
	earned func(match, soFar map[string]int) bool
}

var bests = map[engine.SportID][]best{
	engine.Cricket:    {{"runs", "Highest score"}, {"wickets", "Most wickets"}, {"sixes", "Most sixes"}, {"catches", "Most catches"}},
	engine.Football:   {{"goals", "Most goals"}, {"assists", "Most assists"}, {"saves", "Most saves"}},
	engine.Basketball: {{"points", "Most points"}, {"rebounds", "Most rebounds"}, {"assists", "Most assists"}},
	engine.Volleyball: {{"points", "Most points"}, {"kills", "Most kills"}, {"aces", "Most aces"}, {"blocks", "Most blocks"}},
}

func atLeast(key string, n int) func(match, soFar map[string]int) bool {
	return func(match, _ map[string]int) bool { return match[key] >= n }
}

func inTotal(key string, n int) func(match, soFar map[string]int) bool {
	return func(_, soFar map[string]int) bool { return soFar[key] >= n }
}

var shared = []award{
	{"matches_1", "First match", inTotal("matches", 1)},
	{"matches_10", "10 matches", inTotal("matches", 10)},
	{"matches_50", "50 matches", inTotal("matches", 50)},
}

var awards = map[engine.SportID][]award{
	engine.Cricket: {
		{"fifty", "Fifty", atLeast("runs", 50)}, {"hundred", "Hundred", atLeast("runs", 100)},
		{"three_wickets", "3 wickets", atLeast("wickets", 3)}, {"five_wickets", "5 wickets", atLeast("wickets", 5)},
		{"runs_500", "500 runs", inTotal("runs", 500)}, {"wickets_25", "25 wickets", inTotal("wickets", 25)},
		{"catches_5", "5 catches", inTotal("catches", 5)}, {"catches_25", "25 catches", inTotal("catches", 25)},
		{"run_outs_3", "3 run outs", inTotal("run_outs", 3)},
	},
	engine.Football: {
		{"goal", "First goal", atLeast("goals", 1)}, {"hat_trick", "Hat-trick", atLeast("goals", 3)},
		{"clean_sheet", "Clean sheet", atLeast("clean_sheets", 1)}, {"goals_25", "25 goals", inTotal("goals", 25)},
	},
	engine.Basketball: {
		{"points_20", "20 points", atLeast("points", 20)}, {"rebounds_10", "10 rebounds", atLeast("rebounds", 10)},
		{"double_double", "Double-double", func(m, _ map[string]int) bool {
			return m["points"] >= 10 && (m["rebounds"] >= 10 || m["assists"] >= 10)
		}},
	},
	engine.Volleyball: {
		{"points_15", "15 points", atLeast("points", 15)}, {"aces_5", "5 aces", atLeast("aces", 5)}, {"blocks_5", "5 blocks", atLeast("blocks", 5)},
	},
}

func awardsFor(sport string) []award {
	return append(append([]award{}, shared...), awards[engine.SportID(sport)]...)
}

func rebuildHonours(ctx context.Context, q *db.Queries, person, sport string, official []line) error {
	top := map[string]line{}
	won := map[string]bool{}
	soFar := map[string]int{}
	for _, l := range official {
		engine.Merge(soFar, l.values)
		for _, b := range bests[engine.SportID(sport)] {
			if held, ok := top[b.key]; l.values[b.key] > 0 && (!ok || l.values[b.key] > held.values[b.key]) {
				top[b.key] = l
			}
		}
		for _, a := range awardsFor(sport) {
			if won[a.kind] || !a.earned(l.values, soFar) {
				continue
			}
			won[a.kind] = true
			if err := q.InsertBadge(ctx, db.InsertBadgeParams{PersonID: person, Sport: sport, Kind: a.kind, MatchID: l.MatchID, EarnedAt: l.PlayedAt}); err != nil {
				return err
			}
		}
	}
	for key, l := range top {
		if err := q.InsertBest(ctx, db.InsertBestParams{
			PersonID:   person,
			Sport:      sport,
			Key:        key,
			Value:      l.values[key],
			MatchID:    l.MatchID,
			AchievedAt: l.PlayedAt,
		}); err != nil {
			return err
		}
	}
	return nil
}
