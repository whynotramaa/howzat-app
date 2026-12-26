package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var ErrInUse = errors.New("this folder already holds data. Move it away first")

func Restore(ctx context.Context, b *Bucket, key, dir, which string) (string, error) {
	for _, name := range append([]string{"app.db", "auth.db"}, folders...) {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return "", fmt.Errorf("%s: %w", filepath.Join(dir, name), ErrInUse)
		}
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	stored, err := b.List(ctx, copies)
	if err != nil {
		return "", err
	}
	var names []string
	for _, o := range stored {
		names = append(names, strings.TrimSuffix(strings.TrimPrefix(o.Key, copies), ending))
	}
	if len(names) == 0 {
		return "", errors.New("the bucket holds no backups")
	}
	if which == "" {
		which = slices.Max(names)
	}
	if !slices.Contains(names, which) {
		return "", fmt.Errorf("no backup named %s. Choose from: %s", which, strings.Join(names, ", "))
	}
	if err := fetch(ctx, b, copies+which+ending, key, func(in io.Reader) error { return unpack(in, dir) }); err != nil {
		return "", err
	}
	kept, err := b.List(ctx, files)
	if err != nil {
		return "", err
	}
	for _, o := range kept {
		local := filepath.FromSlash(strings.TrimSuffix(strings.TrimPrefix(o.Key, files), ending))
		if !filepath.IsLocal(local) {
			return "", fmt.Errorf("unsafe file name %q in the backup", o.Key)
		}
		path := filepath.Join(dir, local)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return "", err
		}
		if err := fetch(ctx, b, o.Key, key, func(in io.Reader) error { return save(in, path) }); err != nil {
			return "", err
		}
	}
	return which, nil
}

func fetch(ctx context.Context, b *Bucket, object, key string, use func(io.Reader) error) error {
	body, err := b.Get(ctx, object)
	if err != nil {
		return err
	}
	defer body.Close()
	plain, sealed := io.Pipe()
	go func() { sealed.CloseWithError(Unseal(sealed, body, key)) }()
	err = use(plain)
	if err == nil {
		_, err = io.Copy(io.Discard, plain)
	}
	plain.CloseWithError(err)
	if err != nil {
		return fmt.Errorf("%s: %w", object, err)
	}
	return nil
}

func unpack(in io.Reader, dir string) error {
	zipped, err := gzip.NewReader(in)
	if err != nil {
		return err
	}
	archive := tar.NewReader(zipped)
	for {
		h, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Name != filepath.Base(h.Name) || h.Typeflag != tar.TypeReg {
			return fmt.Errorf("unexpected file %q in the backup", h.Name)
		}
		if err := save(archive, filepath.Join(dir, h.Name)); err != nil {
			return err
		}
	}
}

func save(in io.Reader, path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, in)
	return errors.Join(err, f.Close())
}

func OpenBucket(get func(string) string) (*Bucket, error) {
	for _, name := range []string{"BACKUP_ENDPOINT", "BACKUP_BUCKET", "BACKUP_ACCESS_KEY", "BACKUP_SECRET_KEY"} {
		if get(name) == "" {
			return nil, fmt.Errorf("%s is required", name)
		}
	}
	return NewBucket(get, time.Now)
}
