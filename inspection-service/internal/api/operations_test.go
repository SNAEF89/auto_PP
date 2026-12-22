package api

import (
	"context"
	"errors"
	"testing"

	"auto_PP/inspection-service/internal/models"
	pb "auto_PP/inspection-service/internal/pb/inspectionpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type vehicleAPIStub struct {
	item    models.Vehicle
	created models.Vehicle
	id      int64
	err     error
}

func (s *vehicleAPIStub) Create(ctx context.Context, item *models.Vehicle) error {
	s.created = *item
	item.ID = s.item.ID
	return s.err
}
func (s *vehicleAPIStub) GetAll(context.Context) ([]models.Vehicle, error) {
	return []models.Vehicle{s.item}, s.err
}
func (s *vehicleAPIStub) GetByID(ctx context.Context, id int64) (models.Vehicle, error) {
	s.id = id
	return s.item, s.err
}

type inspectionAPIStub struct {
	item   models.Inspection
	id     int64
	checks models.InspectionChecks
	err    error
}

func (s *inspectionAPIStub) Create(ctx context.Context, vehicleID int64) (models.Inspection, error) {
	s.id = vehicleID
	return s.item, s.err
}
func (s *inspectionAPIStub) GetAll(context.Context) ([]models.Inspection, error) {
	return []models.Inspection{s.item}, s.err
}
func (s *inspectionAPIStub) GetByID(ctx context.Context, id int64) (models.Inspection, error) {
	s.id = id
	return s.item, s.err
}
func (s *inspectionAPIStub) UpdateChecks(ctx context.Context, id int64, checks models.InspectionChecks) (models.Inspection, error) {
	s.id = id
	s.checks = checks
	return s.item, s.err
}
func (s *inspectionAPIStub) Complete(ctx context.Context, id int64) (models.Inspection, error) {
	s.id = id
	s.item.Status = "completed"
	return s.item, s.err
}

func TestVehicleAPIOperations(t *testing.T) {
	ctx := context.Background()
	item := models.Vehicle{ID: 7, VIN: "XTA219010N0123456", PlateNumber: "А123ВС59", Brand: "Lada", Model: "Granta"}
	stub := &vehicleAPIStub{item: item}
	s := NewGRPCServer(stub, nil)
	if health, err := s.Health(ctx, &pb.Empty{}); err != nil || health.Service != "inspection" || health.Status != "ok" {
		t.Fatalf("health=%v error=%v", health, err)
	}
	created, err := s.CreateVehicle(ctx, &pb.CreateVehicleRequest{Vin: item.VIN, PlateNumber: item.PlateNumber, Brand: item.Brand, Model: item.Model})
	if err != nil || created.Id != item.ID || created.Vin != item.VIN || created.PlateNumber != item.PlateNumber || stub.created.VIN != item.VIN || stub.created.Brand != item.Brand || stub.created.Model != item.Model {
		t.Fatalf("created=%v input=%+v error=%v", created, stub.created, err)
	}
	list, err := s.ListVehicles(ctx, &pb.Empty{})
	if err != nil || len(list.Vehicles) != 1 || list.Vehicles[0].Id != item.ID {
		t.Fatalf("list=%v error=%v", list, err)
	}
	got, err := s.GetVehicle(ctx, &pb.GetVehicleRequest{Id: 7})
	if err != nil || got.Id != item.ID || stub.id != 7 {
		t.Fatalf("got=%v error=%v id=%d", got, err, stub.id)
	}
	stub.err = models.ErrDuplicateVIN
	if _, err := s.CreateVehicle(ctx, &pb.CreateVehicleRequest{}); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("unexpected error: %v", err)
	}
	stub.err = errors.New("database failure")
	if _, err := s.ListVehicles(ctx, &pb.Empty{}); status.Code(err) != codes.Internal {
		t.Fatalf("unexpected error: %v", err)
	}
	stub.err = models.ErrVehicleNotFound
	if _, err := s.GetVehicle(ctx, &pb.GetVehicleRequest{Id: 99}); status.Code(err) != codes.NotFound {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInspectionAPIOperations(t *testing.T) {
	ctx := context.Background()
	stub := &inspectionAPIStub{item: models.Inspection{ID: 11, VehicleID: 7, Status: "draft"}}
	s := NewGRPCServer(nil, stub)
	item, err := s.CreateInspection(ctx, &pb.CreateInspectionRequest{VehicleId: 7})
	if err != nil || item.Id != 11 || item.VehicleId != 7 || item.Status != "draft" || stub.id != 7 {
		t.Fatalf("item=%v error=%v id=%d", item, err, stub.id)
	}
	list, err := s.ListInspections(ctx, &pb.Empty{})
	if err != nil || len(list.Inspections) != 1 || list.Inspections[0].Id != 11 {
		t.Fatalf("list=%v error=%v", list, err)
	}
	req := &pb.GetInspectionRequest{InspectionId: 11}
	item, err = s.GetInspection(ctx, req)
	if err != nil || item.Id != 11 || stub.id != 11 {
		t.Fatalf("item=%v error=%v id=%d", item, err, stub.id)
	}
	item, err = s.CompleteInspection(ctx, req)
	if err != nil || item.Status != "completed" || stub.id != 11 {
		t.Fatalf("item=%v error=%v", item, err)
	}
	stub.err = models.ErrVehicleNotFound
	if _, err := s.CreateInspection(ctx, &pb.CreateInspectionRequest{VehicleId: 99}); status.Code(err) != codes.NotFound {
		t.Fatalf("unexpected error: %v", err)
	}
	stub.err = errors.New("database failure")
	if _, err := s.ListInspections(ctx, &pb.Empty{}); status.Code(err) != codes.Internal {
		t.Fatalf("unexpected error: %v", err)
	}
	stub.err = models.ErrInspectionNotFound
	if _, err := s.GetInspection(ctx, req); status.Code(err) != codes.NotFound {
		t.Fatalf("unexpected error: %v", err)
	}
	stub.err = models.ErrInspectionIncomplete
	if _, err := s.UpdateChecks(ctx, &pb.UpdateChecksRequest{InspectionId: 11}); status.Code(err) != codes.InvalidArgument || stub.checks.BrakesOK != nil {
		t.Fatalf("unexpected error: %v, checks=%+v", err, stub.checks)
	}
	stub.err = models.ErrInspectionCompleted
	if _, err := s.CompleteInspection(ctx, req); status.Code(err) != codes.Aborted {
		t.Fatalf("unexpected error: %v", err)
	}
}
