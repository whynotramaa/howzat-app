package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const (
	Job = "backup"

	copies    = "copies/"
	files     = "files/"
	ending    = ".sealed"
	stampForm = "20060102T150405Z"

	keepDays  = 7
	keepWeeks = 4
	goneFor   = 28 * 24 * time.Hour

	lastKey    = "backup_last"
	problemKey = "backup_problem"
	goneKey    = "backup_gone"
)

var folders = []string{"audio", "logos"}

type Status struct {
	Last    string `json:"last"`
	Problem string `json:"problem"`
}

type Service struct {
	app.Deps
	bucket *Bucket
	key    string
}

func Open(d app.Deps) (*Service, error) {
	s := &Service{Deps: d}
	if !d.Config.Has("backup") {
		return s, nil
	}
	get := func(k string) string { return d.Config.Secrets[k] }
	bucket, err := NewBucket(get, d.Now)
	if err != nil {
		return nil, err
	}
	if _, err := publicKey(get("BACKUP_PUBLIC_KEY")); err != nil {
		return nil, err
	}
	s.bucket, s.key = bucket, get("BACKUP_PUBLIC_KEY")
	return s, nil
}

func Register(d app.Deps) error {
	s, err := Open(d)
	if err != nil {
		return err
	}
	if s.bucket != nil {
		d.Jobs.Every("backup", 24*time.Hour, func(ctx context.Context) error {
			return d.Store.Tx(ctx, func(q *db.Queries) error { return Ask(ctx, d, q) })
		})
	}
	d.Jobs.On(Job, 6, func(ctx context.Context, _ raw.JSON) error { return s.Run(ctx) }, nil)
	return nil
}

func Ask(ctx context.Context, d app.Deps, q *db.Queries) error {
	return d.Jobs.Add(ctx, q, Job, "all", struct{}{}, d.Now())
}

func StatusOf(ctx context.Context, q *db.Queries) (out Status, err error) {
	for key, dst := range map[string]*string{lastKey: &out.Last, problemKey: &out.Problem} {
		if *dst, err = q.GetState(ctx, key); err != nil && !store.Missing(err) {
			return out, err
		}
	}
	return out, nil
}

func (s *Service) Run(ctx context.Context) error {
	if s.bucket == nil {
		return nil
	}
	err := s.run(ctx)
	state := map[string]string{problemKey: ""}
	if err == nil {
		state[lastKey] = store.Stamp(s.Now())
	} else {
		state[problemKey] = err.Error()
	}
	return errors.Join(err, s.Store.Tx(ctx, func(q *db.Queries) error {
		for key, value := range state {
			if err := q.SetState(ctx, db.SetStateParams{Key: key, Value: value}); err != nil {
				return err
			}
		}
		return nil
	}))
}

func (s *Service) run(ctx context.Context) error {
	work, err := os.MkdirTemp(s.Config.DataDir, ".backup-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := s.databases(ctx, work); err != nil {
		return err
	}
	if err := s.syncFiles(ctx, work); err != nil {
		return err
	}
	return s.prune(ctx)
}

func (s *Service) databases(ctx context.Context, work string) error {
	names := []string{"app.db"}
	if err := s.Store.CopyTo(ctx, filepath.Join(work, "app.db")); err != nil {
		return err
	}
	accounts := filepath.Join(s.Config.DataDir, "auth.db")
	if _, err := os.Stat(accounts); err == nil {
		if err := copyDatabase(ctx, accounts, filepath.Join(work, "auth.db")); err != nil {
			return err
		}
		names = append(names, "auth.db")
	}
	bundle := filepath.Join(work, "bundle")
	if err := pack(bundle, work, names); err != nil {
		return err
	}
	return s.upload(ctx, work, bundle, copies+s.Now().UTC().Format(stampForm)+ending)
}

