package api

import (
	"context"
	"errors"
	"log"
	"time"

	"auto_PP/inspection-service/internal/models"
	"auto_PP/inspection-service/internal/pb/inspectionpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type vehicleService interface {
	Create(ctx context.Context, vehicle *models.Vehicle) error
	GetAll(ctx context.Context) ([]models.Vehicle, error)
	GetByID(ctx context.Context, id int64) (models.Vehicle, error)
}

type inspectionService interface {
	Create(ctx context.Context, vehicleID int64) (models.Inspection, error)
	GetAll(ctx context.Context) ([]models.Inspection, error)
	GetByID(ctx context.Context, id int64) (models.Inspection, error)
	UpdateChecks(ctx context.Context, id int64, checks models.InspectionChecks) (models.Inspection, error)
	Complete(ctx context.Context, id int64) (models.Inspection, error)
}

type GRPCServer struct {
	inspectionpb.UnimplementedInspectionServiceServer
	vehicles    vehicleService
	inspections inspectionService
}

func NewGRPCServer(vehicles vehicleService, inspections inspectionService) *GRPCServer {
	return &GRPCServer{vehicles: vehicles, inspections: inspections}
}

func (s *GRPCServer) Health(context.Context, *inspectionpb.Empty) (*inspectionpb.HealthResponse, error) {
	return &inspectionpb.HealthResponse{Service: "inspection", Status: "ok"}, nil
}

func (s *GRPCServer) CreateVehicle(ctx context.Context, req *inspectionpb.CreateVehicleRequest) (*inspectionpb.Vehicle, error) {
	item := models.Vehicle{
		VIN:         req.GetVin(),
		PlateNumber: req.GetPlateNumber(),
		Brand:       req.GetBrand(),
		Model:       req.GetModel(),
	}
	if err := s.vehicles.Create(ctx, &item); err != nil {
		return nil, grpcError(err)
	}
	return vehicleResponse(item), nil
}

func (s *GRPCServer) ListVehicles(ctx context.Context, req *inspectionpb.Empty) (*inspectionpb.VehicleList, error) {
	items, err := s.vehicles.GetAll(ctx)
	if err != nil {
		return nil, grpcError(err)
	}
	result := &inspectionpb.VehicleList{Vehicles: make([]*inspectionpb.Vehicle, 0, len(items))}
	for _, item := range items {
		result.Vehicles = append(result.Vehicles, vehicleResponse(item))
	}
	return result, nil
}

func (s *GRPCServer) GetVehicle(ctx context.Context, req *inspectionpb.GetVehicleRequest) (*inspectionpb.Vehicle, error) {
	item, err := s.vehicles.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return vehicleResponse(item), nil
}

func (s *GRPCServer) CreateInspection(ctx context.Context, req *inspectionpb.CreateInspectionRequest) (*inspectionpb.Inspection, error) {
	item, err := s.inspections.Create(ctx, req.GetVehicleId())
	if err != nil {
		return nil, grpcError(err)
	}
	return inspectionResponse(item), nil
}

func (s *GRPCServer) ListInspections(ctx context.Context, req *inspectionpb.Empty) (*inspectionpb.InspectionList, error) {
	items, err := s.inspections.GetAll(ctx)
	if err != nil {
		return nil, grpcError(err)
	}
	result := &inspectionpb.InspectionList{Inspections: make([]*inspectionpb.Inspection, 0, len(items))}
	for _, item := range items {
		result.Inspections = append(result.Inspections, inspectionResponse(item))
	}
	return result, nil
}

func (s *GRPCServer) GetInspection(ctx context.Context, req *inspectionpb.GetInspectionRequest) (*inspectionpb.Inspection, error) {
	item, err := s.inspections.GetByID(ctx, req.GetInspectionId())
	if err != nil {
		return nil, grpcError(err)
	}
	log.Printf("gRPC: inspection %d requested", item.ID)
	return inspectionResponse(item), nil
}

func (s *GRPCServer) UpdateChecks(ctx context.Context, req *inspectionpb.UpdateChecksRequest) (*inspectionpb.Inspection, error) {
	var checks models.InspectionChecks
	if data := req.GetChecks(); data != nil {
		// false is a failed check; nil is a check without a result.
		checks.BrakesOK = data.BrakesOk
		checks.SteeringOK = data.SteeringOk
		checks.LightsOK = data.LightsOk
		checks.TiresOK = data.TiresOk
		checks.WipersOK = data.WipersOk
	}
	item, err := s.inspections.UpdateChecks(ctx, req.GetInspectionId(), checks)
	if err != nil {
		return nil, grpcError(err)
	}
	return inspectionResponse(item), nil
}

func (s *GRPCServer) CompleteInspection(ctx context.Context, req *inspectionpb.GetInspectionRequest) (*inspectionpb.Inspection, error) {
	item, err := s.inspections.Complete(ctx, req.GetInspectionId())
	if err != nil {
		return nil, grpcError(err)
	}
	return inspectionResponse(item), nil
}

func vehicleResponse(item models.Vehicle) *inspectionpb.Vehicle {
	return &inspectionpb.Vehicle{
		Id: item.ID, Vin: item.VIN, PlateNumber: item.PlateNumber,
		Brand: item.Brand, Model: item.Model,
	}
}

func inspectionResponse(item models.Inspection) *inspectionpb.Inspection {
	result := &inspectionpb.Inspection{
		Id: item.ID, VehicleId: item.VehicleID, Status: item.Status,
		BrakesOk: item.BrakesOK, SteeringOk: item.SteeringOK,
		LightsOk: item.LightsOK, TiresOk: item.TiresOK, WipersOk: item.WipersOK,
		CreatedAt: item.CreatedAt.Format(time.RFC3339Nano),
	}
	if item.CompletedAt != nil {
		completed := item.CompletedAt.Format(time.RFC3339Nano)
		result.CompletedAt = &completed
	}
	return result
}

func grpcError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, models.ErrInvalidVehicle), errors.Is(err, models.ErrInvalidID),
		errors.Is(err, models.ErrInvalidInspectionID), errors.Is(err, models.ErrInspectionIncomplete):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrVehicleNotFound), errors.Is(err, models.ErrInspectionNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrDuplicateVIN):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, models.ErrInspectionCompleted), errors.Is(err, models.ErrInspectionConflict):
		return status.Error(codes.Aborted, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		log.Println(err)
		return status.Error(codes.Internal, "internal server error")
	}
}
