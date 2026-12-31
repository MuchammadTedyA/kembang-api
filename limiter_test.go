package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLimiter(t *testing.T) {
	l := newLimiter(3, 2)
	for i, step := range []struct {
		key  string
		want int
	}{{"a", 0}, {"a", 0}, {"a", 429}, {"b", 0}, {"c", 503}} {
		if got := l.acquire(step.key); got != step.want {
			t.Fatalf("step %d: got %d, want %d", i, got, step.want)
		}
	}
	l.release("a")
	if got := l.acquire("c"); got != 0 {
		t.Errorf("after a release: got %d", got)
	}
	l.release("a")
	l.release("b")
	l.release("c")
	if l.open != 0 || len(l.byKey) != 0 {
		t.Errorf("leaked state: open %d, %v", l.open, l.byKey)
	}
}

func TestVisitor(t *testing.T) {
	for _, tc := range []struct{ name, remote, header, value, want string }{
		{"direct", "192.0.2.1:5000", "", "", "192.0.2.1"},
		{"header ignored without a proxy", "192.0.2.1:5000", "", "198.51.100.7", "192.0.2.1"},
		{"behind a proxy", "10.0.0.1:5000", "CF-Connecting-IP", "198.51.100.7", "198.51.100.7"},
		{"missing header", "10.0.0.1:5000", "CF-Connecting-IP", "", "10.0.0.1"},
		{"garbage header", "10.0.0.1:5000", "CF-Connecting-IP", "x", "10.0.0.1"},
		{"IPv6 by network", "10.0.0.1:5000", "CF-Connecting-IP", "2001:db8:1:2:3:4:5:6", "2001:db8:1:2::/64"},
		{"IPv4 in IPv6", "[::ffff:192.0.2.1]:5000", "", "", "192.0.2.1"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = tc.remote
		r.Header.Set("CF-Connecting-IP", tc.value)
		if got := visitor(r, tc.header); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPerVisitorLimit(t *testing.T) {
	s := httptest.NewServer(NewHandler(newLimiter(10, 1), "CF-Connecting-IP"))
	defer s.Close()
	open := func(ip, frames string) *http.Response {
		t.Helper()
		req, err := http.NewRequest("GET", s.URL+"/api/kembang?fps=30&frames="+frames, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("CF-Connecting-IP", ip)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	first := open("192.0.2.1", "0")
	defer first.Body.Close()
	for ip, want := range map[string]int{"192.0.2.1": 429, "192.0.2.2": 200} {
		res := open(ip, "2")
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("%s: status %d, want %d", ip, res.StatusCode, want)
		}
	}
}

func TestListenAddr(t *testing.T) {
	for _, tc := range []struct{ addr, port, want string }{
		{"", "", "127.0.0.1:8080"},
		{"", "10000", ":10000"},
		{"127.0.0.1:9", "10000", "127.0.0.1:9"},
	} {
		env := map[string]string{"ADDR": tc.addr, "PORT": tc.port}
		if got := listenAddr(func(k string) string { return env[k] }); got != tc.want {
			t.Errorf("%+v: got %q", tc, got)
		}
	}
}
