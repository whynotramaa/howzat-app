package backup

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/config"
	"github.com/whynotramaa/howzat-app/server/internal/jobs"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type shelf struct {
	objects map[string][]byte
	saved   map[string]time.Time
	now     func() time.Time
	puts    int
}

func (s *shelf) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=access/") {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	key := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/bucket"), "/")
	switch {
	case r.Method == http.MethodPut:
		body, _ := io.ReadAll(r.Body)
		s.objects[key], s.saved[key] = body, s.now()
		s.puts++
	case r.Method == http.MethodDelete:
		delete(s.objects, key)
		w.WriteHeader(http.StatusNoContent)
	case key != "":
		body, ok := s.objects[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(body)
	default:
		s.list(w, r)
	}
}

func (s *shelf) list(w http.ResponseWriter, r *http.Request) {
	var page struct {
		XMLName     xml.Name `xml:"ListBucketResult"`
		Contents    []Object
		IsTruncated bool
		Next        string `xml:"NextContinuationToken,omitempty"`
	}
	var keys []string
	for k := range s.objects {
		if strings.HasPrefix(k, r.URL.Query().Get("prefix")) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	from, _ := strconv.Atoi(r.URL.Query().Get("continuation-token"))
	for i := from; i < min(from+2, len(keys)); i++ {
		page.Contents = append(page.Contents, Object{Key: keys[i], Size: int64(len(s.objects[keys[i]])), LastModified: s.saved[keys[i]]})
	}
	if from+2 < len(keys) {
		page.IsTruncated, page.Next = true, strconv.Itoa(from+2)
	}
	_ = xml.NewEncoder(w).Encode(page)
}

func TestSeal(t *testing.T) {
	public, private, err := NewKeys()
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{0, 1, chunkSize - 1, chunkSize, chunkSize + 1, 2 * chunkSize} {
		plain := bytes.Repeat([]byte("k"), size)
		var sealed, opened bytes.Buffer
		if err := Seal(&sealed, bytes.NewReader(plain), public); err != nil {
			t.Fatal(err)
		}
		whole := slices.Clone(sealed.Bytes())
		if err := Unseal(&opened, &sealed, private); err != nil || !bytes.Equal(opened.Bytes(), plain) {
			t.Fatalf("size %d: %v", size, err)
		}
		for name, bad := range map[string][]byte{
			"cut":         whole[:len(whole)-1],
			"header only": whole[:36],
			"changed":     append(slices.Clone(whole[:len(whole)-1]), whole[len(whole)-1]^1),
		} {
			if err := Unseal(io.Discard, bytes.NewReader(bad), private); !errors.Is(err, ErrDamaged) {
				t.Fatalf("size %d, %s: got %v", size, name, err)
			}
		}
	}
	var sealed bytes.Buffer
	if err := Seal(&sealed, bytes.NewReader(make([]byte, chunkSize+5)), public); err != nil {
		t.Fatal(err)
	}
	shorter := sealed.Bytes()[:36+4+chunkSize+16]
	if err := Unseal(io.Discard, bytes.NewReader(shorter), private); !errors.Is(err, ErrDamaged) {
		t.Fatalf("a missing last chunk gave %v", err)
	}
	_, other, _ := NewKeys()
	if err := Unseal(io.Discard, &sealed, other); !errors.Is(err, ErrDamaged) {
		t.Fatalf("another key gave %v", err)
	}
}

func TestExpired(t *testing.T) {
	start := time.Date(2026, 12, 27, 3, 0, 0, 0, time.UTC)
	var keys []string
	for i := range 60 {
		keys = append(keys, copies+start.AddDate(0, 0, -i).Format(stampForm)+ending)
	}
	keys = append(keys, copies+start.Add(-time.Hour).Format(stampForm)+ending, copies+"notes.txt")
	gone := Expired(slices.Clone(keys))
	var kept []string
	for _, k := range keys {
		if !slices.Contains(gone, k) {
			kept = append(kept, strings.TrimPrefix(k, copies)[:8])
		}
	}
	want := []string{"20261227", "20261226", "20261225", "20261224", "20261223", "20261222", "20261221", "20261220", "20261213", "20261206", "notes.tx"}
	if !slices.Equal(kept, want) {
		t.Fatalf("kept %v", kept)
	}
}

func TestBackupAndRestore(t *testing.T) {
	ctx, now := t.Context(), time.Now().UTC().Truncate(time.Second)
	clock := func() time.Time { return now }
	public, private, err := NewKeys()
	if err != nil {
		t.Fatal(err)
	}
	remote := &shelf{objects: map[string][]byte{}, saved: map[string]time.Time{}, now: clock}
	server := httptest.NewServer(remote)
	defer server.Close()
	vars := map[string]string{
		"DATA_DIR":           t.TempDir(),
		"BETTER_AUTH_SECRET": "s",
		"BACKUP_ENDPOINT":    server.URL,
		"BACKUP_BUCKET":      "bucket",
		"BACKUP_ACCESS_KEY":  "access",
		"BACKUP_SECRET_KEY":  "secret",
		"BACKUP_PUBLIC_KEY":  public,
	}
	get := func(k string) string { return vars[k] }
	cfg, err := config.Load(get)
	if err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(ctx, cfg.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	log := slog.New(slog.DiscardHandler)
	d := app.Deps{Config: cfg, Store: s, Jobs: jobs.New(s, log, clock), Log: log, Now: clock}
	if err := Register(d); err != nil {
		t.Fatal(err)
	}
	accounts, err := store.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := accounts.CopyTo(ctx, filepath.Join(cfg.DataDir, "auth.db")); err != nil {
		t.Fatal(err)
	}
	_ = accounts.Close()
	if err := s.Tx(ctx, func(q *db.Queries) error {
		return q.InsertPerson(ctx, db.InsertPersonParams{ID: "p1", Name: "Asha Patil", CreatedAt: store.Stamp(now)})
	}); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(cfg.DataDir, "audio", "a1", "n1")
	if err := os.MkdirAll(filepath.Dir(note), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(note, []byte("spoken words"), 0o600); err != nil {
		t.Fatal(err)
	}
	past := now.Add(-time.Minute)
	if err := os.Chtimes(note, past, past); err != nil {
		t.Fatal(err)
	}
	run := func() Status {
		t.Helper()
		d.Jobs.RunDue(ctx)
		status, err := StatusOf(ctx, s.Q())
		if err != nil || status.Problem != "" || status.Last != store.Stamp(now) {
			t.Fatalf("%+v %v", status, err)
		}
		return status
	}
	run()
	for key, body := range remote.objects {
		if bytes.Contains(body, []byte("spoken words")) || bytes.Contains(body, []byte("Asha")) {
			t.Fatalf("%s is readable in storage", key)
		}
	}
	b, err := OpenBucket(get)
	if err != nil {
		t.Fatal(err)
	}
	to := t.TempDir()
	if _, err := Restore(ctx, b, private, to, ""); err != nil {
		t.Fatal(err)
	}
	back, err := store.Open(ctx, to)
	if err != nil {
		t.Fatal(err)
	}
	defer back.Close()
	if p, err := back.Q().GetPerson(ctx, "p1"); err != nil || p.Name != "Asha Patil" {
		t.Fatalf("%+v %v", p, err)
	}
	if body, err := os.ReadFile(filepath.Join(to, "audio", "a1", "n1")); err != nil || string(body) != "spoken words" {
		t.Fatalf("%q %v", body, err)
	}
	if _, err := os.Stat(filepath.Join(to, "auth.db")); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(ctx, b, private, to, ""); !errors.Is(err, ErrInUse) {
		t.Fatalf("restoring over data gave %v", err)
	}
	if _, err := Restore(ctx, b, private, t.TempDir(), "20200101T000000Z"); err == nil {
		t.Fatal("restored a copy that doesn't exist")
	}

	puts := remote.puts
	now = now.AddDate(0, 0, 1)
	run()
	if remote.puts != puts+1 {
		t.Fatalf("an unchanged file was uploaded again: %d uploads", remote.puts-puts)
	}
	if err := os.Remove(note); err != nil {
		t.Fatal(err)
	}
	const stored = files + "audio/a1/n1" + ending
	now = now.AddDate(0, 0, 1)
	run()
	if _, ok := remote.objects[stored]; !ok {
		t.Fatal("a removed file left the backup too early")
	}
	now = now.AddDate(0, 0, 29)
	run()
	if _, ok := remote.objects[stored]; ok {
		t.Fatal("a removed file stayed in the backup")
	}

	server.Close()
	now = now.AddDate(0, 0, 1)
	d.Jobs.RunDue(context.WithoutCancel(ctx))
	if status, err := StatusOf(ctx, s.Q()); err != nil || status.Problem == "" {
		t.Fatalf("a failed backup went unnoticed: %+v %v", status, err)
	}
}

func TestRegion(t *testing.T) {
	for host, want := range map[string]string{
		"s3.ap-south-1.amazonaws.com": "ap-south-1", "s3.us-west-004.backblazeb2.com": "us-west-004", "abc.r2.cloudflarestorage.com": "auto", "s3.amazonaws.com": usual, "127.0.0.1": usual, "storage.example.com": usual,
	} {
		if got := regionOf(host); got != want {
			t.Errorf("%s gave %s", host, got)
		}
	}
}
