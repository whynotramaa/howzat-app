package httpapi

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/academy"
	"github.com/whynotramaa/howzat-app/server/internal/identity"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

var placeholder = regexp.MustCompile(`\{[a-z]+\}`)

func TestAcademyRoutesRejectOutsidersAndLowerRoles(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	for _, r := range c.Routes {
		if r.Role == "" {
			continue
		}
		method, path, _ := strings.Cut(r.Pattern, " ")
		path = placeholder.ReplaceAllString(strings.Replace(path, "{academy}", c.id, 1), "x")
		denied := []string{"outsider"}
		if r.Role != web.Player {
			denied = append(denied, "bo")
		}
		if r.Role == web.Head {
			denied = append(denied, "coach")
		}
		for _, user := range denied {
			if got := c.send(user, method, path, obj{}); got.Code != http.StatusForbidden {
				t.Errorf("%s as %s got %d", r.Pattern, user, got.Code)
			}
		}
		if got := c.send("", method, path, obj{}); got.Code != http.StatusUnauthorized {
			t.Errorf("%s signed out got %d", r.Pattern, got.Code)
		}
	}
}

func TestCoachesSeeTheirOwnBatchesOnly(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	if rows := into[[]academy.StudentRow](c.send("coach", "GET", c.at("/people"), nil)); len(rows) != 1 || rows[0].ID != c.asha {
		t.Fatalf("coach sees %+v", rows)
	}
	if rows := into[[]academy.StudentRow](c.send("head", "GET", c.at("/people"), nil)); len(rows) != 2 {
		t.Fatalf("head sees %+v", rows)
	}
	c.send("coach", "GET", c.at("/people/"+c.asha), nil).want(200)
	c.send("coach", "GET", c.at("/people/"+c.bo), nil).want(403)
	c.send("coach", "GET", c.at("/batches/"+c.batchB+"/members"), nil).want(403)
	c.send("bo", "GET", c.at("/people/"+c.asha), nil).want(403)
	c.send("bo", "GET", c.at("/people/"+c.bo), nil).want(200)
	if v := into[academy.StudentView](c.send("coach", "GET", c.at("/people/"+c.asha), nil)); v.GuardianEmail != "" {
		t.Error("coach can read the guardian's email")
	}
}

func TestRemovedCoachLosesAccessAtOnce(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.send("head", "DELETE", c.at("/coaches/"+c.coach), nil).want(204)
	c.send("coach", "GET", c.at("/people"), nil).want(403)
}

func TestMinorWaitsForConsent(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.send("asha", "GET", c.at("/batches"), nil).wantCode(403, "consent_required")
	c.consent(c.asha)
	c.send("asha", "GET", c.at("/batches"), nil).want(200)
	c.send("head", "PUT", c.at("/people/"+c.asha+"/consent"), obj{"granted": false}).want(200)
	c.send("asha", "GET", c.at("/batches"), nil).wantCode(403, "consent_required")
}

func TestGuardianApprovesByEmailedLink(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.send("kid", "PATCH", "/me", obj{
		"name":           "Kit Young",
		"birth_date":     "2014-01-01",
		"guardian_name":  "Gita Young",
		"guardian_email": "gita@example.com",
	}).want(200)
	w.send("kid", "POST", "/me/consent", obj{}).want(200)
	mail, err := w.Store.Q().NextEmails(t.Context(), emailsDue(w))
	if err != nil || len(mail) != 1 || mail[0].Recipient != "gita@example.com" {
		t.Fatalf("got %+v %v", mail, err)
	}
	token := mail[0].Link[strings.LastIndex(mail[0].Link, "/")+1:]
	if got := into[identity.ConsentRequest](w.send("", "GET", "/consents/"+token, nil)); got.Player != "Kit" || got.Status != "pending" {
		t.Fatalf("got %+v", got)
	}
	w.send("", "POST", "/consents/"+token, obj{"approve": true, "guardian": "Gita Young"}).want(200)
	if me := into[identity.Me](w.send("kid", "GET", "/me", nil)); me.Consent != "granted" {
		t.Fatalf("consent is %q", me.Consent)
	}
	w.send("kid", "PATCH", "/me", obj{"birth_date": "1990-01-01"}).wantCode(422, "birth_date_locked")
	w.send("", "POST", "/consents/"+token, obj{"approve": false, "guardian": "Gita Young"}).want(200)
	w.send("kid", "POST", "/join", obj{"code": "ABCDEF"}).wantCode(403, "consent_required")
}

func TestGuardianCodeApprovesOnThePlayersPhone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.send("kid", "PATCH", "/me", obj{
		"name": "Kit Young", "birth_date": "2014-01-01", "guardian_name": "Gita Young", "guardian_email": "gita@example.com",
	}).want(200)
	send := func() string {
		w.now = w.now.Add(time.Minute)
		w.send("kid", "POST", "/me/consent", obj{}).want(200)
		mail, err := w.Store.Q().NextEmails(t.Context(), emailsDue(w))
		if err != nil || len(mail) == 0 {
			t.Fatalf("got %+v %v", mail, err)
		}
		return mail[len(mail)-1].Code
	}
	try := func(code string) reply { return w.send("kid", "POST", "/me/consent/code", obj{"code": code}) }
	old := send()
	for range 5 {
		try("nope").wantCode(422, "bad_code")
	}
	try(old).wantCode(422, "code_expired")
	fresh := send()
	try(old).wantCode(422, "bad_code")
	if me := into[identity.Me](try(fresh)); me.Consent != "granted" {
		t.Fatalf("consent is %q", me.Consent)
	}
	try(fresh).wantCode(422, "code_expired")
}

func TestSuspendedAcademyIsClosed(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	if err := c.Store.Exec(t.Context(), "UPDATE academy SET suspended_at = 'now', suspended_reason = 'Checks.' WHERE id = ?", c.id); err != nil {
		t.Fatal(err)
	}
	c.send("head", "GET", c.at(""), nil).wantCode(403, "academy_suspended")
}

func TestRequestLimits(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	last := 0
	for range 31 {
		last = w.send("", "GET", "/join/ABCDEF", nil).Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("got %d after 31 tries", last)
	}
	w.now = w.now.Add(61e9)
	w.send("", "GET", "/join/ABCDEF", nil).wantCode(422, "bad_code")
}

func TestMembersSeePlayingRolesInTheirAcademyOnly(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.send("bo", "PUT", "/me/sports/cricket", obj{"role": "bowler", "attributes": obj{}}).want(200)
	c.send("outsider", "PUT", "/me/sports/cricket", obj{"role": "keeper", "attributes": obj{}}).want(200)
	roles := into[map[string]string](c.send("coach", "GET", c.at("/roles"), nil))
	if len(roles) != 1 || roles[c.bo] != "bowler" {
		t.Fatalf("roles %+v", roles)
	}
	c.send("bo", "GET", c.at("/roles"), nil).want(200)
	c.send("outsider", "GET", c.at("/roles"), nil).want(403)
}
