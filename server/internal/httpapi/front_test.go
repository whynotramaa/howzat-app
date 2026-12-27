package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVisitorAddress(t *testing.T) {
	t.Parallel()
	const secret = "front-secret"
	for name, c := range map[string]struct {
		secret  string
		headers map[string]string
		want    string
	}{
		"last hop without a front":      {"", map[string]string{"X-Forwarded-For": "1.1.1.1, 2.2.2.2"}, "2.2.2.2:0"},
		"visitor named by the front":    {secret, map[string]string{"X-Forwarded-For": "2.2.2.2", frontHeader: secret, "X-Vercel-Forwarded-For": "3.3.3.3"}, "3.3.3.3:0"},
		"second name used by the front": {secret, map[string]string{"X-Forwarded-For": "2.2.2.2", frontHeader: secret, "X-Real-Ip": "4.4.4.4"}, "4.4.4.4:0"},
		"front that names nobody":       {secret, map[string]string{"X-Forwarded-For": "2.2.2.2", frontHeader: secret}, "2.2.2.2:0"},
		"caller posing as the front":    {secret, map[string]string{"X-Forwarded-For": "2.2.2.2", frontHeader: "guess", "X-Vercel-Forwarded-For": "3.3.3.3"}, "2.2.2.2:0"},
		"no secret set and none sent":   {"", map[string]string{"X-Forwarded-For": "2.2.2.2", frontHeader: "", "X-Vercel-Forwarded-For": "3.3.3.3"}, "2.2.2.2:0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			for key, value := range c.headers {
				r.Header.Set(key, value)
			}
			realIP(true, c.secret, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				if r.RemoteAddr != c.want {
					t.Errorf("got %s, want %s", r.RemoteAddr, c.want)
				}
				if r.Header.Get(frontHeader) != "" {
					t.Error("the front secret was passed on")
				}
			})).ServeHTTP(httptest.NewRecorder(), r)
		})
	}
}
