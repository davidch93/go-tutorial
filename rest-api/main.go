package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/davidch93/go-tutorial/rest-api/endpoint"
	"github.com/davidch93/go-tutorial/rest-api/service"
)

// shutdownTimeout is how long requests in flight get to finish on shutdown.
const shutdownTimeout = 10 * time.Second

// validToken reports whether token is usable: not empty, and made only of
// visible ASCII characters. HTTP would allow more, but this keeps the token
// easy to copy into a header and rules out spaces and stray newlines.
func validToken(token string) bool {
	if token == "" {
		return false
	}
	for _, c := range []byte(token) {
		if c <= ' ' || c > '~' {
			return false
		}
	}
	return true
}

// requireToken rejects requests that do not carry "Authorization: Bearer <token>".
func requireToken(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, given, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		// The scheme name is case-insensitive. The comparison does not stop
		// at the first difference, so timing does not leak the token.
		if strings.EqualFold(scheme, "Bearer") && subtle.ConstantTimeCompare([]byte(given), []byte(token)) == 1 {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "missing or wrong token", http.StatusUnauthorized)
	})
}

// newRouter registers all routes using the standard library router.
// Every request needs "Authorization: Bearer <token>".
func newRouter(token string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /people", endpoint.GetPeople)
	mux.HandleFunc("GET /people/{id}", endpoint.GetPerson)
	mux.HandleFunc("GET /find-people", endpoint.FindPeople)
	mux.HandleFunc("POST /people", endpoint.CreatePerson)
	mux.HandleFunc("PUT /people/{id}", endpoint.UpdatePerson)
	mux.HandleFunc("DELETE /people/{id}", endpoint.DeletePerson)
	return requireToken(token, mux)
}

// statusRecorder remembers the status code written by a handler.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// logRequests logs the method, path, status and duration of each request.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)
	})
}

// newServer returns an http.Server with timeouts, so slow clients cannot
// hold connections open forever.
func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

// serve serves on ln until ctx is cancelled, then stops accepting connections
// and gives requests in flight up to grace to finish.
func serve(ctx context.Context, srv *http.Server, ln net.Listener, grace time.Duration, logger *slog.Logger) error {
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	logger.Info("server started", "addr", ln.Addr().String())

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("server stopped")
	return nil
}

// parseConfig reads the listen address and the data file from args and the
// token from getenv. An empty dataPath means memory only.
func parseConfig(args []string, getenv func(string) string) (addr, dataPath, token string, err error) {
	fs := flag.NewFlagSet("rest-api", flag.ContinueOnError)
	fs.StringVar(&addr, "addr", "127.0.0.1:8000", "address to listen on")
	fs.StringVar(&dataPath, "data", "", "JSON file to load the people from and save them to (default: memory only)")
	if err := fs.Parse(args); err != nil {
		return "", "", "", err
	}
	token = getenv("REST_API_TOKEN")
	if !validToken(token) {
		return "", "", "", errors.New("REST_API_TOKEN must be set to the token clients send as a Bearer token, using visible ASCII characters without spaces")
	}
	return addr, dataPath, token, nil
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	addr, dataPath, token, err := parseConfig(os.Args[1:], os.Getenv)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		logger.Error("bad configuration", "error", err)
		os.Exit(1)
	}
	if dataPath != "" {
		if err := service.UseFile(dataPath); err != nil {
			logger.Error("load data failed", "error", err)
			os.Exit(1)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// After the first signal, restore default handling so a second Ctrl+C
	// exits at once instead of waiting for the grace period.
	go func() {
		<-ctx.Done()
		stop()
	}()

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("listen failed", "error", err)
		os.Exit(1)
	}
	srv := newServer(addr, logRequests(logger, newRouter(token)))
	if err := serve(ctx, srv, ln, shutdownTimeout, logger); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
