package main

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"google.golang.org/grpc"
)

type stubAddress string

func (a stubAddress) Network() string { return "tcp" }
func (a stubAddress) String() string  { return string(a) }

type stubListener struct {
	address string
	closed  bool
}

func (l *stubListener) Accept() (net.Conn, error) { return nil, errors.New("stub listener") }
func (l *stubListener) Close() error              { l.closed = true; return nil }
func (l *stubListener) Addr() net.Addr            { return stubAddress(l.address) }

func mockOpen(t *testing.T) (func(string) (*sql.DB, error), sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectClose()
	return func(name string) (*sql.DB, error) {
		if name != "conclusion_db" {
			t.Errorf("wrong database: %s", name)
		}
		return db, nil
	}, mock
}

func TestRunDatabaseFailure(t *testing.T) {
	failure := errors.New("database unavailable")
	err := run(context.Background(), func(string) (*sql.DB, error) {
		return nil, failure
	}, nil, nil)
	if !errors.Is(err, failure) {
		t.Fatalf("error=%v", err)
	}
}

func TestRunListenerFailure(t *testing.T) {
	failure := errors.New("address already in use")
	for _, failAt := range []int{1, 2} {
		open, mock := mockOpen(t)
		first := &stubListener{address: "127.0.0.1:12345"}
		calls := 0
		err := run(context.Background(), open, func(network, address string) (net.Listener, error) {
			calls++
			if calls == failAt {
				return nil, failure
			}
			return first, nil
		}, nil)
		if !errors.Is(err, failure) || calls != failAt {
			t.Fatalf("listener calls=%d, error=%v", calls, err)
		}
		if failAt == 2 && !first.closed {
			t.Fatal("gRPC listener leaked")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRunWiring(t *testing.T) {
	failure := errors.New("server failure")
	for _, tc := range []struct {
		name, configured, expected string
		serveErr                   error
	}{
		{"defaults", "", "127.0.0.1:50052", nil},
		{"explicit address and server error", "0.0.0.0:12345", "0.0.0.0:12345", failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CONCLUSION_GRPC_LISTEN", tc.configured)
			t.Setenv("KAFKA_BROKER", "127.0.0.1:1")
			t.Setenv("KAFKA_TOPIC", "inspection.completed")
			t.Setenv("INSPECTION_GRPC_ADDRESS", tc.configured)
			open, mock := mockOpen(t)
			rpcListener := &stubListener{address: "127.0.0.1:12345"}
			httpListener := &stubListener{address: "127.0.0.1:12346"}
			calls := 0
			listen := func(network, address string) (net.Listener, error) {
				calls++
				if network != "tcp" {
					t.Errorf("network=%s", network)
				}
				if calls == 1 {
					if address != tc.expected {
						t.Errorf("gRPC address=%s", address)
					}
					return rpcListener, nil
				}
				if address != ":8082" {
					t.Errorf("HTTP address=%s", address)
				}
				return httpListener, nil
			}
			served := false
			serve := func(ctx context.Context, h *http.Server, hl net.Listener, g *grpc.Server, gl net.Listener, worker func(context.Context)) error {
				served = true
				if hl != httpListener || gl != rpcListener || worker == nil {
					t.Fatal("wrong server dependencies")
				}
				workerCtx, cancel := context.WithCancel(ctx)
				cancel()
				worker(workerCtx)
				if _, ok := g.GetServiceInfo()["conclusion.ConclusionService"]; !ok {
					t.Fatal("gRPC service not registered")
				}
				w := httptest.NewRecorder()
				h.Handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/swagger/openapi.json", nil))
				if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "swagger") {
					t.Fatalf("Swagger status=%d", w.Code)
				}
				return tc.serveErr
			}
			err := run(context.Background(), open, listen, serve)
			if !errors.Is(err, tc.serveErr) || !served || calls != 2 || !rpcListener.closed || !httpListener.closed {
				t.Fatalf("error=%v served=%v calls=%d listeners closed=%v/%v", err, served, calls, rpcListener.closed, httpListener.closed)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRunInvalidGateway(t *testing.T) {
	t.Setenv("KAFKA_BROKER", "127.0.0.1:1")
	t.Setenv("KAFKA_TOPIC", "inspection.completed")
	open, mock := mockOpen(t)
	listener := &stubListener{address: "invalid-address"}
	err := run(context.Background(), open, func(string, string) (net.Listener, error) {
		return listener, nil
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "gateway") || !listener.closed {
		t.Fatalf("error=%v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

type httpRuntimeStub struct {
	done                   chan struct{}
	once                   sync.Once
	serveErr, shutdownErr  error
	shutdownCalled, closed bool
}

func (s *httpRuntimeStub) Serve(net.Listener) error {
	if s.serveErr != nil {
		return s.serveErr
	}
	<-s.done
	return http.ErrServerClosed
}
func (s *httpRuntimeStub) Shutdown(ctx context.Context) error {
	s.shutdownCalled = true
	s.once.Do(func() { close(s.done) })
	return s.shutdownErr
}
func (s *httpRuntimeStub) Close() error {
	s.closed = true
	s.once.Do(func() { close(s.done) })
	return nil
}

type grpcRuntimeStub struct {
	done    chan struct{}
	stopped bool
}

func (s *grpcRuntimeStub) Serve(net.Listener) error { <-s.done; return nil }
func (s *grpcRuntimeStub) Stop()                    { s.stopped = true; close(s.done) }

func TestSupervise(t *testing.T) {
	failure := errors.New("HTTP server failure")
	for _, tc := range []struct {
		name                           string
		cancelled                      bool
		serveErr, shutdownErr, wantErr error
	}{
		{"normal shutdown", true, nil, nil, nil},
		{"shutdown failure", true, nil, failure, failure},
		{"server failure", false, failure, nil, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if tc.cancelled {
				cancel()
			}
			h := &httpRuntimeStub{done: make(chan struct{}), serveErr: tc.serveErr, shutdownErr: tc.shutdownErr}
			g := &grpcRuntimeStub{done: make(chan struct{})}
			listener := &stubListener{address: "127.0.0.1:12345"}
			workerStopped := false
			err := supervise(ctx, h, listener, g, listener, func(ctx context.Context) {
				<-ctx.Done()
				workerStopped = true
			})
			if !errors.Is(err, tc.wantErr) || h.shutdownCalled != tc.cancelled || !h.closed || !g.stopped || !workerStopped {
				t.Fatalf("error=%v shutdown=%v httpClosed=%v grpcStopped=%v workerStopped=%v", err, h.shutdownCalled, h.closed, g.stopped, workerStopped)
			}
		})
	}
}

// Exercise the real HTTP and gRPC transports on ephemeral loopback ports.
// Kafka is replaced with a context-aware worker, and PostgreSQL with sqlmock.
func TestApplicationLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	t.Setenv("KAFKA_BROKER", "127.0.0.1:1")
	t.Setenv("KAFKA_TOPIC", "inspection.completed")
	open, mock := mockOpen(t)
	listen := func(string, string) (net.Listener, error) { return net.Listen("tcp4", "127.0.0.1:0") }
	serve := func(ctx context.Context, h *http.Server, hl net.Listener, g *grpc.Server, gl net.Listener, worker func(context.Context)) error {
		// This lifecycle test must not connect to a real Kafka broker.
		return serveServers(ctx, h, hl, g, gl, func(ctx context.Context) { <-ctx.Done() })
	}
	addresses := make(chan string, 2)
	result := make(chan error, 1)
	go func() {
		result <- run(ctx, open, func(network, address string) (net.Listener, error) {
			l, err := listen(network, address)
			if err == nil {
				addresses <- l.Addr().String()
			}
			return l, err
		}, serve)
	}()
	var httpAddress string
	for i := 0; i < 2; i++ {
		select {
		case address := <-addresses:
			httpAddress = address
		case err := <-result:
			t.Fatalf("startup failed: %v", err)
		case <-ctx.Done():
			t.Fatal("startup timeout")
		}
	}
	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+httpAddress+"/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("health status=%d", response.StatusCode)
	}
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("service did not stop")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
