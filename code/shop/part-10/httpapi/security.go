package httpapi

import (
	"log/slog"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// securityHeaders sets the headers every API response should carry.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")                                     // don't guess content types: JSON stays JSON
		h.Set("X-Frame-Options", "DENY")                                               // never show the shop inside another site's frame
		h.Set("Referrer-Policy", "no-referrer")                                        // don't leak our URLs to other sites
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'") // an API serves no scripts
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")      // HTTPS only, for two years
		h.Set("Cache-Control", "no-store")                                             // orders and sessions are personal
		next.ServeHTTP(w, r)
	})
}

// loginLimiter allows each IP address 5 login tries a minute. That makes
// guessing passwords far too slow, while a person who mistypes twice
// never notices.
type loginLimiter struct {
	mu     sync.Mutex
	perMin int
	byIP   map[string]*visitor
	lastGC time.Time
}

type visitor struct {
	lim  *rate.Limiter
	seen time.Time
}

func newLoginLimiter(perMinute int) *loginLimiter {
	return &loginLimiter{perMin: perMinute, byIP: map[string]*visitor{}}
}

// wait returns 0 if this try may go ahead, or how long to wait.
func (l *loginLimiter) wait(ip string, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastGC) > time.Minute { // forget IPs not seen for 10 minutes
		for k, v := range l.byIP {
			if now.Sub(v.seen) > 10*time.Minute {
				delete(l.byIP, k)
			}
		}
		l.lastGC = now
	}
	v, ok := l.byIP[ip]
	if !ok {
		// A token bucket: 5 tokens, refilled one every 12 seconds.
		v = &visitor{lim: rate.NewLimiter(rate.Every(time.Minute/time.Duration(l.perMin)), l.perMin)}
		l.byIP[ip] = v
	}
	v.seen = now
	res := v.lim.ReserveN(now, 1)
	if d := res.DelayFrom(now); d > 0 {
		res.CancelAt(now) // don't use up a token we're refusing
		return d
	}
	return 0
}

// limitLogins answers 429 Too Many Requests to an IP address that tries
// to log in too often.
func (a *api) limitLogins(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.logins != nil && r.Method == http.MethodPost && r.URL.Path == "/v1/login" {
			// RemoteAddr is the address that connected to us. Behind a
			// load balancer, use the header it sets instead, but only one
			// you trust: anyone can send an X-Forwarded-For header.
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			if d := a.logins.wait(ip, time.Now()); d > 0 {
				w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(d.Seconds()))))
				writeProblem(w, http.StatusTooManyRequests, "too many login attempts; try again in a minute")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// secretKeys are log field names whose values must never be written.
var secretKeys = []string{"password", "token", "cookie", "authorization", "secret"}

// RedactSecrets is a slog ReplaceAttr function: any field whose name
// contains a secret word is logged as "[redacted]". It's a safety net
// for a careless log line; the real rule is never to log secrets.
func RedactSecrets(groups []string, a slog.Attr) slog.Attr {
	k := strings.ToLower(a.Key)
	for _, s := range secretKeys {
		if strings.Contains(k, s) {
			return slog.String(a.Key, "[redacted]")
		}
	}
	return a
}
