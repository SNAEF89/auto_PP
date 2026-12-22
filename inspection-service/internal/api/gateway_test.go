package api

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"auto_PP/inspection-service/internal/pb/inspectionpb"
	"google.golang.org/grpc"
)

func TestGatewayInvalidAddress(t *testing.T) {
	if handler, err := NewGateway(context.Background(), "invalid-address"); err == nil || handler != nil {
		t.Fatalf("handler=%v, error=%v", handler, err)
	}
}

// This is an in-process transport test; it starts no database or Kafka broker.
func TestGatewayHealth(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	inspectionpb.RegisterInspectionServiceServer(server, NewGRPCServer(nil, nil))
	done := make(chan struct{})
	go func() { defer close(done); _ = server.Serve(listener) }()
	defer func() { server.Stop(); <-done }()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	for _, addr := range []string{listener.Addr().String(), net.JoinHostPort("0.0.0.0", port)} {
		t.Run(addr, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			gateway, err := NewGateway(ctx, addr)
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/health", nil).WithContext(ctx)
			gateway.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("status=%d, body=%s", w.Code, w.Body.String())
			}
			if got := w.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type=%q", got)
			}
			var body map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["service"] != "inspection" || body["status"] != "ok" {
				t.Fatalf("body=%v", body)
			}
		})
	}
}
