package inspection

import (
	"context"
	"errors"
	"log"

	"auto_PP/inspection-service/internal/pb/inspectionpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCServer struct {
	inspectionpb.UnimplementedInspectionServiceServer
	service *InspectionService
}

func NewGRPCServer(service *InspectionService) *GRPCServer {
	return &GRPCServer{service: service}
}

func (s *GRPCServer) GetInspection(
	ctx context.Context,
	req *inspectionpb.GetInspectionRequest,
) (*inspectionpb.GetInspectionResponse, error) {
	item, err := s.service.GetByID(ctx, req.GetInspectionId())

	switch {
	case errors.Is(err, ErrInvalidInspectionID):
		return nil, status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, ErrInspectionNotFound):
		return nil, status.Error(codes.NotFound, err.Error())

	case err != nil:
		log.Println(err)
		return nil, status.Error(codes.Internal, "internal server error")
	}

	log.Printf("gRPC: inspection %d requested", item.ID)

	response := &inspectionpb.GetInspectionResponse{
		InspectionId: item.ID,
		Status:       item.Status,
		BrakesOk:     item.BrakesOK,
		SteeringOk:   item.SteeringOK,
		LightsOk:     item.LightsOK,
		TiresOk:      item.TiresOK,
		WipersOk:     item.WipersOK,
	}

	return response, nil
}
