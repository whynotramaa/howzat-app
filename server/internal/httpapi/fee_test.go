package httpapi

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/fees"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/xuri/excelize/v2"
)

func (c *club) charge(cycle string, dueDay int, to obj) []fees.Item {
	c.t.Helper()
	plans := into[[]fees.Plan](c.send("head", "POST", c.at("/fee-plans"), obj{"name": "Coaching " + cycle, "amount": 150000, "cycle": cycle, "due_day": dueDay}))
	i := slices.IndexFunc(plans, func(p fees.Plan) bool { return p.Name == "Coaching "+cycle })
	c.send("head", "POST", c.at("/fee-plans/"+plans[i].ID+"/assignments"), to).want(200)
	return into[[]fees.Item](c.send("head", "GET", c.at("/fees"), nil))
}

func TestPartPaymentsReversalsWaiversAndReceipts(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	items := c.charge("monthly", 5, obj{"batch_id": c.batchA, "starts_on": "2026-12-01"})
	if len(items) != 1 || items[0].Label != "January 2027" || items[0].DueOn != "2027-01-05" || items[0].Status != fees.Due {
		t.Fatalf("got %+v", items)
	}
	path := c.at("/fees/" + items[0].ID + "/entries")
	pay := func(kind string, amount int) reply {
		return c.send("head", "POST", path, obj{"kind": kind, "amount": amount, "paid_on": "2026-12-22", "method": "upi", "reference": "A1"})
	}
	c.send("coach", "POST", path, obj{"kind": "payment", "amount": 1, "paid_on": "2026-12-22", "method": "cash"}).want(403)
	pay("payment", 150001).wantCode(422, "bad_amount")
	first := into[fees.ItemView](pay("payment", 100000))
	if first.Item.Status != fees.PartPaid || first.Item.Left != 50000 || first.Entries[0].ReceiptNumber != 1 {
		t.Fatalf("got %+v", first)
	}
	if v := into[fees.ItemView](pay("payment", 50000)); v.Item.Status != fees.Paid || v.Entries[1].ReceiptNumber != 2 {
		t.Fatalf("got %+v", v)
	}
	pay("payment", 1).wantCode(422, "bad_amount")
	undo := c.at("/fee-entries/" + first.Entries[0].ID + "/reverse")
	v := into[fees.ItemView](c.send("head", "POST", undo, nil))
	if v.Item.Left != 100000 || v.Item.Status != fees.PartPaid || len(v.Entries) != 3 || !v.Entries[0].Reversed {
		t.Fatalf("got %+v", v)
	}
	c.send("head", "POST", undo, nil).wantCode(409, "already_reversed")
	c.send("head", "POST", c.at("/fee-entries/"+v.Entries[2].ID+"/reverse"), nil).wantCode(409, "already_reversed")
	if v := into[fees.ItemView](pay("waiver", 100000)); v.Item.Status != fees.Paid || v.Item.Waived != 100000 {
		t.Fatalf("got %+v", v.Item)
	}
	again := into[fees.ItemView](c.send("head", "POST", c.at("/fee-entries/"+into[fees.ItemView](c.send("head", "GET", c.at("/fees/"+items[0].ID), nil)).Entries[3].ID+"/reverse"), nil))
	if again.Item.Left != 100000 {
		t.Fatalf("got %+v", again.Item)
	}
	if v := into[fees.ItemView](pay("payment", 100000)); v.Entries[5].ReceiptNumber != 3 {
		t.Fatalf("receipt number reused: %+v", v.Entries)
	}

	receipt := "/receipts/" + first.Entries[0].ReceiptID
	c.consent(c.asha)
	if b := c.send("asha", "GET", receipt, nil).want(200).Body.Bytes(); !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatal("not a PDF")
	}
	c.send("head", "GET", receipt, nil).want(200)
	c.send("coach", "GET", receipt, nil).want(403)
	c.send("bo", "GET", receipt, nil).want(403)
	c.send("outsider", "GET", receipt, nil).want(403)
	if mine := into[[]fees.Item](c.send("asha", "GET", "/me/fees", nil)); len(mine) != 1 || mine[0].Status != fees.Paid {
		t.Fatalf("got %+v", mine)
	}
	c.send("bo", "GET", "/me/fees/"+items[0].ID, nil).want(404)
}

func TestWaivedAndOverdueComeFromAmountsAndDates(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	items := c.charge("quarterly", 28, obj{"person_id": c.bo, "starts_on": "2026-12-01"})
	if len(items) != 1 || items[0].Label != "December 2026 to February 2027" {
		t.Fatalf("got %+v", items)
	}
	c.now = c.now.AddDate(0, 0, 7)
	if got := into[[]fees.Item](c.send("bo", "GET", "/me/fees", nil)); got[0].Status != fees.Overdue {
		t.Fatalf("got %+v", got)
	}
	v := into[fees.ItemView](c.send("head", "POST", c.at("/fees/"+items[0].ID+"/entries"), obj{"kind": "waiver", "amount": 150000, "paid_on": "2026-12-29"}))
	if v.Item.Status != fees.Waived {
		t.Fatalf("got %+v", v.Item)
	}
}

