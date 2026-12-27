package backup

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	unsigned = "UNSIGNED-PAYLOAD"
	usual    = "us-east-1"
)

type Bucket struct {
	base   *url.URL
	access string
	secret string
	region string
	http   *http.Client
	now    func() time.Time
}

type Object struct {
	Key          string    `xml:"Key"`
	Size         int64     `xml:"Size"`
	LastModified time.Time `xml:"LastModified"`
}

func NewBucket(get func(string) string, now func() time.Time) (*Bucket, error) {
	endpoint, err := url.Parse(get("BACKUP_ENDPOINT"))
	if err != nil || endpoint.Host == "" {
		return nil, fmt.Errorf("BACKUP_ENDPOINT must be a full address")
	}
	return &Bucket{
		base:   endpoint.JoinPath(get("BACKUP_BUCKET")),
		access: get("BACKUP_ACCESS_KEY"),
		secret: get("BACKUP_SECRET_KEY"),
		region: regionOf(endpoint.Hostname()),
		http:   &http.Client{Timeout: 10 * time.Minute},
		now:    now,
	}, nil
}

func regionOf(host string) string {
	parts := strings.Split(host, ".")
	switch {
	case strings.HasSuffix(host, ".r2.cloudflarestorage.com"):
		return "auto"
	case parts[0] == "s3" && len(parts) > 3:
		return parts[1]
	}
	return usual
}

func (b *Bucket) Put(ctx context.Context, key, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	res, err := b.do(ctx, http.MethodPut, key, nil, f, info.Size())
	if err != nil {
		return err
	}
	return res.Body.Close()
}

func (b *Bucket) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	res, err := b.do(ctx, http.MethodGet, key, nil, nil, 0)
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

func (b *Bucket) Delete(ctx context.Context, key string) error {
	res, err := b.do(ctx, http.MethodDelete, key, nil, nil, 0)
	if err != nil {
		return err
	}
	return res.Body.Close()
}

func (b *Bucket) List(ctx context.Context, prefix string) ([]Object, error) {
	var out []Object
	token := ""
	for {
		query := url.Values{"list-type": {"2"}, "prefix": {prefix}}
		if token != "" {
			query.Set("continuation-token", token)
		}
		res, err := b.do(ctx, http.MethodGet, "", query, nil, 0)
		if err != nil {
			return nil, err
		}
		var page struct {
			Contents    []Object `xml:"Contents"`
			IsTruncated bool     `xml:"IsTruncated"`
			Next        string   `xml:"NextContinuationToken"`
		}
		err = xml.NewDecoder(res.Body).Decode(&page)
		_ = res.Body.Close()
		if err != nil {
			return nil, err
		}
		out = append(out, page.Contents...)
		if !page.IsTruncated {
			return out, nil
		}
		token = page.Next
	}
}

func (b *Bucket) do(ctx context.Context, method, key string, query url.Values, body io.Reader, size int64) (*http.Response, error) {
	target := b.base
	if key != "" {
		target = b.base.JoinPath(strings.Split(key, "/")...)
	}
	at := *target
	at.RawQuery = strings.ReplaceAll(query.Encode(), "+", "%20")
	req, err := http.NewRequestWithContext(ctx, method, at.String(), body)
	if err != nil {
		return nil, err
	}
	req.ContentLength = size
	b.sign(req)
	res, err := b.http.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		defer res.Body.Close()
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return nil, fmt.Errorf("storage returned %d for %s %s: %s", res.StatusCode, method, key, detail)
	}
	return res, nil
}

func (b *Bucket) sign(r *http.Request) {
	now := b.now().UTC()
	stamp, day := now.Format("20060102T150405Z"), now.Format("20060102")
	r.Header.Set("X-Amz-Date", stamp)
	r.Header.Set("X-Amz-Content-Sha256", unsigned)
	headers := map[string]string{"host": r.URL.Host, "x-amz-date": stamp, "x-amz-content-sha256": unsigned}
	names := make([]string, 0, len(headers))
	for n := range headers {
		names = append(names, n)
	}
	sort.Strings(names)
	var canonical strings.Builder
	for _, n := range names {
		canonical.WriteString(n + ":" + headers[n] + "\n")
	}
	signed := strings.Join(names, ";")
	request := strings.Join([]string{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, canonical.String(), signed, unsigned}, "\n")
	hashed := sha256.Sum256([]byte(request))
	scope := day + "/" + b.region + "/s3/aws4_request"
	toSign := strings.Join([]string{"AWS4-HMAC-SHA256", stamp, scope, hex.EncodeToString(hashed[:])}, "\n")
	key := []byte("AWS4" + b.secret)
	for _, part := range []string{day, b.region, "s3", "aws4_request"} {
		key = mac(key, part)
	}
	r.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s", b.access, scope, signed, hex.EncodeToString(mac(key, toSign))))
}

func mac(key []byte, text string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(text))
	return h.Sum(nil)
}
