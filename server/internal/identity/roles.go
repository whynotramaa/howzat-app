package identity

import (
	"slices"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

var roles = map[engine.SportID][]string{
	engine.Cricket:    {"batter", "bowler", "all_rounder", "keeper"},
	engine.Football:   {"goalkeeper", "defender", "midfielder", "forward"},
	engine.Basketball: {"guard", "forward", "centre"},
	engine.Volleyball: {"setter", "outside", "opposite", "middle", "libero"},
}

func CheckRole(sport engine.SportID, role string) error {
	if role != "" && !slices.Contains(roles[sport], role) {
		return web.Invalid("bad_role", "Choose a playing role from the list.")
	}
	return nil
}
