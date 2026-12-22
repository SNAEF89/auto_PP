package api

import (
	"strings"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestUTF8JSON(t *testing.T) {
	m := &utf8JSON{JSONPb: &runtime.JSONPb{}}
	msg := wrapperspb.String("Техосмотр")
	if got := m.ContentType(msg); got != "application/json; charset=utf-8" {
		t.Fatalf("unexpected content type: %s", got)
	}
	data, err := m.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Техосмотр") {
		t.Fatalf("unexpected JSON: %s", data)
	}
}
