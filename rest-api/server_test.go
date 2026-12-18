package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davidch93/go-tutorial/rest-api/endpoint"
	"github.com/davidch93/go-tutorial/rest-api/service"
)

// syncBuffer is a bytes.Buffer safe for use by the logger and the test.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestServerTimeoutsAreSet(t *testing.T) {
	srv := newServer(":0", newRouter(testToken))
	if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.WriteTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Errorf("timeouts not all set: %+v", srv)
	}
}

func TestReadHeaderTimeoutClosesSlowClient(t *testing.T) {
	srv := newServer("", newRouter(testToken))
	srv.ReadHeaderTimeout = 50 * time.Millisecond
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, srv, ln, time.Second, slog.New(slog.DiscardHandler)) }()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.Write([]byte("GET /people HTTP/1.1\r\nHost: x\r\n")) // headers never finish
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.ReadAll(conn); err != nil {
		t.Errorf("server did not close the slow connection: %v", err)
	}

	cancel()
	if err := <-done; err != nil {
		t.Errorf("serve = %v", err)
	}
}

func TestCreatePersonBodyTooLarge(t *testing.T) {
	service.Reset()
	big := `{"id":"9","firstname":"` + strings.Repeat("a", endpoint.MaxBodyBytes) + `"}`
	if rec := do(t, "POST", "/people", big); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", rec.Code)
	}
	if n := len(service.GetPeople()); n != 3 {
		t.Errorf("people count = %d, want 3", n)
	}
}

func TestLogRequests(t *testing.T) {
	var out syncBuffer
	logger := slog.New(slog.NewTextHandler(&out, nil))
	h := logRequests(logger, newRouter(testToken))

	service.Reset()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/people/999", nil)
	req.Header.Set("Authorization", "Bearer "+testToken)
	h.ServeHTTP(rec, req)

	line := out.String()
	for _, want := range []string{"method=GET", "path=/people/999", "status=404", "duration="} {
		if !strings.Contains(line, want) {
			t.Errorf("log %q missing %q", line, want)
		}
	}
}

func TestShutdownLetsInFlightRequestFinish(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		io.WriteString(w, "done")
	})

	var out syncBuffer
	logger := slog.New(slog.NewTextHandler(&out, nil))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, newServer("", mux), ln, 5*time.Second, logger) }()

	type result struct {
		body string
		err  error
	}
	resCh := make(chan result, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			resCh <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		resCh <- result{string(b), err}
	}()

	<-started
	cancel() // like SIGTERM while the request is in flight

	select {
	case err := <-done:
		t.Fatalf("serve returned before the request finished: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)

	if res := <-resCh; res.err != nil || res.body != "done" {
		t.Errorf("in-flight request = %q, %v; want done", res.body, res.err)
	}
	if err := <-done; err != nil {
		t.Errorf("serve = %v, want nil", err)
	}
	log := out.String()
	for _, want := range []string{"server started", "addr=127.0.0.1:", "shutting down", "server stopped"} {
		if !strings.Contains(log, want) {
			t.Errorf("log %q missing %q", log, want)
		}
	}
}

func TestCreatePersonBodyTooLargeWithSmallJSON(t *testing.T) {
	service.Reset()
	small := `{"id":"9","firstname":"B"}`
	over := small + strings.Repeat(" ", endpoint.MaxBodyBytes)
	if rec := do(t, "POST", "/people", over); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", rec.Code)
	}
	if n := len(service.GetPeople()); n != 3 {
		t.Errorf("people count = %d, want 3", n)
	}
}

func TestCreatePersonTrailingWhitespaceUnderCap(t *testing.T) {
	service.Reset()
	body := `{"id":"9","firstname":"B"}` + strings.Repeat(" ", 1024)
	if rec := do(t, "POST", "/people", body); rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201", rec.Code)
	}
}

func TestCreatePersonBodyTooLargeWithInvalidJSON(t *testing.T) {
	service.Reset()
	over := "not json" + strings.Repeat(" ", endpoint.MaxBodyBytes)
	if rec := do(t, "POST", "/people", over); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", rec.Code)
	}
}
