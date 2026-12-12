package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProblemResponses(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{fmt.Errorf("outer: %w", BadRequest("invalid")), 400, "invalid_input"},
		{errors.New("private database detail"), 500, "internal_error"},
	} {
		w := httptest.NewRecorder()
		Fail(w, tc.err)
		var p Problem
		if w.Code != tc.status || json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Code != tc.code || p.Error() == "" ||
			strings.Contains(w.Body.String(), "private") || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
			t.Fatalf("%d: %s", w.Code, w.Body)
		}
	}
}

func TestDecodeAndDeadline(t *testing.T) {
	for _, tc := range []struct {
		body  string
		valid bool
	}{
		{`{"id":"a"}`, true},
		{"{", false},
		{`{"id":"` + strings.Repeat("x", 8192) + `"}`, false},
	} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
		var out map[string]string
		err := Decode(httptest.NewRecorder(), req, &out)
		if (err == nil) != tc.valid || tc.valid && out["id"] != "a" {
			t.Fatalf("decode: %v", err)
		}
	}
	ctx, cancel := WithDeadline(httptest.NewRequest("GET", "/", nil))
	defer cancel()
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) <= 0 || time.Until(deadline) > 15*time.Second {
		t.Fatalf("deadline: %v", deadline)
	}
}

func TestConfigFallback(t *testing.T) {
	t.Setenv("STORE_URL", "")
	if got := Env("STORE_URL", "default"); got != "default" {
		t.Fatal(got)
	}
	t.Setenv("STORE_URL", "custom")
	if got := Env("STORE_URL", "default"); got != "custom" {
		t.Fatal(got)
	}
}
