// Command kembang-api serves a big animated ASCII flower over HTTP.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ipHeader := ""
	if os.Getenv("RENDER") != "" { // set by render.com
		// X-Forwarded-For can be faked there, this header can't.
		ipHeader = "CF-Connecting-IP"
	}
	srv := &http.Server{
		Addr:              listenAddr(os.Getenv),
		Handler:           NewHandler(newLimiter(maxStreams, maxPerIP), ipHeader),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		// No WriteTimeout: it would cut streams. Handlers set their own deadlines.

		// Requests inherit ctx, so a shutdown signal also ends open streams.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Printf("listening on %s, path /api/kembang", srv.Addr)

	select {
	case err := <-failed:
		log.Fatal(err)
	case <-ctx.Done():
	}
	stop() // a second Ctrl+C now kills the process right away
	log.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("shutdown: %v", err)
	}
}

// listenAddr prefers ADDR, then the PORT that hosting platforms set. Without
// either, only this computer can connect.
func listenAddr(getenv func(string) string) string {
	if addr := getenv("ADDR"); addr != "" {
		return addr
	}
	if port := getenv("PORT"); port != "" {
		return ":" + port
	}
	return "127.0.0.1:8080"
}
