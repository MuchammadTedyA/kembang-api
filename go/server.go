package main

import (
	"context"
	// _ "embed" // browser page
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	// "strings" // browser page
	"time"
)

const (
	maxStreams   = 20 // in total
	maxPerIP     = 3
	maxDuration  = 5 * time.Minute
	writeTimeout = 5 * time.Second

	clearScreen = "\x1b[2J"
	cursorHome  = "\x1b[H"
)

// Browser page, turned off for now. To turn it back on, uncomment this, the two
// imports, the block in kembang, and TestBrowserGetsPage.
//
// //go:embed page.html
// var page string

type params struct {
	Options
	fps, frames int
}

// NewHandler returns the API. See visitor for ipHeader.
func NewHandler(limit *limiter, ipHeader string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok\n")
	})
	mux.HandleFunc("GET /api/kembang", func(w http.ResponseWriter, r *http.Request) {
		kembang(w, r, limit, ipHeader)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set per request, so a deadline left by an earlier stream on the same
		// keep-alive connection never applies to this one.
		extendDeadline(http.NewResponseController(w))
		mux.ServeHTTP(w, r)
	})
}

func kembang(w http.ResponseWriter, r *http.Request, limit *limiter, ipHeader string) {
	p, err := parseParams(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	header := w.Header()
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cache-Control", "no-store")
	header.Set("X-Accel-Buffering", "no") // stops nginx from buffering the stream

	// Browser page: browsers ask for HTML when opening a URL. curl and the page's
	// own fetch don't.
	// header.Set("Vary", "Accept")
	// if strings.Contains(r.Header.Get("Accept"), "text/html") {
	// 	header.Set("Content-Type", "text/html; charset=utf-8")
	// 	io.WriteString(w, page)
	// 	return
	// }
	header.Set("Content-Type", "text/plain; charset=utf-8")
	if r.Method == http.MethodHead {
		return
	}
	if p.frames == 1 {
		io.WriteString(w, Render(p.Options, bloomTime)+"\n")
		return
	}

	key := visitor(r, ipHeader)
	if status := limit.acquire(key); status != 0 {
		msg := "too many flowers are blooming, try again later"
		if status == http.StatusTooManyRequests {
			msg = "you already have too many flowers open, close one first"
		}
		header.Set("Retry-After", "30")
		http.Error(w, msg, status)
		return
	}
	defer limit.release(key)
	stream(w, r, p)
}

func stream(w http.ResponseWriter, r *http.Request, p params) {
	ctx, cancel := context.WithTimeout(r.Context(), maxDuration)
	defer cancel()
	ticker := time.NewTicker(time.Second / time.Duration(p.fps))
	defer ticker.Stop()
	rc := http.NewResponseController(w)

	prefix := clearScreen + cursorHome
	for i := 0; p.frames == 0 || i < p.frames; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				io.WriteString(w, "\n")
				return
			case <-ticker.C:
			}
		}
		extendDeadline(rc)
		// No newline after the last row: it would scroll a terminal that is
		// exactly as tall as the flower.
		frame := prefix + Render(p.Options, float64(i)/float64(p.fps))
		if _, err := io.WriteString(w, frame); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			return
		}
		prefix = cursorHome
	}
	io.WriteString(w, "\n")
}

func extendDeadline(rc *http.ResponseController) {
	// Fails only for writers without deadlines, such as test recorders.
	_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
}

// parseParams never puts the raw input in an error, since the response goes
// straight to a terminal that would obey escape codes.
func parseParams(q url.Values) (params, error) {
	p := params{Options: Options{Color: "pink"}}
	for _, f := range []struct {
		name          string
		dst           *int
		min, max, def int
	}{
		{"w", &p.Width, 40, 200, 80},
		{"h", &p.Height, 20, 80, 40},
		{"fps", &p.fps, 1, 30, 15},
		{"frames", &p.frames, 0, 9000, 0},
	} {
		*f.dst = f.def
		if !q.Has(f.name) {
			continue
		}
		n, err := strconv.Atoi(q.Get(f.name))
		if err != nil || n < f.min || n > f.max {
			return p, fmt.Errorf("%s must be a whole number from %d to %d", f.name, f.min, f.max)
		}
		*f.dst = n
	}
	if q.Has("color") {
		p.Color = q.Get("color")
		if _, ok := palettes[p.Color]; !ok {
			return p, fmt.Errorf("color must be pink, red, yellow or blue")
		}
	}
	return p, nil
}