func TestFeeRemindersGoOutOnceAtEachStage(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.charge("once", 28, obj{"person_id": c.bo, "starts_on": "2026-12-01"})
	seen := func() (n int) {
		c.Jobs.RunDue(t.Context())
		for _, i := range into[[]db.Notification](c.send("bo", "GET", "/me/notifications", nil)) {
			if i.Kind == "fee" {
				n++
			}
		}
		return n
	}
	for _, step := range []struct{ days, want int }{{0, 0}, {3, 1}, {1, 1}, {2, 2}, {1, 2}, {6, 3}, {1, 3}, {60, 3}} {
		c.now = c.now.AddDate(0, 0, step.days)
		if got := seen(); got != step.want {
			t.Fatalf("on %s there were %d reminders, want %d", c.now.Format("2 Jan"), got, step.want)
		}
	}
	if items := into[[]fees.Item](c.send("bo", "GET", "/me/fees", nil)); len(items) != 1 {
		t.Fatalf("one-time fee repeated: %+v", items)
	}
}

func TestUnassigningKeepsWhatIsOwedAndDropsTheFuture(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.charge("monthly", 25, obj{"batch_id": c.batchB, "starts_on": "2026-12-01"})
	c.now = c.now.AddDate(0, 0, 10)
	c.Jobs.RunDue(t.Context())
	if items := into[[]fees.Item](c.send("head", "GET", c.at("/fees"), nil)); len(items) != 2 {
		t.Fatalf("got %+v", items)
	}
	plans := into[[]fees.Plan](c.send("head", "GET", c.at("/fee-plans"), nil))
	c.send("head", "DELETE", c.at("/fee-assignments/"+plans[0].Assignments[0].ID), nil).want(200)
	if items := into[[]fees.Item](c.send("head", "GET", c.at("/fees"), nil)); len(items) != 1 || items[0].DueOn != "2026-12-25" {
		t.Fatalf("got %+v", items)
	}
}

func TestFeesFollowTheStudent(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.charge("monthly", 25, obj{"batch_id": c.batchB, "starts_on": "2026-12-01"})
	c.charge("quarterly", 28, obj{"person_id": c.bo, "starts_on": "2026-12-01"})
	due := func() (days []string) {
		t.Helper()
		for _, i := range into[[]fees.Item](c.send("head", "GET", c.at("/fees"), nil)) {
			days = append(days, i.DueOn)
		}
		slices.Sort(days)
		return days
	}
	want := func(days ...string) {
		t.Helper()
		if got := due(); !slices.Equal(got, days) {
			t.Fatalf("got %v, want %v", got, days)
		}
	}
	status := func(to string) { c.send("head", "PUT", c.at("/people/"+c.bo+"/status"), obj{"status": to}).want(204) }
	batches := func(ids ...string) {
		c.send("head", "PATCH", c.at("/people/"+c.bo), obj{"name": "Bo Iyer", "birth_date": "2000-02-01", "batches": ids}).want(200)
	}
	want("2026-12-25", "2026-12-28")
	c.tick(4 * 24 * time.Hour)
	want("2026-12-25", "2026-12-28", "2027-01-25")
	batches(c.batchA)
	want("2026-12-25", "2026-12-28")
	batches(c.batchB)
	want("2026-12-25", "2026-12-28", "2027-01-25")
	status("archived")
	want("2026-12-25")
	c.tick(150 * 24 * time.Hour)
	status("active")
	want("2026-12-25", "2027-05-25", "2027-06-25")
	batches(c.batchA)
	c.tick(150 * 24 * time.Hour)
	batches(c.batchB)
	want("2026-12-25", "2027-05-25", "2027-06-28", "2027-09-28", "2027-10-25")
}

func TestExports(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.charge("monthly", 5, obj{"batch_id": c.batchA, "starts_on": "2026-12-01"})
	c.cricketMatch("official", c.asha).play("coach", []int{4, 4, 0, 0, 2, 0}, []int{6, 6})
	c.register(c.now, map[string]string{c.asha: "late"})
	for kind, want := range map[string][2]string{"students": {"A2", "Asha Patil"}, "fees": {"F2", "1500"}, "stats": {"D2", "10"}, "attendance": {"F2", "late"}} {
		c.send("coach", "POST", c.at("/exports/"+kind), nil).want(403)
		f, err := excelize.OpenReader(bytes.NewReader(c.send("head", "POST", c.at("/exports/"+kind), nil).want(200).Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := f.GetCellValue(f.GetSheetName(0), want[0]); err != nil || got != want[1] {
			t.Errorf("%s %s is %q, want %q", kind, want[0], got, want[1])
		}
	}
}
