package web

import (
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	l := newLimiter(2, time.Hour)
	a, b := netip.MustParsePrefix("192.0.2.1/32"), netip.MustParsePrefix("192.0.2.2/32")
	now := time.Now()
	for i, c := range []struct {
		from  netip.Prefix
		after time.Duration
		want  bool
	}{{a, 0, true}, {a, time.Minute, true}, {a, 2 * time.Minute, false}, {b, 2 * time.Minute, true}, {a, time.Hour, true}, {a, time.Hour, false}} {
		if got := l.allow(c.from, now.Add(c.after)); got != c.want {
			t.Errorf("kald %d gav %v", i, got)
		}
	}
	if l.forget(now.Add(3 * time.Hour)); len(l.seen) != 0 {
		t.Errorf("adresserne blev ikke glemt: %v", l.seen)
	}
}

func TestClientNetwork(t *testing.T) {
	for real, want := range map[string]string{
		"192.0.2.1": "192.0.2.1/32", "::ffff:192.0.2.1": "192.0.2.1/32", "2001:db8:1:2:3::4": "2001:db8:1:2::/64", "": "198.51.100.7/32", "vrøvl": "198.51.100.7/32",
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "198.51.100.7:1234"
		r.Header.Set("X-Real-IP", real)
		r.Header.Set("X-Forwarded-For", "203.0.113.9")
		if got := clientNetwork(r).String(); got != want {
			t.Errorf("%q gav %s, ventede %s", real, got, want)
		}
	}
}

func TestLoginCodesAreLimitedPerConnection(t *testing.T) {
	h, err := New(&fake{}, frontend, nil, &fakeAccounts{})
	if err != nil {
		t.Fatal(err)
	}
	send := func(ip string) int {
		r := httptest.NewRequest("POST", "/api/v1/account/login", strings.NewReader(`{"email":"gorm@example.com"}`))
		r.Header.Set("X-Real-IP", ip)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for i := range maxCodesPerHour {
		if got := send("192.0.2.1"); got != 204 {
			t.Fatalf("kode %d gav %d", i, got)
		}
	}
	if got := send("192.0.2.1"); got != 429 {
		t.Errorf("ventede 429, fik %d", got)
	}
	if got := send("192.0.2.2"); got != 204 {
		t.Errorf("en anden forbindelse fik %d", got)
	}
}
