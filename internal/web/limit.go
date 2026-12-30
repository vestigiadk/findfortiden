package web

import (
	"net"
	"net/http"
	"net/netip"
	"sync"
	"time"
)

// limiter begrænser, hvor tit samme forbindelse må gøre noget. Adresserne ligger kun i hukommelsen
// og kun, så længe de tæller med.
type limiter struct {
	max  int
	per  time.Duration
	mu   sync.Mutex
	seen map[netip.Prefix][]time.Time
}

func newLimiter(max int, per time.Duration) *limiter {
	return &limiter{max: max, per: per, seen: map[netip.Prefix][]time.Time{}}
}

func (l *limiter) allow(from netip.Prefix, now time.Time) bool {
	l.forget(now)
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.seen[from]) >= l.max {
		return false
	}
	l.seen[from] = append(l.seen[from], now)
	time.AfterFunc(l.per, func() { l.forget(time.Now()) })
	return true
}

func (l *limiter) forget(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for from, times := range l.seen {
		for len(times) > 0 && now.Sub(times[0]) >= l.per {
			times = times[1:]
		}
		if len(times) == 0 {
			delete(l.seen, from)
		} else {
			l.seen[from] = times
		}
	}
}

// clientNetwork er den adresse, kaldet kom fra. Scaleway sætter selv X-Real-IP og overskriver det,
// en klient sender, mens X-Forwarded-For kan forfalskes. En IPv6-forbindelse råder over et helt /64-net.
func clientNetwork(r *http.Request) netip.Prefix {
	ip, err := netip.ParseAddr(r.Header.Get("X-Real-IP"))
	if err != nil {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip, err = netip.ParseAddr(host); err != nil {
			return netip.Prefix{}
		}
	}
	ip = ip.Unmap().WithZone("")
	bits := 32
	if ip.Is6() {
		bits = 64
	}
	p, _ := ip.Prefix(bits)
	return p
}
