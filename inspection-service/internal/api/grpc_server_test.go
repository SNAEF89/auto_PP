package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"auto_PP/inspection-service/internal/models"
	"auto_PP/inspection-service/internal/pb/inspectionpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestInspectionResponsePreservesCheckValues(t *testing.T) {
	passed, failed := true, false
	created := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	item := models.Inspection{
		ID: 1, VehicleID: 2, Status: "draft", CreatedAt: created,
		InspectionChecks: models.InspectionChecks{BrakesOK: &passed, TiresOK: &failed},
	}
	result := inspectionResponse(item)
	if result.Id != 1 || result.VehicleId != 2 || result.Status != "draft" {
		t.Fatalf("incorrect inspection: %v", result)
	}
	if result.BrakesOk == nil || !*result.BrakesOk || result.TiresOk == nil || *result.TiresOk || result.LightsOk != nil {
		t.Fatalf("incorrect check values: %v", result)
	}
	if result.CreatedAt != "2026-12-21T12:00:00Z" || result.CompletedAt != nil {
		t.Fatalf("incorrect dates: %v", result)
	}
	item.CompletedAt = &created
	if result = inspectionResponse(item); result.GetCompletedAt() != "2026-12-21T12:00:00Z" {
		t.Fatalf("incorrect completion time: %v", result)
	}
}

func TestGRPCErrorCodes(t *testing.T) {
	cases := []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.OK},
		{models.ErrInvalidVehicle, codes.InvalidArgument},
		{models.ErrInvalidID, codes.InvalidArgument},
		{models.ErrInvalidInspectionID, codes.InvalidArgument},
		{models.ErrInspectionIncomplete, codes.InvalidArgument},
		{models.ErrVehicleNotFound, codes.NotFound},
		{models.ErrInspectionNotFound, codes.NotFound},
		{models.ErrDuplicateVIN, codes.AlreadyExists},
		{models.ErrInspectionCompleted, codes.Aborted},
		{models.ErrInspectionConflict, codes.Aborted},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("database failure"), codes.Internal},
	}
	for _, tc := range cases {
		if code := status.Code(grpcError(tc.err)); code != tc.want {
			t.Errorf("error %v: got %s, want %s", tc.err, code, tc.want)
		}
	}
}

type checkServiceStub struct {
	inspectionService
	id     int64
	checks models.InspectionChecks
}

func (s *checkServiceStub) UpdateChecks(ctx context.Context, id int64, checks models.InspectionChecks) (models.Inspection, error) {
	s.id = id
	s.checks = checks
	return models.Inspection{ID: id, InspectionChecks: checks}, nil
}

func TestUpdateChecksUsesOptionalFields(t *testing.T) {
	stub := &checkServiceStub{}
	server := NewGRPCServer(nil, stub)
	passed, failed := true, false
	result, err := server.UpdateChecks(context.Background(), &inspectionpb.UpdateChecksRequest{
		InspectionId: 7,
		Checks:       &inspectionpb.InspectionChecks{BrakesOk: &passed, TiresOk: &failed},
	})
	if err != nil {
		t.Fatal(err)
	}
	if stub.id != 7 || stub.checks.BrakesOK == nil || !*stub.checks.BrakesOK || stub.checks.TiresOK == nil || *stub.checks.TiresOK || stub.checks.LightsOK != nil {
		t.Fatalf("wrong values sent to the service: %+v", stub.checks)
	}
	if result.Id != 7 || result.TiresOk == nil || *result.TiresOk || result.LightsOk != nil {
		t.Fatalf("wrong response: %v", result)
	}
}
