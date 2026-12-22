package config

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/whynotramaa/howzat-app/engine"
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
	}

	for _, u := range []struct {
		key, fallback string
		dst           **url.URL
	}{
		{"APP_URL", "http://localhost:5173", &c.AppURL},
		{"AUTH_URL", "http://127.0.0.1:3001", &c.AuthURL},
		{"SPEECH_URL", "http://127.0.0.1:3002", &c.SpeechURL},
	} {
		parsed, err := url.Parse(get(u.key, u.fallback))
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

	for _, o := range optional {
		f := Feature{Name: o.name}
		for _, v := range o.vars {
			if get(v, "") == "" {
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
