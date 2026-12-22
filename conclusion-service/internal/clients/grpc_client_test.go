package clients

import (
	"context"
	"errors"
	"testing"

	"auto_PP/conclusion-service/internal/models"
	"auto_PP/conclusion-service/internal/pb/inspectionpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type inspectionClientStub struct {
	inspectionpb.InspectionServiceClient
	id          int64
	hasDeadline bool
	response    *inspectionpb.Inspection
	err         error
}

func (s *inspectionClientStub) GetInspection(ctx context.Context, req *inspectionpb.GetInspectionRequest, opts ...grpc.CallOption) (*inspectionpb.Inspection, error) {
	s.id = req.GetInspectionId()
	_, s.hasDeadline = ctx.Deadline()
	return s.response, s.err
}

func TestGRPCInspectionClient(t *testing.T) {
	conn, err := grpc.NewClient("127.0.0.1:1", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if NewGRPCInspectionClient(conn).client == nil {
		t.Fatal("missing gRPC client")
	}

	yes, no := true, false
	stub := &inspectionClientStub{response: &inspectionpb.Inspection{
		Id: 12, Status: "completed", BrakesOk: &yes, SteeringOk: &yes, LightsOk: &no, TiresOk: &yes,
	}}
	client := &GRPCInspectionClient{client: stub}
	item, err := client.GetInspection(context.Background(), 12)
	if err != nil {
		t.Fatal(err)
	}
	if stub.id != 12 || !stub.hasDeadline || item.InspectionID != 12 || item.Status != "completed" ||
		item.BrakesOK == nil || !*item.BrakesOK || item.SteeringOK == nil || !*item.SteeringOK ||
		item.LightsOK == nil || *item.LightsOK || item.TiresOK == nil || !*item.TiresOK || item.WipersOK != nil {
		t.Fatalf("inspection=%+v, request=%+v", item, stub)
	}
}

func TestGRPCInspectionErrors(t *testing.T) {
	internal := status.Error(codes.Internal, "unexpected")
	for _, tc := range []struct{ err, want error }{
		{status.Error(codes.NotFound, "missing"), models.ErrInspectionNotFound},
		{status.Error(codes.InvalidArgument, "invalid"), models.ErrInvalidInspectionID},
		{status.Error(codes.Unavailable, "offline"), models.ErrInspectionUnavailable},
		{status.Error(codes.DeadlineExceeded, "timeout"), models.ErrInspectionTimeout},
		{internal, internal},
	} {
		client := &GRPCInspectionClient{client: &inspectionClientStub{err: tc.err}}
		_, err := client.GetInspection(context.Background(), 12)
		if !errors.Is(err, tc.want) {
			t.Errorf("error=%v, want %v", err, tc.want)
		}
	}
}
