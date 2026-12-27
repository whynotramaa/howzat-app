package academy

import (
	"regexp"
	"strings"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/fees"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

var clockTime = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

func ValidTime(s string) bool { return clockTime.MatchString(s) }

type PersonRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type BatchView struct {
	db.ListBatchesRow `tstype:",extends"`
	Coaches           []PersonRef `json:"coaches"`
}

type BatchInput struct {
	Name     string   `json:"name"`
	MinAge   int      `json:"min_age"`
	MaxAge   int      `json:"max_age"`
	GroundID string   `json:"ground_id"`
	Capacity int      `json:"capacity"`
	Coaches  []string `json:"coaches"`
}

type GroundInput struct {
	Name     string `json:"name"`
	Location string `json:"location"`
	Slots    int    `json:"slots"`
	Opens    string `json:"opens"`
	Closes   string `json:"closes"`
}

func (in *BatchInput) check() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 80 {
		return web.Invalid("bad_name", "Enter a batch name.")
	}
	if in.MinAge < 0 || in.MaxAge < 0 || in.MaxAge > 0 && in.MinAge > in.MaxAge || in.Capacity < 0 {
		return web.Invalid("bad_batch", "Check the ages and capacity.")
	}
	return nil
}

func (s *Service) addBatch(c *web.Context) (any, error) { return s.saveBatch(c, "") }

func (s *Service) updateBatch(c *web.Context) (any, error) { return s.saveBatch(c, c.Path("batch")) }

func (s *Service) saveBatch(c *web.Context, id string) (any, error) {
	var in BatchInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(); err != nil {
		return nil, err
	}
	created := id == ""
	if created {
		id = uuid.NewV7().String()
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := access.Ground(c, q, c.Academy.ID, in.GroundID); err != nil {
			return err
		}
		if created {
			if err := q.InsertBatch(c, db.InsertBatchParams{
				ID: id, AcademyID: c.Academy.ID, Name: in.Name, Sport: c.Academy.Sport, MinAge: in.MinAge, MaxAge: in.MaxAge,
				GroundID: in.GroundID, Capacity: in.Capacity, CreatedAt: store.Stamp(c.Now),
			}); err != nil {
				return err
			}
		} else if n, err := q.UpdateBatch(c, db.UpdateBatchParams{
			Name:      in.Name,
			MinAge:    in.MinAge,
			MaxAge:    in.MaxAge,
			GroundID:  in.GroundID,
			Capacity:  in.Capacity,
			ID:        id,
			AcademyID: c.Academy.ID,
		}); err != nil || n == 0 {
			return missing(err)
		}
		if err := q.ClearBatchCoaches(c, db.ClearBatchCoachesParams{AcademyID: c.Academy.ID, BatchID: id}); err != nil {
			return err
		}
		for _, coach := range in.Coaches {
			if err := s.checkCoach(c, q, coach); err != nil {
				return err
			}
			if err := q.AddBatchCoach(c, db.AddBatchCoachParams{PersonID: coach, BatchID: id, AcademyID: c.Academy.ID}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().GetBatch(c, db.GetBatchParams{ID: id, AcademyID: c.Academy.ID})
}

func (s *Service) checkCoach(c *web.Context, q *db.Queries, person string) error {
	roles, err := q.RolesIn(c, db.RolesInParams{AcademyID: c.Academy.ID, PersonID: person})
	if err != nil {
		return err
	}
	for _, r := range roles {
		if r.Role != string(web.Player) {
			return nil
		}
	}
	return web.Invalid("not_a_coach", "Choose coaches from this academy.")
}

func missing(err error) error {
	if err != nil {
		return err
	}
	return web.NotFound()
}

func (s *Service) archiveBatch(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		at, batch, academy := store.Stamp(c.Now), c.Path("batch"), c.Academy.ID
		n, err := q.ArchiveBatch(c, db.ArchiveBatchParams{ArchivedAt: at, ID: batch, AcademyID: academy})
		if err != nil || n == 0 {
			return missing(err)
		}
		if err := q.EmptyBatch(c, db.EmptyBatchParams{LeftAt: at, AcademyID: academy, BatchID: batch}); err != nil {
			return err
		}
		if err := q.EndBatchSeries(c, db.EndBatchSeriesParams{
			EndsOn:    c.Now.UTC().AddDate(0, 0, -1).Format(store.Day),
			AcademyID: academy,
			BatchID:   batch,
		}); err != nil {
			return err
		}
		if err := q.DropBatchSessions(c, db.DropBatchSessionsParams{AcademyID: academy, BatchID: batch, StartsAt: at}); err != nil {
			return err
		}
		return fees.Settle(c, q, c.Academy, c.Now)
	})
}

func (s *Service) batchMembers(c *web.Context) (any, error) {
	if err := access.Batch(c, s.Store.Q(), c.Path("batch")); err != nil {
		return nil, err
	}
	return s.Store.Q().BatchMembers(c, db.BatchMembersParams{AcademyID: c.Academy.ID, BatchID: c.Path("batch")})
}

func (s *Service) grounds(c *web.Context) (any, error) {
	return s.Store.Q().ListGrounds(c, c.Academy.ID)
}

func (in *GroundInput) check() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 80 || in.Slots < 1 || in.Slots > 50 {
		return web.Invalid("bad_ground", "Enter a name and at least 1 slot.")
	}
	if !ValidTime(in.Opens) || !ValidTime(in.Closes) || in.Opens >= in.Closes {
		return web.Invalid("bad_hours", "Closing time must be after opening time.")
	}
	return nil
}

func (s *Service) addGround(c *web.Context) (any, error) {
	var in GroundInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(); err != nil {
		return nil, err
	}
	g := db.InsertGroundParams{
		ID:        uuid.NewV7().String(),
		AcademyID: c.Academy.ID,
		Name:      in.Name,
		Location:  in.Location,
		Slots:     in.Slots,
		Opens:     in.Opens,
		Closes:    in.Closes,
	}
	return g, s.Store.Tx(c, func(q *db.Queries) error { return q.InsertGround(c, g) })
}

func (s *Service) updateGround(c *web.Context) (any, error) {
	var in GroundInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(); err != nil {
		return nil, err
	}
	g := db.UpdateGroundParams{
		Name:      in.Name,
		Location:  in.Location,
		Slots:     in.Slots,
		Opens:     in.Opens,
		Closes:    in.Closes,
		ID:        c.Path("ground"),
		AcademyID: c.Academy.ID,
	}
	return g, s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.UpdateGround(c, g)
		if err != nil || n == 0 {
			return missing(err)
		}
		return nil
	})
}

func (s *Service) archiveGround(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.ArchiveGround(c, db.ArchiveGroundParams{ArchivedAt: store.Stamp(c.Now), ID: c.Path("ground"), AcademyID: c.Academy.ID})
		if err != nil || n == 0 {
			return missing(err)
		}
		return nil
	})
}
