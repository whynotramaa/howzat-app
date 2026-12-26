package fees

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/academy"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/money"
	"github.com/whynotramaa/howzat-app/server/internal/pdf"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

var methods = map[string]string{"cash": "Cash", "upi": "UPI", "card": "Card", "bank": "Bank transfer", "cheque": "Cheque", "other": "Other"}

func (in *EntryInput) check(latest string) error {
	in.Reference = strings.TrimSpace(in.Reference)
	if _, err := time.Parse(time.DateOnly, in.PaidOn); err != nil || in.PaidOn > latest {
		return web.Invalid("bad_date", "Choose a date that isn't in the future.")
	}
	switch {
	case in.Kind != Payment && in.Kind != Waiver:
		return web.Invalid("bad_kind", "Choose a payment or a waiver.")
	case in.Kind == Payment && methods[in.Method] == "":
		return web.Invalid("bad_method", "Choose how it was paid.")
	case len(in.Reference) > 100:
		return web.Invalid("too_long", "Shorten the reference.")
	}
	if in.Kind == Waiver {
		in.Method = ""
	}
	return nil
}

func (s *Service) addEntry(c *web.Context) (any, error) {
	var in EntryInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(today(c.Academy, c.Now)); err != nil {
		return nil, err
	}
	var out ItemView
	err := s.Store.Tx(c, func(q *db.Queries) error {
		view, err := s.one(c, q, c.Academy.ID, "", c.Path("due"), c.Now)
		if err != nil {
			return err
		}
		if in.Amount < 1 || in.Amount > view.Item.Left {
			return web.Invalid("bad_amount", "Enter up to "+money.Text(view.Item.Left, view.Item.Currency)+".")
		}
		id, err := Record(c, q, view.Item, in, c.Viewer.PersonID, c.Now)
		if err != nil {
			return err
		}
		if err := s.record(c, q, "fee."+in.Kind, view.Item.PersonID, map[string]any{"due": view.Item.ID, "entry": id, "amount": in.Amount}); err != nil {
			return err
		}
		out, err = s.one(c, q, c.Academy.ID, "", view.Item.ID, c.Now)
		return err
	})
	return out, err
}

func Record(ctx context.Context, q *db.Queries, item Item, in EntryInput, by string, now time.Time) (string, error) {
	id, at := uuid.NewV7().String(), store.Stamp(now)
	err := q.InsertEntry(ctx, db.InsertEntryParams{
		ID: id, AcademyID: item.AcademyID, DueID: item.ID, Kind: in.Kind, Amount: in.Amount, PaidOn: in.PaidOn, Method: in.Method, Reference: in.Reference,
		RecordedBy: by, CreatedAt: at,
	})
	if err == nil && in.Kind == Payment {
		err = q.InsertReceipt(ctx, db.InsertReceiptParams{ID: uuid.NewV7().String(), AcademyID: item.AcademyID, EntryID: id, CreatedAt: at})
	}
	return id, err
}

func (s *Service) reverse(c *web.Context) (any, error) {
	var out ItemView
	err := s.Store.Tx(c, func(q *db.Queries) error {
		e, err := q.GetEntry(c, db.GetEntryParams{ID: c.Path("entry"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		all, err := q.ListEntries(c, db.ListEntriesParams{DueID: e.DueID, AcademyID: e.AcademyID})
		if err != nil {
			return err
		}
		if e.Kind == reversal || slices.ContainsFunc(all, func(o db.ListEntriesRow) bool { return o.ID == e.ID && o.Reversed }) {
			return web.Conflict("already_reversed", "This entry has already been reversed.")
		}
		if err := q.InsertEntry(c, db.InsertEntryParams{
			ID: uuid.NewV7().String(), AcademyID: e.AcademyID, DueID: e.DueID, Kind: reversal, Amount: e.Amount, PaidOn: today(c.Academy, c.Now), Reverses: &e.ID,
			RecordedBy: c.Viewer.PersonID, CreatedAt: store.Stamp(c.Now),
		}); err != nil {
			return err
		}
		if err := s.record(c, q, "fee.reversal", e.DueID, map[string]any{"entry": e.ID, "amount": e.Amount}); err != nil {
			return err
		}
		out, err = s.one(c, q, c.Academy.ID, "", e.DueID, c.Now)
		return err
	})
	return out, err
}

func (s *Service) receipt(c *web.Context) (any, error) {
	q := s.Store.Q()
	r, err := q.GetReceipt(c, c.Path("receipt"))
	if err != nil {
		return nil, err
	}
	var a db.Academy
	if r.PersonID == c.Viewer.PersonID {
		a, err = q.GetAcademy(c, r.AcademyID)
	} else {
		var roles web.Roles
		if a, roles, err = access.Roles(c, q, c.Viewer.PersonID, r.AcademyID); err == nil && !roles.Head {
			err = web.Forbidden()
		}
	}
	if err != nil {
		return nil, err
	}
	brand, err := academy.Brand(s.Config.DataDir, a)
	if err != nil {
		return nil, err
	}
	number := strconv.Itoa(r.Number)
	d := pdf.New(brand, "Receipt "+number)
	if r.Reversed {
		d.Heading("Reversed. This payment no longer counts.")
	}
	d.Big(money.Text(r.Amount, r.Currency))
	rows := [][]string{{"Received from", r.Name}, {"For", r.Plan + ", " + r.Label}, {"Date", r.PaidOn}, {"Method", methods[r.Method]}}
	if r.Reference != "" {
		rows = append(rows, []string{"Reference", r.Reference})
	}
	d.Table([]string{"", ""}, []float64{0.35, 0.65}, rows)
	return d.File("receipt-" + number + ".pdf")
}
