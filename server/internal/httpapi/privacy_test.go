package httpapi

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/whynotramaa/howzat-app/server/internal/admin"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/notes"
	"github.com/whynotramaa/howzat-app/server/internal/privacy"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

func (c *club) keepNote(id, coach, about, text string, private bool) string {
	c.t.Helper()
	if err := c.Store.Tx(c.t.Context(), func(q *db.Queries) error {
		if _, err := q.InsertNote(c.t.Context(), db.InsertNoteParams{
			ID:         id,
			AcademyID:  c.id,
			CoachID:    coach,
			Sport:      "cricket",
			RecordedAt: store.Stamp(c.now),
		}); err != nil {
			return err
		}
		if err := q.SetNoteAudio(c.t.Context(), db.SetNoteAudioParams{AudioType: "audio/webm", ID: id, AcademyID: c.id}); err != nil {
			return err
		}
		if err := q.AddNoteRecipient(c.t.Context(), db.AddNoteRecipientParams{NoteID: id, PersonID: about, AcademyID: c.id}); err != nil {
			return err
		}
		return q.ConfirmNote(c.t.Context(), db.ConfirmNoteParams{
			Transcript:  text,
			Skill:       "footwork",
			Direction:   "good",
			IsPrivate:   private,
			ConfirmedAt: store.Stamp(c.now),
			ID:          id,
			AcademyID:   c.id,
		})
	}); err != nil {
		c.t.Fatal(err)
	}
	path := notes.Path(c.Config.DataDir, c.id, id)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("audio"), 0o600); err != nil {
		c.t.Fatal(err)
	}
	return path
}

