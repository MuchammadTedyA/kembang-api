package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newServer(t *testing.T, limit int) string {
	t.Helper()
	s := httptest.NewServer(NewHandler(newLimiter(limit, 100), ""))
	t.Cleanup(s.Close)
	return s.URL
}

func get(t *testing.T, url string) (*http.Response, string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(body)
}

func TestSingleFrame(t *testing.T) {
	res, body := get(t, newServer(t, 1)+"/api/kembang?frames=1")
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
	for k, want := range map[string]string{
		"Content-Type":      "text/plain; charset=utf-8",
		"Cache-Control":     "no-store",
		"X-Accel-Buffering": "no",
	} {
		if got := res.Header.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if strings.Contains(body, cursorHome) || strings.Contains(body, clearScreen) {
		t.Error("a single frame must not move the cursor")
	}
}

func TestStreamEndsAfterFrames(t *testing.T) {
	_, body := get(t, newServer(t, 1)+"/api/kembang?frames=3&fps=30")
	if n := strings.Count(body, cursorHome); n != 3 {
		t.Errorf("%d frames, want 3", n)
	}
	if n := strings.Count(body, clearScreen); n != 1 {
		t.Errorf("screen cleared %d times, want 1", n)
	}
}

func TestBadParams(t *testing.T) {
	url := newServer(t, 1) + "/api/kembang?"
	for _, q := range []string{
		"w=39", "w=201", "h=19", "h=81", "fps=0", "fps=31", "frames=-1", "frames=9001",
		"w=abc", "w=", "w=99999999999999999999", "color=green", "color=", "color=%1b[2J",
	} {
		res, body := get(t, url+q)
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", q, res.StatusCode)
		}
		if strings.Contains(body, "\x1b") {
			t.Errorf("%s: escape code echoed back", q)
		}
	}
}

func TestMethods(t *testing.T) {
	url := newServer(t, 1) + "/api/kembang"
	res, err := http.Post(url, "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST: status %d, want 405", res.StatusCode)
	}
	client := http.Client{Timeout: 2 * time.Second}
	res, err = client.Head(url)
	if err != nil {
		t.Fatalf("HEAD must return at once: %v", err)
	}
	res.Body.Close()
}

func TestHealth(t *testing.T) {
	if res, body := get(t, newServer(t, 1)+"/healthz"); res.StatusCode != 200 || body != "ok\n" {
		t.Errorf("got %d %q", res.StatusCode, body)
	}
}

func TestStreamLimitAndDisconnect(t *testing.T) {
	url := newServer(t, 1) + "/api/kembang?fps=30&frames="
	first, err := http.Get(url + "0") // returns once the first frame is flushed
	if err != nil {
		t.Fatal(err)
	}
	res, _ := get(t, url+"2")
	if res.StatusCode != http.StatusServiceUnavailable || res.Header.Get("Retry-After") == "" {
		t.Errorf("status %d, Retry-After %q", res.StatusCode, res.Header.Get("Retry-After"))
	}

	first.Body.Close()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if res, _ := get(t, url+"2"); res.StatusCode == 200 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("a disconnected client still holds its slot")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Browser page, turned off for now.
//
// func TestBrowserGetsPage(t *testing.T) {
// 	url := newServer(t, 1) + "/api/kembang"
// 	for _, tc := range []struct{ accept, query, contentType string }{
// 		{"text/html,application/xhtml+xml,*/*;q=0.8", "", "text/html; charset=utf-8"},
// 		{"text/plain", "?frames=1", "text/plain; charset=utf-8"},
// 		{"*/*", "?frames=1", "text/plain; charset=utf-8"},
// 	} {
// 		req, err := http.NewRequest("GET", url+tc.query, nil)
// 		if err != nil {
// 			t.Fatal(err)
// 		}
// 		req.Header.Set("Accept", tc.accept)
// 		res, err := http.DefaultClient.Do(req)
// 		if err != nil {
// 			t.Fatal(err)
// 		}
// 		res.Body.Close()
// 		if got := res.Header.Get("Content-Type"); got != tc.contentType {
// 			t.Errorf("Accept %q: Content-Type %q, want %q", tc.accept, got, tc.contentType)
// 		}
// 		if res.Header.Get("Vary") != "Accept" {
// 			t.Errorf("Accept %q: missing Vary header", tc.accept)
// 		}
// 	}
// }
