package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBlocklistRefusesBlockedUser(t *testing.T) {
	b := NewBlocklist()
	b.Replace([]string{"u-banned"})
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	h := withBlocklist(inner, b)

	for id, want := range map[string]int{"u-banned": http.StatusForbidden, "u-ok": http.StatusOK} {
		req := httptest.NewRequest(http.MethodGet, "/cases", nil)
		req = req.WithContext(context.WithValue(req.Context(), userIDContextKey, id))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d", id, rec.Code, want)
		}
	}
	// public paths carry no user id and pass
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/auth/otp/send", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("public path: got %d", rec.Code)
	}
}

func TestBlocklistPollKeepsLastGoodList(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("X-Internal-Token") != "tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if calls > 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"ids":["a","b"]}`))
	}))
	defer srv.Close()
	b := NewBlocklist()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	b.Poll(ctx, srv.URL, "tok", 30*time.Millisecond)
	if !b.Has("a") || !b.Has("b") {
		t.Fatal("expected ids from the first fetch to survive later failures")
	}
}