func TestExportOwnData(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.keepNote("n1", c.coachB, c.bo, "Good footwork", false)
	c.keepNote("n2", c.coachB, c.bo, "Worried about attitude", true)
	c.keepNote("n3", c.coach, c.asha, "Asha only", false)
	body := c.send("bo", "POST", "/me/export", nil).want(200).Body.String()
	var out map[string][]map[string]any
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if out["Profile"][0]["Name"] != "Bo Iyer" || len(out["Coach notes"]) != 1 || out["Coach notes"][0]["Text"] != "Good footwork" {
		t.Fatalf("%s", body)
	}
	if strings.Contains(body, "attitude") || strings.Contains(body, "Asha") {
		t.Fatal("the export holds a private note or another person's data")
	}
	book, err := excelize.OpenReader(bytes.NewReader(c.send("bo", "POST", "/me/export?format=xlsx", nil).want(200).Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if name, err := book.GetCellValue("Profile", "A2"); err != nil || name != "Bo Iyer" {
		t.Fatalf("%q %v", name, err)
	}
	c.send("", "POST", "/me/export", nil).want(401)
}

func TestDeleteAccount(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	g := c.cricketMatch("official", c.bo)
	about := c.keepNote("n1", c.coachB, c.bo, "Good footwork", false)
	spoken := c.keepNote("n2", c.coachB, c.asha, "Asha is improving", false)

	leaving := into[privacy.Leaving](c.send("bo", "DELETE", "/me", nil))
	if leaving.DeleteAfter != store.Stamp(c.now.AddDate(0, 0, 14)) {
		t.Fatalf("%+v", leaving)
	}
	into[privacy.Leaving](c.send("bo", "POST", "/me/keep", nil))
	c.now = c.now.AddDate(0, 0, 15)
	c.Jobs.RunDue(t.Context())
	if len(c.deleted) != 0 {
		t.Fatal("a cancelled deletion still ran")
	}
	into[privacy.Leaving](c.send("bo", "DELETE", "/me", nil))
	c.now = c.now.AddDate(0, 0, 13)
	c.Jobs.RunDue(t.Context())
	if len(c.deleted) != 0 {
		t.Fatal("the account was deleted before 14 days")
	}
	c.now = c.now.AddDate(0, 0, 2)
	c.Jobs.RunDue(t.Context())
	if !slices.Equal(c.deleted, []string{"bo"}) {
		t.Fatalf("deleted %v", c.deleted)
	}
	person, err := c.Store.Q().GetPerson(t.Context(), c.bo)
	if err != nil || person.Name != "Former player" || person.BirthDate != "" || person.GuardianEmail != "" {
		t.Fatalf("%+v %v", person, err)
	}
	if _, err := os.Stat(about); !os.IsNotExist(err) {
		t.Fatal("audio about the person is still there")
	}
	if _, err := os.Stat(spoken); err != nil {
		t.Fatal("another player's audio was removed")
	}
	v := into[matches.View](c.send("head", "GET", "/matches/"+g.id, nil))
	if name := v.Setup.Lineups[0].Players[0].Name; name != "Former player" {
		t.Fatalf("the match still shows %q", name)
	}

	into[privacy.Leaving](c.send("coachb", "DELETE", "/me", nil))
	c.now = c.now.AddDate(0, 0, 15)
	c.Jobs.RunDue(t.Context())
	if _, err := os.Stat(spoken); !os.IsNotExist(err) {
		t.Fatal("the coach's voice is still stored")
	}
	kept, err := c.Store.Q().GetNote(t.Context(), db.GetNoteParams{ID: "n2", AcademyID: c.id})
	if err != nil || kept.Transcript != "Asha is improving" || kept.HasAudio {
		t.Fatalf("%+v %v", kept, err)
	}
}

func TestAdminPanel(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.keepNote("n1", c.coachB, c.bo, "Good footwork", false)
	c.join("root", "Rhea Root", "1980-01-01")
	for _, path := range []string{"/admin/status", "/admin/academies", "/admin/jobs", "/admin/problems"} {
		c.send("head", "GET", path, nil).want(403)
		c.send("", "GET", path, nil).want(401)
		c.send("root", "GET", path, nil).want(200)
	}
	all := into[[]admin.Academy](c.send("root", "GET", "/admin/academies", nil))
	if len(all) != 1 || all[0].Students != 2 || all[0].Coaches != 3 || all[0].Bytes != 5 || all[0].LastSync == "" {
		t.Fatalf("%+v", all)
	}
	status := into[admin.Status](c.send("root", "GET", "/admin/status", nil))
	if status.TotalBytes == 0 || len(status.Features) != 4 || status.Features[0].Enabled {
		t.Fatalf("%+v", status)
	}

	c.send("root", "POST", "/admin/academies/"+c.id+"/suspension", obj{"reason": " "}).wantCode(422, "reason_required")
	c.send("root", "POST", "/admin/academies/"+c.id+"/suspension", obj{"reason": "Unpaid"}).want(204)
	c.send("head", "GET", c.at("/people"), nil).wantCode(403, "academy_suspended")
	c.send("root", "DELETE", "/admin/academies/"+c.id+"/suspension", nil).want(204)
	c.send("head", "GET", c.at("/people"), nil).want(200)

	c.send("bo", "POST", "/problems", obj{"message": "Scores froze", "app_version": "1", "device": "Pixel", "sync_state": "2 waiting"}).want(204)
	c.send("bo", "POST", "/problems", obj{"message": " "}).want(422)
	found := into[[]db.ListProblemsRow](c.send("root", "GET", "/admin/problems", nil))
	if len(found) != 1 || found[0].Name != "Bo Iyer" || found[0].SyncState != "2 waiting" {
		t.Fatalf("%+v", found)
	}
	c.send("root", "POST", "/admin/problems/"+found[0].ID+"/close", nil).want(204)
	c.send("root", "POST", "/admin/problems/"+found[0].ID+"/close", nil).want(404)

	c.send("root", "POST", "/admin/views", obj{"person_id": c.head}).wantCode(422, "reason_required")
	c.send("root", "POST", "/admin/views", obj{"person_id": "nobody", "reason": "Help"}).want(404)
	c.send("head", "POST", "/admin/views", obj{"person_id": c.head, "reason": "Help"}).want(403)
	view := into[admin.ViewTicket](c.send("root", "POST", "/admin/views", obj{"person_id": c.head, "reason": "Help with fees"}))
	as := []string{"X-View-As", view.ID}
	c.send("root", "GET", c.at("/people"), nil).want(403)
	c.send("root", "GET", c.at("/people"), nil, as...).want(200)
	c.send("root", "POST", c.at("/batches"), obj{"name": "New"}, as...).want(403)
	c.send("outsider", "GET", c.at("/people"), nil, as...).want(403)
	if log := c.send("head", "GET", c.at("/audit"), nil).want(200).Body.String(); !strings.Contains(log, "admin.viewed_as") || !strings.Contains(log, "academy.suspended") {
		t.Fatal("admin access is missing from the academy's log")
	}
	c.send("root", "DELETE", "/admin/views", nil).want(204)
	c.send("root", "GET", c.at("/people"), nil, as...).want(403)
	view = into[admin.ViewTicket](c.send("root", "POST", "/admin/views", obj{"person_id": c.head, "reason": "Again"}))
	c.now = c.now.Add(31 * 60 * 1e9)
	c.send("root", "GET", c.at("/people"), nil, "X-View-As", view.ID).want(403)
}
