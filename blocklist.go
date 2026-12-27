package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// Blocklist holds the ids of suspended and banned accounts. A JWT stays valid until it expires,
// so without this a ban would only bite when the token ran out (30 days for a family). The set is
// small, so it is polled from identity-service instead of checked per request.
type Blocklist struct {
	mu  sync.RWMutex
	ids map[string]struct{}
}

func NewBlocklist() *Blocklist { return &Blocklist{ids: map[string]struct{}{}} }

func (b *Blocklist) Has(id string) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	_, ok := b.ids[id]
	return ok
}

func (b *Blocklist) Replace(ids []string) {
	next := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		next[id] = struct{}{}
	}
	b.mu.Lock()
	b.ids = next
	b.mu.Unlock()
}

// Poll refreshes the list every interval until ctx ends. A failed fetch keeps the last good list
// rather than unblocking everyone.
func (b *Blocklist) Poll(ctx context.Context, url, internalToken string, every time.Duration) {
	client := &http.Client{Timeout: 5 * time.Second}
	fetch := func() {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		req.Header.Set("X-Internal-Token", internalToken)
		res, err := client.Do(req)
		if err != nil {
			slog.Warn("blocklist fetch failed", "error", err)
			return
		}
		defer res.Body.Close()
		var body struct {
			IDs []string `json:"ids"`
		}
		if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&body) != nil {
			slog.Warn("blocklist fetch failed", "status", res.StatusCode)
			return
		}
		b.Replace(body.IDs)
	}
	fetch()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			fetch()
		}
	}
}

// withBlocklist runs after withJWTAuth and refuses a verified user whose account is blocked.
func withBlocklist(next http.Handler, b *Blocklist) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := r.Context().Value(userIDContextKey).(string); ok && b.Has(id) {
			writeAuthError(w, http.StatusForbidden, "account_blocked")
			return
		}
		next.ServeHTTP(w, r)
	})
}
