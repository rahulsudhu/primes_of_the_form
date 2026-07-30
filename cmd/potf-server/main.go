// Command potf-server serves the potf web app: the React UI (embedded at
// build time) plus a JSON API wrapping the same qf.Run the CLI uses.
//
// Usage:
//
//	potf-server [-addr :8080] [-compute-budget 10s] [-max-classes 512]
//
// Endpoints:
//
//	GET /api/v1/classify?n=5[&maxClasses=512]   the classification as JSON
//	GET /api/v1/healthz                         liveness probe
//	GET /                                       the web UI
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"potf/internal/server"
)

func main() {
	// PaaS hosts (Render, Railway, Cloud Run, …) assign the listen port via
	// the PORT environment variable; -addr still wins when given explicitly.
	defaultAddr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		defaultAddr = ":" + port
	}

	addr := flag.String("addr", defaultAddr, "listen address (default honors $PORT)")
	computeBudget := flag.Duration("compute-budget", 10*time.Second, "per-request classification time limit")
	maxClasses := flag.Int64("max-classes", 512, "default cap on enumerated congruence classes per request")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	handler := server.New(server.Options{
		ComputeBudget: *computeBudget,
		MaxClasses:    *maxClasses,
		Log:           log,
	})

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		// WriteTimeout must outlast the compute budget or slow classifications
		// would be cut off mid-response.
		WriteTimeout: *computeBudget + 5*time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("listening", "addr", *addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown on SIGINT/SIGTERM: stop accepting, drain in-flight
	// requests up to the compute budget, then exit.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), *computeBudget+5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("shutdown", "err", err)
		os.Exit(1)
	}
	log.Info("stopped")
}
