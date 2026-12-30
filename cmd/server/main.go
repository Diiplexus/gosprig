package main

import (
	"bufio"
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Diiplexus/gosprig/internal/db"
	httpserver "github.com/Diiplexus/gosprig/internal/http"
)

func main() {
	migrateOnly := flag.Bool("migrate", false, "run database migrations and exit")
	healthcheck := flag.Bool("healthcheck", false, "probe local /healthz and exit (for container HEALTHCHECK)")
	flag.Parse()

	loadDotEnv(".env")

	if *healthcheck {
		os.Exit(runHealthcheck())
	}

	cfg := httpserver.LoadConfig()

	sqlDB, err := openDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v\nStart Postgres with `docker compose up -d db`, or unset DATABASE_URL to serve the landing page without a database.", err)
	}
	if sqlDB != nil {
		defer sqlDB.Close()
		if err := db.Migrate(sqlDB); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		log.Printf("migrations applied")
	}

	if *migrateOnly {
		if sqlDB == nil {
			log.Fatal("DATABASE_URL is required to migrate")
		}
		return
	}

	app := httpserver.New(cfg, sqlDB)
	httpSrv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("%s listening on %s", cfg.ProductName, cfg.HTTPAddr)
		errCh <- httpSrv.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	case sig := <-sigCh:
		log.Printf("shutting down (%s)", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(ctx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}
}

func openDB(databaseURL string) (*sql.DB, error) {
	if strings.TrimSpace(databaseURL) == "" {
		log.Printf("DATABASE_URL unset; serving without Postgres")
		return nil, nil
	}
	return db.WaitOpen(databaseURL, 30*time.Second)
}

func runHealthcheck() int {
	addr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if addr == "" {
		addr = ":8080"
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: invalid HTTP_ADDR %q: %v\n", addr, err)
		return 1
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	url := "http://" + net.JoinHostPort(host, port) + "/healthz"
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck: status %d\n", resp.StatusCode)
		return 1
	}
	return 0
}

// loadDotEnv sets missing environment variables from a local .env file.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}
