package api

import (
	"context"
	"net"
	"net/http"

	"auto_PP/inspection-service/internal/pb/inspectionpb"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
)

// Explicit UTF-8 keeps JSON readable in older HTTP clients (including Windows PowerShell 5.1).
type utf8JSON struct {
	*runtime.JSONPb
}

func (*utf8JSON) ContentType(any) string {
	return "application/json; charset=utf-8"
}

func NewGateway(ctx context.Context, address string) (http.Handler, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		address = net.JoinHostPort("127.0.0.1", port)
	}
	mux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &utf8JSON{
			JSONPb: &runtime.JSONPb{
				MarshalOptions: protojson.MarshalOptions{
					UseProtoNames:   true,
					EmitUnpopulated: true,
				},
				UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: false},
			},
		}),
	)
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := inspectionpb.RegisterInspectionServiceHandlerFromEndpoint(ctx, mux, address, opts); err != nil {
		return nil, err
	}
	return http.MaxBytesHandler(mux, 4096), nil
}
