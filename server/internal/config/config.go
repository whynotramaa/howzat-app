package config

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/form"
)

type Config struct {
	AppName            string
	AppURL             *url.URL
	Addr               string
	WebDir             string
	DataDir            string
	AuthURL            *url.URL
	SpeechURL          *url.URL
	EnabledSports      []engine.SportID
	AudioRetentionDays int
	AdminUserIDs       []string
	TickSecret         string
	AuthSecret         string
	TrustProxy         bool
	FrontSecret        string
	Voice              bool
	Form               form.Rules
	Secrets            map[string]string
	Features           []Feature
}

type Feature struct {
	Name    string
	Enabled bool
	Missing []string
}

var optional = []struct {
	name string
	vars []string
}{
	{"google_sign_in", []string{"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET"}},
	{"email", []string{"RESEND_API_KEY", "EMAIL_FROM"}},
	{"push", []string{"VAPID_PUBLIC_KEY", "VAPID_PRIVATE_KEY", "VAPID_SUBJECT"}},
	{"backup", []string{"BACKUP_ENDPOINT", "BACKUP_BUCKET", "BACKUP_ACCESS_KEY", "BACKUP_SECRET_KEY", "BACKUP_PUBLIC_KEY"}},
}

func Load(getenv func(string) string) (Config, error) {
	get := func(key, fallback string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return fallback
	}

	c := Config{
		AppName:      get("APP_NAME", "Howzat"),
		Addr:         get("API_ADDR", ":8080"),
		WebDir:       get("WEB_DIR", "web/dist"),
		DataDir:      get("DATA_DIR", "/data"),
		AdminUserIDs: list(getenv("ADMIN_USER_IDS")),
		TickSecret:   get("TICK_SECRET", ""),
		AuthSecret:   get("BETTER_AUTH_SECRET", ""),
		TrustProxy:   get("TRUST_PROXY", "") == "true",
		FrontSecret:  get("FRONT_SECRET", ""),
		Voice:        get("VOICE_NOTES", "") == "true",
		Secrets:      map[string]string{},
	}
	if c.AuthSecret == "" {
		return Config{}, fmt.Errorf("BETTER_AUTH_SECRET is required")
	}

	for _, u := range []struct {
		key, fallback string
		dst           **url.URL
	}{
		{"APP_URL", "http://localhost:5173", &c.AppURL},
		{"AUTH_URL", "http://127.0.0.1:3001", &c.AuthURL},
		{"SPEECH_URL", "http://127.0.0.1:3002", &c.SpeechURL},
	} {
		parsed, err := url.Parse(strings.TrimRight(get(u.key, u.fallback), "/"))
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return Config{}, fmt.Errorf("%s must be an http or https URL", u.key)
		}
		*u.dst = parsed
	}

	for _, s := range list(get("ENABLED_SPORTS", "cricket,football")) {
		id := engine.SportID(s)
		if !slices.Contains(engine.Sports(), id) {
			return Config{}, fmt.Errorf("ENABLED_SPORTS has unknown sport %q", s)
		}
		if !slices.Contains(c.EnabledSports, id) {
			c.EnabledSports = append(c.EnabledSports, id)
		}
	}
	if len(c.EnabledSports) == 0 {
		return Config{}, fmt.Errorf("ENABLED_SPORTS must name at least one sport")
	}

	days, err := strconv.Atoi(get("AUDIO_RETENTION_DAYS", "180"))
	if err != nil || days < 1 {
		return Config{}, fmt.Errorf("AUDIO_RETENTION_DAYS must be a whole number above 0")
	}
	c.AudioRetentionDays = days

	for _, n := range []struct {
		key      string
		fallback int
		dst      *int
	}{
		{"FORM_RECENT", 5, &c.Form.Recent},
		{"FORM_NEEDED", 10, &c.Form.Needed},
		{"FORM_EARLIER", 20, &c.Form.Earlier},
		{"FORM_DROP_PCT", 25, &c.Form.DropPct},
	} {
		v, err := strconv.Atoi(get(n.key, strconv.Itoa(n.fallback)))
		if err != nil || v < 1 {
			return Config{}, fmt.Errorf("%s must be a whole number above 0", n.key)
		}
		*n.dst = v
	}
	if c.Form.Needed <= c.Form.Recent {
		return Config{}, fmt.Errorf("FORM_NEEDED must be above FORM_RECENT")
	}

	for _, o := range optional {
		f := Feature{Name: o.name}
		for _, v := range o.vars {
			if c.Secrets[v] = get(v, ""); c.Secrets[v] == "" {
				f.Missing = append(f.Missing, v)
			}
		}
		f.Enabled = len(f.Missing) == 0
		c.Features = append(c.Features, f)
	}
	return c, nil
}

func list(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func (c Config) SportEnabled(id engine.SportID) bool { return slices.Contains(c.EnabledSports, id) }

func (c Config) Has(feature string) bool {
	return slices.ContainsFunc(c.Features, func(f Feature) bool { return f.Name == feature && f.Enabled })
}

func (c Config) InternalKey() string {
	sum := sha256.Sum256([]byte("internal:" + c.AuthSecret))
	return hex.EncodeToString(sum[:])
}
