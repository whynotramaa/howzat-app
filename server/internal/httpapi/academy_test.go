package httpapi

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/whynotramaa/howzat-app/server/internal/academy"
	"github.com/whynotramaa/howzat-app/server/internal/identity"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

func emailsDue(w *world) db.NextEmailsParams {
	return db.NextEmailsParams{DueAt: store.Stamp(w.now), Limit: 100}
}

func workbook(t *testing.T, rows ...[]any) []byte {
	t.Helper()
	f := excelize.NewFile()
	head := []any{"Name", "Date of birth", "Role", "Batch", "Guardian name", "Guardian email"}
	for i, row := range append([][]any{head}, rows...) {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow("Sheet1", cell, &row); err != nil {
			t.Fatal(err)
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImportIsSafeToRepeatAndUndo(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	file := workbook(t,
		[]any{"Dev Rao", "2012-03-04", "Bowler", "under 14", "Ravi Rao", "ravi@example.com"},
		[]any{"Esha Sen", time.Date(2011, 7, 9, 0, 0, 0, 0, time.UTC), "", "", "", ""},
		[]any{"Asha Patil", "31/05/2013", "", "", "", ""},
		[]any{"No Batch", "2012-01-01", "", "Nowhere", "", ""},
	)
	checks := into[[]academy.ImportCheck](c.send("head", "POST", c.at("/imports/preview"), file))
	if len(checks) != 4 || len(checks[0].Problems) != 0 || checks[1].BirthDate != "2011-07-09" || !checks[2].Duplicate || len(checks[3].Problems) != 1 {
		t.Fatalf("got %+v", checks)
	}
	rows := []academy.ImportRow{checks[0].ImportRow, checks[1].ImportRow, checks[2].ImportRow}
	first := into[academy.ImportResult](c.send("head", "POST", c.at("/imports"), obj{"rows": rows}))
	if first.Added != 2 || first.Skipped != 1 {
		t.Fatalf("first import %+v", first)
	}
	if again := into[academy.ImportResult](c.send("head", "POST", c.at("/imports"), obj{"rows": rows})); again.Added != 0 {
		t.Fatalf("second import added %d", again.Added)
	}
	c.send("head", "POST", c.at("/imports/"+first.ID+"/undo"), nil).want(200)
	if left := into[[]academy.StudentRow](c.send("head", "GET", c.at("/people"), nil)); len(left) != 2 {
		t.Fatalf("%d students after undo", len(left))
	}
	c.send("head", "POST", c.at("/imports/"+first.ID+"/undo"), nil).wantCode(409, "too_late")
	third := into[academy.ImportResult](c.send("head", "POST", c.at("/imports"), obj{"rows": rows}))
	c.now = c.now.Add(25 * time.Hour)
	c.send("head", "POST", c.at("/imports/"+third.ID+"/undo"), nil).wantCode(409, "too_late")
}

func TestJoinByCode(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	code := into[db.Academy](c.send("head", "GET", c.at(""), nil)).JoinCode
	if a := into[db.Academy](c.send("coach", "GET", c.at(""), nil)); a.JoinCode != "" {
		t.Error("coach can read the join code")
	}
	c.send("outsider", "POST", "/join", obj{"code": code, "batch_id": c.batchA}).want(200)
	c.send("outsider", "POST", "/join", obj{"code": code, "batch_id": c.batchA}).want(200)
	if other := into[[]db.ListJoinRequestsRow](c.send("coachb", "GET", c.at("/join-requests"), nil)); len(other) != 0 {
		t.Fatalf("other coach sees %d requests", len(other))
	}
	reqs := into[[]db.ListJoinRequestsRow](c.send("coach", "GET", c.at("/join-requests"), nil))
	if len(reqs) != 1 {
		t.Fatalf("got %d requests", len(reqs))
	}
	c.send("coachb", "POST", c.at("/join-requests/"+reqs[0].ID+"/approve"), obj{}).want(403)
	c.send("coach", "POST", c.at("/join-requests/"+reqs[0].ID+"/approve"), obj{}).want(200)
	c.send("coach", "POST", c.at("/join-requests/"+reqs[0].ID+"/approve"), obj{}).wantCode(409, "already_decided")
	c.send("outsider", "GET", c.at("/batches"), nil).want(200)
	if me := into[identity.Me](c.send("outsider", "GET", "/me", nil)); me.Unread != 1 {
		t.Errorf("%d unread", me.Unread)
	}
}

func TestInviteWorksOnceAndExpires(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	token := func() string {
		code := into[academy.InviteLink](c.send("head", "POST", c.at("/invites"), obj{"batches": []string{c.batchA}})).Code
		return strings.ToLower(code[:4] + "-" + code[4:])
	}
	once := token()
	c.send("outsider", "POST", "/invites/"+once, nil).want(200)
	c.send("bo", "POST", "/invites/"+once, nil).wantCode(409, "invite_used")
	late := token()
	c.now = c.now.Add(8 * 24 * time.Hour)
	c.send("bo", "POST", "/invites/"+late, nil).wantCode(409, "invite_used")
}

func TestSeriesSkipsHolidaysAndKeepsLocalTime(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.send("head", "POST", c.at("/holidays"), obj{"day": "2026-12-25", "name": "Christmas"}).want(200)
	c.send("head", "POST", c.at("/series"), obj{
		"batch_id":   c.batchA,
		"weekdays":   []int{5},
		"start_time": "06:30",
		"end_time":   "08:00",
		"starts_on":  "2026-12-22",
	}).want(200)
	rng := "?from=2026-12-22T00:00:00Z&to=2027-02-10T00:00:00Z"
	got := into[[]schedule.SessionView](c.send("coach", "GET", c.at("/sessions"+rng), nil))
	if len(got) != 6 || got[0].StartsAt != "2027-01-01T01:00:00Z" {
		t.Fatalf("got %d sessions, first %+v", len(got), got[0])
	}
	if other := into[[]schedule.SessionView](c.send("coachb", "GET", c.at("/sessions"+rng), nil)); len(other) != 0 {
		t.Fatalf("other coach sees %d", len(other))
	}
	c.send("head", "POST", c.at("/holidays"), obj{"day": "2027-01-01", "name": "New Year"}).want(200)
	c.consent(c.asha)
	after := into[[]schedule.SessionView](c.send("asha", "GET", c.at("/sessions"+rng), nil))
	if after[0].Status != "cancelled" || after[0].CancelReason != "New Year" {
		t.Fatalf("got %+v", after[0])
	}
}

func (c *club) session(batch string, start time.Time) string {
	c.t.Helper()
	return into[db.Session](c.send("head", "POST", c.at("/sessions"), obj{
		"batch_id":  batch,
		"title":     "Nets",
		"starts_at": start,
		"ends_at":   start.Add(time.Hour),
	})).ID
}

func TestAttendanceWindow(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	id := c.session(c.batchA, c.now)
	path := c.at("/sessions/" + id + "/attendance")
	if v := into[schedule.RegisterView](c.send("coach", "GET", path, nil)); v.Taken || v.Marks[0].Status != "present" {
		t.Fatalf("got %+v", v)
	}
	c.send("coachb", "PUT", path, obj{"marks": obj{c.asha: "absent"}}).want(403)
	c.send("coach", "PUT", path, obj{"marks": obj{c.outsider: "absent"}}).wantCode(422, "not_a_student")
	c.send("coach", "PUT", path, obj{"marks": obj{c.asha: "late"}}).want(200)
	c.now = c.now.Add(8 * 24 * time.Hour)
	c.send("coach", "PUT", path, obj{"marks": obj{c.asha: "absent"}}).wantCode(409, "too_late")
	c.send("head", "PUT", path, obj{"marks": obj{c.asha: "absent"}}).want(200)
	v := into[schedule.AttendanceView](c.send("coach", "GET", c.at("/people/"+c.asha+"/attendance?month=2026-12"), nil))
	if v.Total != 1 || v.Percent == nil || *v.Percent != 0 {
		t.Fatalf("got %+v", v)
	}
}

func TestRemindersGoOutOnceAndNeverLate(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	soon := c.session(c.batchB, c.now.Add(3*time.Hour))
	tick := func() { c.Jobs.RunDue(t.Context()) }
	count := func(person string) (n int) {
		rows, err := c.Store.Q().ListNotifications(t.Context(), db.ListNotificationsParams{PersonID: person, Most: 100})
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if r.Kind == "reminder" {
				n++
			}
		}
		return n
	}
	tick()
	if count(c.bo) != 0 {
		t.Fatal("reminded too early")
	}
	c.now = c.now.Add(61 * time.Minute)
	tick()
	c.now = c.now.Add(61 * time.Second)
	tick()
	if count(c.bo) != 1 || count(c.coachB) != 1 || count(c.asha) != 0 {
		t.Fatalf("reminders: %d %d %d for %s", count(c.bo), count(c.coachB), count(c.asha), soon)
	}
	c.session(c.batchB, c.now.Add(-time.Minute))
	c.now = c.now.Add(61 * time.Second)
	tick()
	if count(c.bo) != 1 {
		t.Fatal("reminded after the start")
	}
}

func TestMergeKeepsHistoryAndCanBeUndone(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	solo := c.join("solo", "Sam Solo", "1999-01-01")
	code := into[db.Academy](c.send("head", "GET", c.at(""), nil)).JoinCode
	other := into[db.Academy](c.send("outsider", "POST", "/academies", obj{
		"name":     "Lions",
		"city":     "Pune",
		"sport":    "cricket",
		"timezone": "Asia/Kolkata",
		"currency": "INR",
	}))
	_ = code
	c.send("solo", "POST", "/join", obj{"code": other.JoinCode}).want(200)
	req := into[[]db.ListJoinRequestsRow](c.send("outsider", "GET", "/academies/"+other.ID+"/join-requests", nil))[0]
	c.send("outsider", "POST", "/academies/"+other.ID+"/join-requests/"+req.ID+"/approve", obj{}).want(200)

	student := into[academy.StudentView](c.send("head", "POST", c.at("/people"), obj{"name": "Sam Solo", "birth_date": "1999-01-01"}))
	claim := into[academy.ClaimCode](c.send("head", "POST", c.at("/people/"+student.ID+"/claim-code"), nil)).Code
	if got := into[identity.ClaimResult](c.send("solo", "POST", "/claims", obj{"code": claim})); got.Status != "merge_requested" {
		t.Fatalf("got %+v", got)
	}
	merge := into[[]db.ListMergesRow](c.send("head", "GET", c.at("/merges"), nil))[0]
	c.send("head", "POST", c.at("/merges/"+merge.ID+"/confirm"), nil).want(200)
	me := into[identity.Me](c.send("solo", "GET", "/me", nil))
	if me.Person.ID != student.ID || len(me.Academies) != 2 {
		t.Fatalf("after merge: %+v", me)
	}
	c.send("head", "POST", c.at("/merges/"+merge.ID+"/undo"), nil).want(200)
	me = into[identity.Me](c.send("solo", "GET", "/me", nil))
	if me.Person.ID != solo || len(me.Academies) != 1 {
		t.Fatalf("after undo: %+v", me)
	}
}

func TestIdempotencyKeyReturnsTheFirstResult(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	send := func(name string) reply {
		return c.send("head", "POST", c.at("/batches"), obj{"name": name}, "Idempotency-Key", "k1")
	}
	first, second := into[db.Batch](send("Juniors")), into[db.Batch](send("Juniors"))
	if first.ID != second.ID {
		t.Fatal("the batch was created twice")
	}
	send("Other").wantCode(409, "key_reused")
}

func TestLogsAreAppendOnly(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	for _, stmt := range []string{"UPDATE audit_log SET actor = 'x'", "DELETE FROM audit_log"} {
		if err := c.Store.Exec(t.Context(), stmt); err == nil {
			t.Errorf("%s was allowed", stmt)
		}
	}
}

func TestIdempotencyKeyRemembersAnEmptyAnswer(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	batch := into[db.Batch](c.send("head", "POST", c.at("/batches"), obj{"name": "Juniors"}))
	for range 2 {
		if got := c.send("head", "DELETE", c.at("/batches/"+batch.ID), nil, "Idempotency-Key", "gone"); got.Code != http.StatusNoContent || got.Body.Len() > 0 {
			t.Fatalf("got %d: %s", got.Code, got.Body)
		}
	}
	if _, err := c.Store.Q().GetIdempotency(t.Context(), db.GetIdempotencyParams{UserID: "head", Key: "gone"}); err != nil {
		t.Fatalf("the answer was not kept: %v", err)
	}
}
