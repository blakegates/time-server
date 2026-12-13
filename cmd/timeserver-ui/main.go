package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/blakegates/time-server/internal/chrony"
	"github.com/blakegates/time-server/internal/collector"
	"github.com/blakegates/time-server/internal/server"
)

var version = "dev"

func main() {
	var (
		listenAddr   = flag.String("listen", envOr("LISTEN_ADDR", ":8080"), "HTTP listen address")
		chronycPath  = flag.String("chronyc", envOr("CHRONYC_BIN", "chronyc"), "Path to chronyc binary")
		pollInterval = flag.Duration("poll", envDuration("POLL_INTERVAL", 5*time.Second), "Interval between chronyc polls")
		historySize  = flag.Int("history", 360, "Number of historical samples to retain in memory")
		mockMode     = flag.Bool("mock", envBool("MOCK_CHRONY"), "Use simulated Stratum 2/NTS telemetry instead of chronyc")
	)
	flag.Parse()

	var client chrony.Client
	if *mockMode {
		log.Printf("starting timeserver-ui %s in MOCK mode", version)
		client = chrony.NewMockClient()
	} else {
		log.Printf("starting timeserver-ui %s using %s", version, *chronycPath)
		client = chrony.NewExecClient(*chronycPath, 3*time.Second)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	poller := collector.NewPoller(client, *pollInterval, *historySize, version)
	poller.PollOnce(ctx)
	go poller.Run(ctx)

	httpSrv := &http.Server{
		Addr:              *listenAddr,
		Handler:           server.NewHandler(poller),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("listening on %s (dashboard: /, metrics: /metrics, health: /healthz)", *listenAddr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down gracefully...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envBool(key string) bool {
	v := os.Getenv(key)
	return v == "1" || v == "true" || v == "TRUE" || v == "yes"
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