func copyDatabase(ctx context.Context, from, to string) error {
	d, err := sql.Open("sqlite", "file:"+from+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	_, err = d.ExecContext(ctx, "VACUUM INTO ?", to)
	return errors.Join(err, d.Close())
}

func pack(target, dir string, names []string) error {
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	zipped := gzip.NewWriter(out)
	archive := tar.NewWriter(zipped)
	for _, name := range names {
		if err := addFile(archive, filepath.Join(dir, name), name); err != nil {
			return errors.Join(err, out.Close())
		}
	}
	return errors.Join(archive.Close(), zipped.Close(), out.Close())
}

func addFile(archive *tar.Writer, path, name string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: info.Size(), ModTime: info.ModTime()}); err != nil {
		return err
	}
	_, err = io.Copy(archive, f)
	return err
}

func (s *Service) upload(ctx context.Context, work, path, key string) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	sealed, err := os.CreateTemp(work, "sealed-*")
	if err != nil {
		return err
	}
	defer os.Remove(sealed.Name())
	if err := errors.Join(Seal(sealed, in, s.key), sealed.Close()); err != nil {
		return err
	}
	return s.bucket.Put(ctx, key, sealed.Name())
}

func (s *Service) syncFiles(ctx context.Context, work string) error {
	stored, err := s.bucket.List(ctx, files)
	if err != nil {
		return err
	}
	remote := map[string]time.Time{}
	for _, o := range stored {
		remote[o.Key] = o.LastModified
	}
	for _, folder := range folders {
		root := filepath.Join(s.Config.DataDir, folder)
		if err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil || d.IsDir() {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			local, err := filepath.Rel(s.Config.DataDir, path)
			if err != nil {
				return err
			}
			key := files + filepath.ToSlash(local) + ending
			at, saved := remote[key]
			delete(remote, key)
			if saved && !info.ModTime().After(at) {
				return nil
			}
			return s.upload(ctx, work, path, key)
		}); err != nil {
			return err
		}
	}
	return s.forget(ctx, remote)
}

func (s *Service) forget(ctx context.Context, removed map[string]time.Time) error {
	gone := map[string]time.Time{}
	saved, err := s.Store.Q().GetState(ctx, goneKey)
	if err != nil && !store.Missing(err) {
		return err
	}
	if saved != "" {
		if err := json.Unmarshal([]byte(saved), &gone); err != nil {
			return err
		}
	}
	next := map[string]time.Time{}
	for key := range removed {
		since, known := gone[key]
		if !known {
			since = s.Now()
		}
		if s.Now().Sub(since) < goneFor {
			next[key] = since
			continue
		}
		if err := s.bucket.Delete(ctx, key); err != nil {
			return err
		}
	}
	return s.Store.Tx(ctx, func(q *db.Queries) error {
		return q.SetState(ctx, db.SetStateParams{Key: goneKey, Value: string(raw.Of(next))})
	})
}

func (s *Service) prune(ctx context.Context) error {
	stored, err := s.bucket.List(ctx, copies)
	if err != nil {
		return err
	}
	keys := make([]string, len(stored))
	for i, o := range stored {
		keys[i] = o.Key
	}
	for _, key := range Expired(keys) {
		if err := s.bucket.Delete(ctx, key); err != nil {
			return err
		}
	}
	return nil
}

func Expired(keys []string) []string {
	slices.Sort(keys)
	slices.Reverse(keys)
	days, weeks := map[string]bool{}, map[string]bool{}
	var out []string
	for _, key := range keys {
		at, err := time.Parse(stampForm, strings.TrimSuffix(strings.TrimPrefix(key, copies), ending))
		if err != nil {
			continue
		}
		year, number := at.ISOWeek()
		day, week := at.Format(time.DateOnly), fmt.Sprintf("%d-%d", year, number)
		keep := false
		if !days[day] && len(days) < keepDays {
			days[day], keep = true, true
		}
		if !weeks[week] && len(weeks) < keepWeeks {
			weeks[week], keep = true, true
		}
		if !keep {
			out = append(out, key)
		}
	}
	return out
}
