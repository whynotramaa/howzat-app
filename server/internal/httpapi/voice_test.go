package httpapi

import "testing"

func TestVoiceStaysOffUntilItIsTurnedOn(t *testing.T) {
	c := newClub(t, "cricket")
	c.Config.Voice = false
	off := New(c.Deps, c.world, c.world)
	c.Server = off
	c.send("head", "POST", c.at("/notes"), obj{}).wantCode(409, "voice_off")
	c.send("head", "POST", c.at("/transcriptions"), clip).wantCode(409, "voice_off")
}
