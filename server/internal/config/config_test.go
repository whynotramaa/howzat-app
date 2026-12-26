package config

import (
	"slices"
	"testing"

	"github.com/whynotramaa/howzat-app/engine"
)

func env(m map[string]string) func(string) string {
	return func(k string) string {
		if v, ok := m[k]; ok || k != "BETTER_AUTH_SECRET" {
			return v
		}
		return "test-secret"
	}
}

func TestDefaultsStartWithoutOptionalServices(t *testing.T) {
	c, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.AppName != "Howzat" || c.AudioRetentionDays != 180 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if !slices.Equal(c.EnabledSports, []engine.SportID{engine.Cricket, engine.Football}) {
		t.Fatalf("unexpected sports: %v", c.EnabledSports)
	}
	for _, f := range c.Features {
		if f.Enabled {
			t.Errorf("%s is enabled with no settings", f.Name)
		}
	}
}

func TestPartlyConfiguredFeatureStaysOff(t *testing.T) {
	c, err := Load(env(map[string]string{"RESEND_API_KEY": "x"}))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(c.Features, func(f Feature) bool { return f.Name == "email" })
	if f := c.Features[i]; f.Enabled || !slices.Equal(f.Missing, []string{"EMAIL_FROM"}) {
		t.Fatalf("unexpected email feature: %+v", f)
	}
}

func TestInvalidValuesAreRejected(t *testing.T) {
	for key, value := range map[string]string{
		"ENABLED_SPORTS":       "cricket,chess",
		"AUDIO_RETENTION_DAYS": "0",
		"AUTH_URL":             "localhost:3001",
		"BETTER_AUTH_SECRET":   "",
		"FORM_NEEDED":          "3",
	} {
		if _, err := Load(env(map[string]string{key: value})); err == nil {
			t.Errorf("%s=%q was accepted", key, value)
		}
	}
}
