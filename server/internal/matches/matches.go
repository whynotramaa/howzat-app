package matches

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/share"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	Draft     = "draft"
	Ready     = "ready"
	Live      = "live"
	Paused    = "paused"
	Finished  = "finished"
	Confirmed = "confirmed"
	Abandoned = "abandoned"
	Walkover  = "walkover"
	Cancelled = "cancelled"

	Official   = "official"
	Practice   = "practice"
	Tournament = "tournament"

	StatsJob = "stats.match"

	maxSquad = 30
)

type Service struct {
	app.Deps
}

type Rights struct {
	Manage bool `json:"manage"`
	Score  bool `json:"score"`
}

type PlayerInput struct {
	PersonID string `json:"person_id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Starting bool   `json:"starting"`
	Keeper   bool   `json:"keeper"`
	Libero   bool   `json:"libero"`
}

type TeamInput struct {
	Name             string        `json:"name"`
	Crest            raw.JSON      `json:"crest,omitempty" tstype:"Crest"`
	TournamentTeamID string        `json:"-"`
	Players          []PlayerInput `json:"players"`
}

type Input struct {
	AcademyID string          `json:"academy_id"`
	BatchID   string          `json:"batch_id"`
	GroundID  string          `json:"ground_id"`
	Kind      string          `json:"kind"`
	Title     string          `json:"title"`
	Sport     string          `json:"sport"`
	Rules     json.RawMessage `json:"rules,omitempty" tstype:"{ [key: string]: unknown }"`
	Knockout  bool            `json:"knockout"`
	StartsAt  string          `json:"starts_at"`
	Teams     [2]TeamInput    `json:"teams"`
}

type View struct {
	Live        LiveMatch    `json:"live"`
	Setup       engine.Setup `json:"setup"`
	Rights      Rights       `json:"rights"`
	AcademyID   string       `json:"academy_id"`
	BatchID     string       `json:"batch_id"`
	GroundID    string       `json:"ground_id"`
	Scorer      string       `json:"scorer"`
	ScorerName  string       `json:"scorer_name"`
	LockedTo    string       `json:"locked_to"`
	Public      bool         `json:"public"`
	PublicToken string       `json:"public_token"`
	Reviews     int          `json:"reviews"`
	Players     []PlayerRef  `json:"players"`
}

type PlayerRef struct {
	ID       string `json:"id"`
	PersonID string `json:"person_id"`
}

type KindChange struct {
	Kind string `json:"kind"`
}

type Sharing struct {
	Public bool `json:"public"`
}

type PlayerLink struct {
	PersonID string `json:"person_id"`
}

func Register(r *web.Router, d app.Deps) *Service {
	s := &Service{d}
	r.Handle("GET /matches", web.Ready, s.mine)
	r.Handle("POST /matches", web.Ready, s.create)
	r.Academy("GET /matches", web.Player, s.academyMatches)
	r.Handle("GET /matches/{match}", web.Ready, s.show)
	r.Handle("PUT /matches/{match}", web.Ready, s.replace)
	r.Handle("PUT /matches/{match}/kind", web.Ready, s.changeKind)
	r.Handle("PUT /matches/{match}/sharing", web.Ready, s.share)
	r.Handle("PUT /matches/{match}/availability", web.Ready, s.answer)
	r.Handle("PUT /matches/{match}/players/{player}/person", web.Ready, s.link)
	r.Handle("POST /matches/{match}/status", web.Ready, s.changeStatus)
	r.Handle("POST /matches/{match}/events", web.Ready, s.receive)
	r.Handle("GET /matches/{match}/history", web.Ready, s.history)
	r.Handle("GET /matches/{match}/reviews", web.Ready, s.reviews)
	r.Handle("POST /matches/{match}/reviews/{review}/{action}", web.Ready, s.resolve)
	r.Handle("POST /matches/{match}/lock", web.Ready, s.lock)
	r.Handle("GET /matches/{match}/stream", web.Ready, s.stream)
	r.Handle("GET /public/matches/{token}", web.Open, s.publicShow)
	r.Handle("GET /public/matches/{token}/stream", web.Open, s.publicStream)
	d.Jobs.On("match.result", 5, s.announce, nil)
	d.Jobs.Every("match reminders", time.Minute, s.remind)
	return s
}

func AcademyOf(m db.Match) string {
	if m.AcademyID == nil {
		return ""
	}
	return *m.AcademyID
}

func (s *Service) See(c *web.Context) (db.Match, Rights, error) { return s.load(c, s.Store.Q()) }

func (s *Service) SeePublic(c *web.Context) (db.Match, error) {
	return s.publicMatch(c, c.Path("token"))
}

func (s *Service) load(c *web.Context, q *db.Queries) (db.Match, Rights, error) {
	m, err := q.GetMatch(c, c.Path("match"))
	if err != nil {
		return m, Rights{}, err
	}
	rights, err := s.rights(c, q, m)
	return m, rights, err
}

func (s *Service) rights(c *web.Context, q *db.Queries, m db.Match) (Rights, error) {
	me := c.Viewer.PersonID
	rights := Rights{Score: m.Scorer == me}
	if m.AcademyID == nil {
		rights.Manage = m.CreatedBy == me
		if rights != (Rights{}) {
			return rights, nil
		}
		return rights, seenIn(c, q, m)
	}
	academy, roles, err := access.Roles(c, q, me, *m.AcademyID)
	if err != nil {
		if rights.Score && academy.SuspendedAt == "" {
			return rights, nil
		}
		return rights, err
	}
	c.Academy, c.Roles = academy, roles
	rights.Manage = roles.Head || roles.RunsTournaments && m.TournamentID != "" || roles.Coach && m.CreatedBy == me
	if !rights.Manage && roles.Coach && m.BatchID != "" {
		n, err := q.CoachHasBatch(c, db.CoachHasBatchParams{AcademyID: academy.ID, PersonID: me, BatchID: m.BatchID})
		if err != nil {
			return rights, err
		}
		rights.Manage = n > 0
	}
	return rights, nil
}

func seenIn(c *web.Context, q *db.Queries, m db.Match) error {
	n, err := q.PersonInMatch(c, db.PersonInMatchParams{MatchID: m.ID, PersonID: &c.Viewer.PersonID})
	if err == nil && n == 0 {
		return web.Forbidden()
	}
	return err
}

func (s *Service) manage(c *web.Context, q *db.Queries) (db.Match, error) {
	m, rights, err := s.load(c, q)
	if err == nil && !rights.Manage {
		err = web.Forbidden()
	}
	return m, err
}

func (s *Service) mine(c *web.Context) (any, error) {
	return s.Store.Q().ListMyMatches(c, db.ListMyMatchesParams{
		PersonID: c.Viewer.PersonID,
		Open:     open(c),
		Before:   c.Query("before"),
		BeforeID: c.Query("before_id"),
	})
}

func open(c *web.Context) int64 {
	if c.Query("past") == "1" {
		return 0
	}
	return 1
}

func (s *Service) academyMatches(c *web.Context) (any, error) {
	batches, err := access.Batches(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	p := db.ListAcademyMatchesParams{
		AcademyID: &c.Academy.ID,
		PersonID:  c.Viewer.PersonID,
		Open:      open(c),
		Before:    c.Query("before"),
		BeforeID:  c.Query("before_id"),
	}
	if c.Roles.Head {
		p.Everything = 1
	}
	for id := range batches {
		p.Batches = append(p.Batches, id)
	}
	return s.Store.Q().ListAcademyMatches(c, p)
}

func (s *Service) allow(c *web.Context, q *db.Queries, in Input) error {
	if in.AcademyID != "" {
		academy, roles, err := access.Roles(c, q, c.Viewer.PersonID, in.AcademyID)
		if err != nil {
			return err
		}
		if !roles.Staff() {
			return web.Forbidden()
		}
		c.Academy, c.Roles = academy, roles
		if in.BatchID != "" {
			if err := access.Batch(c, q, in.BatchID); err != nil {
				return err
			}
		}
	}
	if err := access.Ground(c, q, in.AcademyID, in.GroundID); err != nil {
		return err
	}
	for _, t := range in.Teams {
		for _, p := range t.Players {
			if err := allowPerson(c, q, in.AcademyID, p.PersonID); err != nil {
				return err
			}
		}
	}
	return nil
}

func allowPerson(c *web.Context, q *db.Queries, academy, person string) error {
	switch {
	case person == "" || person == c.Viewer.PersonID:
		return nil
	case academy == "":
		return web.Invalid("not_allowed", "Add other people as guests by name.")
	case access.Student(c, q, person) != nil:
		return web.Invalid("not_a_student", "Choose players from your own batches, or add them as guests.")
	}
	return nil
}

func (s *Service) check(in *Input) error {
	if !s.Config.SportEnabled(engine.SportID(in.Sport)) {
		return web.Invalid("sport_unavailable", "That sport isn't available yet.")
	}
	if in.Kind != Official && in.Kind != Practice {
		return web.Invalid("bad_kind", "Choose official or practice.")
	}
	starts, err := store.ParseStamp(in.StartsAt)
	if err != nil {
		return web.Invalid("bad_time", "Choose a start time.")
	}
	in.StartsAt = store.Stamp(starts)
	return in.tidy()
}

func (in *Input) tidy() error {
	seen := map[string]bool{}
	for i := range in.Teams {
		t := &in.Teams[i]
		t.Name = strings.TrimSpace(t.Name)
		if t.Name == "" || len(t.Name) > 60 || len(t.Players) > maxSquad {
			return web.Invalid("bad_team", "Each team needs a name and up to 30 players.")
		}
		if len(t.Crest) == 0 {
			t.Crest = raw.JSON("{}")
		}
		for _, p := range t.Players {
			if p.PersonID != "" && seen[p.PersonID] {
				return web.Invalid("listed_twice", "Each player can be in one team.")
			}
			seen[p.PersonID] = true
		}
	}
	if in.Title = strings.TrimSpace(in.Title); in.Title == "" {
		in.Title = in.Teams[0].Name + " v " + in.Teams[1].Name
	}
	return nil
}

func (s *Service) create(c *web.Context) (any, error) {
	var in Input
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := s.check(&in); err != nil {
		return nil, err
	}
	var m db.Match
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := s.allow(c, q, in); err != nil {
			return err
		}
		var err error
		m, err = Create(c, q, in, "", c.Viewer.PersonID, c.Now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.view(c, m, Rights{Manage: true})
}

func Create(ctx context.Context, q *db.Queries, in Input, tournament, by string, now time.Time) (db.Match, error) {
	id := uuid.NewV7().String()
	p := db.InsertMatchParams{
		ID: id, BatchID: in.BatchID, TournamentID: tournament, CreatedBy: by, Sport: in.Sport, Kind: in.Kind, Status: Draft, Title: in.Title,
		Config: in.config(), GroundID: in.GroundID, StartsAt: in.StartsAt, PublicToken: secret.Short(), IsPublic: tournament != "", CreatedAt: store.Stamp(now),
	}
	if in.AcademyID != "" {
		p.AcademyID = &in.AcademyID
	}
	if err := q.InsertMatch(ctx, p); err != nil {
		return db.Match{}, err
	}
	return writeTeams(ctx, q, id, in)
}

func (in Input) config() raw.JSON {
	return raw.Of(engine.Config{Sport: engine.SportID(in.Sport), Rules: in.Rules, Knockout: in.Knockout})
}

func writeTeams(ctx context.Context, q *db.Queries, id string, in Input) (db.Match, error) {
	if err := q.ClearMatchPlayers(ctx, id); err != nil {
		return db.Match{}, err
	}
	if err := q.ClearMatchTeams(ctx, id); err != nil {
		return db.Match{}, err
	}
	for side, t := range in.Teams {
		team := uuid.NewV7().String()
		if err := q.InsertMatchTeam(ctx, db.InsertMatchTeamParams{
			ID:               team,
			MatchID:          id,
			Side:             side,
			TournamentTeamID: t.TournamentTeamID,
			Name:             t.Name,
			Crest:            t.Crest,
		}); err != nil {
			return db.Match{}, err
		}
		for i, p := range t.Players {
			row := db.InsertMatchPlayerParams{
				ID:       uuid.NewV7().String(),
				MatchID:  id,
				TeamID:   team,
				Position: i,
				Name:     strings.TrimSpace(p.Name),
				Role:     p.Role,
				Starting: p.Starting,
				Keeper:   p.Keeper,
				Libero:   p.Libero,
			}
			if p.PersonID != "" {
				person, err := q.GetPerson(ctx, p.PersonID)
				if err != nil {
					return db.Match{}, err
				}
				row.PersonID, row.Name = &p.PersonID, person.Name
			}
			if row.Name == "" || len(row.Name) > 80 {
				return db.Match{}, web.Invalid("bad_name", "Every guest needs a name.")
			}
			if err := q.InsertMatchPlayer(ctx, row); err != nil {
				return db.Match{}, err
			}
		}
	}
	m, err := q.GetMatch(ctx, id)
	if err != nil {
		return m, err
	}
	setup, err := SetupOf(ctx, q, m, keepName)
	if err != nil {
		return m, err
	}
	m.Status = Draft
	if _, err := engine.NewMatch(setup); err == nil {
		m.Status = Ready
	} else if engine.ErrorCode(err) != "bad_lineup" {
		return m, err
	}
	return m, q.UpdateMatch(ctx, db.UpdateMatchParams{
		Title:    m.Title,
		StartsAt: m.StartsAt,
		GroundID: m.GroundID,
		BatchID:  m.BatchID,
		Config:   m.Config,
		Status:   m.Status,
		ID:       m.ID,
	})
}

func (s *Service) replace(c *web.Context) (any, error) {
	var in Input
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	var m db.Match
	err := s.Store.Tx(c, func(q *db.Queries) error {
		old, err := s.manage(c, q)
		if err != nil {
			return err
		}
		if old.Status != Draft && old.Status != Ready {
			return web.Conflict("started", "This match has started. Its setup can't change.")
		}
		in.AcademyID, in.Sport, in.Kind = AcademyOf(old), old.Sport, old.Kind
		if old.TournamentID != "" {
			in.StartsAt, in.GroundID = old.StartsAt, old.GroundID
			err = s.keepSquads(c, q, old, &in)
		} else {
			err = s.check(&in)
		}
		if err != nil {
			return err
		}
		if old.TournamentID == "" {
			if err := s.allow(c, q, in); err != nil {
				return err
			}
		}
		if err := q.UpdateMatch(c, db.UpdateMatchParams{
			Title:    in.Title,
			StartsAt: in.StartsAt,
			GroundID: in.GroundID,
			BatchID:  in.BatchID,
			Config:   in.config(),
			Status:   old.Status,
			ID:       old.ID,
		}); err != nil {
			return err
		}
		if m, err = writeTeams(c, q, old.ID, in); err != nil {
			return err
		}
		if old.StartsAt == m.StartsAt {
			return nil
		}
		return s.tell(c, q, m, notify.Message{
			Kind:   notify.Change,
			Title:  m.Title + " has moved",
			Body:   schedule.When(m.StartsAt, c.Academy.Timezone),
			Dedupe: "moved/" + m.ID + "/" + store.Stamp(c.Now),
		})
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.view(c, m, Rights{Manage: true})
}

func (s *Service) keepSquads(c *web.Context, q *db.Queries, m db.Match, in *Input) error {
	teams, err := q.ListMatchTeams(c, m.ID)
	if err != nil {
		return err
	}
	players, err := q.ListMatchPlayers(c, m.ID)
	if err != nil {
		return err
	}
	for i, t := range teams {
		in.Teams[i].TournamentTeamID, in.Teams[i].Name, in.Teams[i].Crest = t.TournamentTeamID, t.Name, t.Crest
		for _, p := range in.Teams[i].Players {
			if !slices.ContainsFunc(players, func(o db.ListMatchPlayersRow) bool {
				return o.TeamID == t.ID && (o.PersonID != nil && *o.PersonID == p.PersonID || o.PersonID == nil && p.PersonID == "" && o.Name == p.Name)
			}) {
				return web.Invalid("not_in_squad", p.Name+" isn't in this team's squad.")
			}
		}
	}
	return in.tidy()
}

func (s *Service) show(c *web.Context) (any, error) {
	m, rights, err := s.load(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	return s.view(c, m, rights)
}

func (s *Service) view(c *web.Context, m db.Match, rights Rights) (View, error) {
	q := s.Store.Q()
	out := View{
		Rights: rights, AcademyID: AcademyOf(m), BatchID: m.BatchID, GroundID: m.GroundID, Scorer: m.Scorer, LockedTo: m.ScorerDevice,
		Public: m.IsPublic, Players: []PlayerRef{},
	}
	var err error
	if out.Setup, err = SetupOf(c, q, m, keepName); err != nil {
		return out, err
	}
	if out.Live, err = s.live(c, q, m, false); err != nil {
		return out, err
	}
	players, err := q.ListMatchPlayers(c, m.ID)
	if err != nil {
		return out, err
	}
	for _, p := range players {
		if p.PersonID != nil {
			out.Players = append(out.Players, PlayerRef{ID: p.ID, PersonID: *p.PersonID})
		}
	}
	if m.Scorer != "" {
		p, err := q.GetPerson(c, m.Scorer)
		if err != nil {
			return out, err
		}
		out.ScorerName = p.Name
	}
	if rights.Manage {
		n, err := q.CountMatchReviews(c, m.ID)
		if err != nil {
			return out, err
		}
		out.Reviews = int(n)
		out.PublicToken = share.Slug(m.PublicToken, out.Live.Teams[0].Name, out.Live.Teams[1].Name)
	}
	return out, nil
}

func (s *Service) changeKind(c *web.Context) (any, error) {
	var in KindChange
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if in.Kind != Official && in.Kind != Practice {
		return nil, web.Invalid("bad_kind", "Choose official or practice.")
	}
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		m, err := s.manage(c, q)
		if err != nil {
			return err
		}
		if m.Kind == Tournament {
			return web.Conflict("tournament", "Tournament matches always count.")
		}
		if err := q.SetMatchKind(c, db.SetMatchKindParams{Kind: in.Kind, ID: m.ID}); err != nil {
			return err
		}
		if err := s.record(c, q, m, "match.kind_changed", map[string]any{"from": m.Kind, "to": in.Kind}); err != nil {
			return err
		}
		return s.rebuild(c, q, m.ID)
	})
}

func (s *Service) record(c *web.Context, q *db.Queries, m db.Match, action string, detail map[string]any) error {
	return audit.Log(c, q, audit.Entry{Academy: AcademyOf(m), Actor: c.Viewer.PersonID, Action: action, Subject: m.ID, Detail: detail, At: c.Now})
}

func (s *Service) rebuild(ctx context.Context, q *db.Queries, match string) error {
	return s.Jobs.Add(ctx, q, StatsJob, match, map[string]string{"match": match}, s.Now())
}

func (s *Service) share(c *web.Context) (any, error) {
	var in Sharing
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return in, s.Store.Tx(c, func(q *db.Queries) error {
		m, err := s.manage(c, q)
		if err != nil {
			return err
		}
		return q.SetMatchPublic(c, db.SetMatchPublicParams{IsPublic: in.Public, ID: m.ID})
	})
}

func (s *Service) answer(c *web.Context) (any, error) {
	var in schedule.Answer
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := schedule.CheckAnswer(in.Answer); err != nil {
		return nil, err
	}
	return in, s.Store.Tx(c, func(q *db.Queries) error {
		m, _, err := s.load(c, q)
		if err != nil {
			return err
		}
		if m.Status != Draft && m.Status != Ready {
			return web.Conflict("too_late", "This match has already started.")
		}
		return q.PutAvailability(c, db.PutAvailabilityParams{
			SubjectID: m.ID,
			PersonID:  c.Viewer.PersonID,
			AcademyID: AcademyOf(m),
			Answer:    in.Answer,
			UpdatedAt: store.Stamp(c.Now),
		})
	})
}

func (s *Service) link(c *web.Context) (any, error) {
	var in PlayerLink
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		m, err := s.manage(c, q)
		if err != nil {
			return err
		}
		if err := allowPerson(c, q, AcademyOf(m), in.PersonID); err != nil {
			return err
		}
		person, err := q.GetPerson(c, in.PersonID)
		if err != nil {
			return err
		}
		if n, err := q.PersonInMatch(c, db.PersonInMatchParams{MatchID: m.ID, PersonID: &in.PersonID}); err != nil || n > 0 {
			return errorOr(err, web.Conflict("listed_twice", person.Name+" is already in this match."))
		}
		n, err := q.LinkMatchPlayer(c, db.LinkMatchPlayerParams{PersonID: &in.PersonID, Name: person.Name, ID: c.Path("player"), MatchID: m.ID})
		if err != nil || n == 0 {
			return errorOr(err, web.NotFound())
		}
		if err := s.record(c, q, m, "match.guest_linked", map[string]any{"player": c.Path("player"), "person": in.PersonID}); err != nil {
			return err
		}
		if _, err := s.refresh(c, q, m); err != nil {
			return err
		}
		return s.rebuild(c, q, m.ID)
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.show(c)
}

func errorOr(err error, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}
