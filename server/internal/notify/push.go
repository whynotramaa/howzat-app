package notify

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"crypto/elliptic"

	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const recordSize = 4096

var pushHosts = []string{"fcm.googleapis.com", "push.services.mozilla.com", "push.apple.com", "notify.windows.com"}

type Pusher struct {
	key     *ecdsa.PrivateKey
	public  string
	subject string
	client  *http.Client
	now     func() time.Time
}

func NewPusher(public, private, subject string, now func() time.Time) (*Pusher, error) {
	d, err := base64.RawURLEncoding.DecodeString(private)
	if err != nil {
		return nil, errors.New("VAPID_PRIVATE_KEY must be base64url")
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), d)
	if err != nil {
		return nil, errors.New("VAPID_PRIVATE_KEY is not a P-256 key")
	}
	point, err := key.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	if base64.RawURLEncoding.EncodeToString(point) != public {
		return nil, errors.New("VAPID_PUBLIC_KEY doesn't match VAPID_PRIVATE_KEY")
	}
	return &Pusher{key: key, public: public, subject: subject, client: &http.Client{Timeout: 15 * time.Second}, now: now}, nil
}

func ValidEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Port() != "" {
		return false
	}
	return slices.ContainsFunc(pushHosts, func(h string) bool { return u.Hostname() == h || strings.HasSuffix(u.Hostname(), "."+h) })
}

func (p *Pusher) Send(ctx context.Context, s db.PushSubscription, message []byte) (gone bool, err error) {
	body, err := encrypt(message, s.P256dh, s.Auth)
	if err != nil {
		return true, err
	}
	token, err := p.vapid(s.Endpoint)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.Endpoint, bytes.NewReader(body))
	if err != nil {
		return true, err
	}
	req.Header.Set("Authorization", "vapid t="+token+", k="+p.public)
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", "86400")
	res, err := p.client.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return true, nil
	case res.StatusCode >= 300:
		return false, fmt.Errorf("push service returned %d", res.StatusCode)
	}
	return false, nil
}

func (p *Pusher) vapid(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{"aud": u.Scheme + "://" + u.Host, "exp": p.now().Add(12 * time.Hour).Unix(), "sub": p.subject})
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	signed := enc.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signed))
	r, s, err := ecdsa.Sign(rand.Reader, p.key, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return signed + "." + enc.EncodeToString(sig), nil
}

func encrypt(message []byte, p256dh, auth string) ([]byte, error) {
	point, err := decodeKey(p256dh)
	if err != nil {
		return nil, err
	}
	secret, err := decodeKey(auth)
	if err != nil {
		return nil, err
	}
	receiver, err := ecdh.P256().NewPublicKey(point)
	if err != nil {
		return nil, err
	}
	sender, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	return seal(message, receiver, sender, secret, salt)
}

func seal(message []byte, receiver *ecdh.PublicKey, sender *ecdh.PrivateKey, secret, salt []byte) ([]byte, error) {
	shared, err := sender.ECDH(receiver)
	if err != nil {
		return nil, err
	}
	public := sender.PublicKey().Bytes()
	info := "WebPush: info\x00" + string(receiver.Bytes()) + string(public)
	ikm, err := hkdf.Key(sha256.New, shared, secret, info, 32)
	if err != nil {
		return nil, err
	}
	key, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	head := binary.BigEndian.AppendUint32(slices.Clone(salt), recordSize)
	head = append(append(head, byte(len(public))), public...)
	return gcm.Seal(head, nonce, append(slices.Clone(message), 2), nil), nil
}

func decodeKey(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}
