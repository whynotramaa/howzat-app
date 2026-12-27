package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type Priority int

const (
	Security Priority = iota
	Consent
	Invite
	Reports
)

const (
	perDay     = 100
	perMonth   = 3000
	emailTries = 5
)

type Email struct {
	Academy  string
	Priority Priority
	To       string
	Subject  string
	Body     string
	Code     string
	Link     string
}

type Mailer struct {
	key    string
	from   string
	url    string
	client *http.Client
}

func NewMailer(key, from string) *Mailer {
	return &Mailer{key: key, from: from, url: "https://api.resend.com/emails", client: &http.Client{Timeout: 15 * time.Second}}
}

func (n *Service) QueueEmail(ctx context.Context, q *db.Queries, e Email) error {
	now := store.Stamp(n.now())
	if err := q.QueueEmail(ctx, db.QueueEmailParams{
		ID: uuid.NewV7().String(), AcademyID: e.Academy, Priority: int(e.Priority), Recipient: e.To,
		Subject: e.Subject, Body: e.Body, Code: e.Code, Link: e.Link, DueAt: now, CreatedAt: now,
	}); err != nil {
		return err
	}
	return n.jobs.Add(ctx, q, "email", "waiting", struct{}{}, n.now())
}

func (n *Service) MailReady() bool { return n.mail != nil }

func (n *Service) sendEmails(ctx context.Context) error {
	if n.mail == nil {
		return nil
	}
	now := n.now().UTC()
	q := n.store.Q()
	today, err := q.CountEmailsSince(ctx, now.Format(store.Day))
	if err != nil {
		return err
	}
	month, err := q.CountEmailsSince(ctx, now.Format("2006-01"))
	if err != nil {
		return err
	}
	room := min(perDay-int(today), perMonth-int(month))
	if room <= 0 {
		return nil
	}
	due, err := q.NextEmails(ctx, db.NextEmailsParams{DueAt: store.Stamp(now), Limit: int64(room)})
	if err != nil {
		return err
	}
	for _, e := range due {
		settle := db.SettleEmailParams{ID: e.ID, Status: "sent", SentAt: store.Stamp(now), DueAt: e.DueAt}
		if err := n.mail.send(ctx, e); err != nil {
			n.log.Error("email failed", "id", e.ID, "error", err)
			settle = db.SettleEmailParams{ID: e.ID, Status: "queued", DueAt: store.Stamp(now.Add(time.Duration(1<<e.Attempts) * time.Minute)), Problem: err.Error()}
			if e.Attempts+1 >= emailTries {
				settle.Status = "failed"
			}
		}
		if err := n.store.Tx(ctx, func(q *db.Queries) error { return q.SettleEmail(ctx, settle) }); err != nil {
			return err
		}
	}
	return nil
}

var letter = template.Must(template.New("letter").Parse(`<div style="max-width:440px;margin:0 auto;padding:32px 20px;font:16px/24px system-ui,sans-serif;color:#14181f">
<p style="margin:0 0 24px;font-weight:700">howzat</p>
<p style="margin:0 0 24px">{{.Body}}</p>
{{if .Code}}<p style="margin:0 0 24px;padding:20px;border-radius:16px;background:#f2f4f6;text-align:center;font:700 32px/40px ui-monospace,monospace;letter-spacing:6px">{{.Code}}</p>{{end}}
{{if .Link}}<p style="margin:0"><a href="{{.Link}}" style="color:#14181f">Open in a browser</a></p>{{end}}
</div>`))

func compose(e db.EmailQueue) (text, page string, err error) {
	text = e.Body
	for _, extra := range []string{e.Code, e.Link} {
		if extra != "" {
			text += "\n\n" + extra
		}
	}
	var out strings.Builder
	err = letter.Execute(&out, e)
	return text, out.String(), err
}

func (m *Mailer) send(ctx context.Context, e db.EmailQueue) error {
	text, page, err := compose(e)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"from": m.from, "to": []string{e.Recipient}, "subject": e.Subject, "text": text, "html": page})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", e.ID)
	res, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("email service returned %d", res.StatusCode)
	}
	return nil
}
