package middleware

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	requestLimit = 60
	windowPeriod = time.Minute
)

type clientRecord struct {
	count       int
	windowStart time.Time
}

var (
	rateLimitMu sync.Mutex
	clients     = make(map[string]*clientRecord)
	lastCleanup time.Time
)

func RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		now := time.Now()

		rateLimitMu.Lock()

		// Remove expired client records periodically.
		if now.Sub(lastCleanup) >= 5*time.Minute {
			for key, record := range clients {
				if now.Sub(record.windowStart) > 2*windowPeriod {
					delete(clients, key)
				}
			}
			lastCleanup = now
		}

		record, exists := clients[ip]

		if !exists || now.Sub(record.windowStart) >= windowPeriod {
			record = &clientRecord{
				count:       0,
				windowStart: now,
			}
			clients[ip] = record
		}

		if record.count >= requestLimit {
			retryAfter := int(time.Until(
				record.windowStart.Add(windowPeriod),
			).Seconds())

			if retryAfter < 1 {
				retryAfter = 1
			}

			rateLimitMu.Unlock()

			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(
				`{"error":"Too many requests. Please try again later."}`,
			))
			return
		}

		record.count++
		remaining := requestLimit - record.count

		rateLimitMu.Unlock()

		w.Header().Set("X-RateLimit-Limit", "60")
		w.Header().Set("X-RateLimit-Remaining", itoa(remaining))

		next.ServeHTTP(w, r)
	})
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}

	var result [20]byte
	i := len(result)

	for value > 0 {
		i--
		result[i] = byte('0' + value%10)
		value /= 10
	}

	return string(result[i:])
}
func clientIP(r *http.Request) string {
	if ip := net.ParseIP(r.Header.Get("X-Client-IP")); ip != nil {
		return ip.String()
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}
