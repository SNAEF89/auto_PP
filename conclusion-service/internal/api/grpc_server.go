package api

import (
	"context"
	"errors"
	"log"
	"time"

	"auto_PP/conclusion-service/internal/models"
	"auto_PP/conclusion-service/internal/pb/conclusionpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type conclusionService interface {
	GenerateByID(ctx context.Context, id int64) (models.Conclusion, error)
	GetAll(ctx context.Context) ([]models.Conclusion, error)
	GetByInspectionID(ctx context.Context, id int64) (models.Conclusion, error)
}

type GRPCServer struct {
	conclusionpb.UnimplementedConclusionServiceServer
	service conclusionService
}

func NewGRPCServer(service conclusionService) *GRPCServer {
	return &GRPCServer{service: service}
}

func (s *GRPCServer) Health(context.Context, *conclusionpb.Empty) (*conclusionpb.HealthResponse, error) {
	return &conclusionpb.HealthResponse{Service: "conclusion", Status: "ok"}, nil
}

func (s *GRPCServer) GetConclusion(ctx context.Context, req *conclusionpb.InspectionRequest) (*conclusionpb.Conclusion, error) {
	item, err := s.service.GetByInspectionID(ctx, req.GetInspectionId())
	if err != nil {
		return nil, grpcError(err)
	}
	return conclusionResponse(item), nil
}

func (s *GRPCServer) ListConclusions(ctx context.Context, req *conclusionpb.Empty) (*conclusionpb.ConclusionList, error) {
	items, err := s.service.GetAll(ctx)
	if err != nil {
		return nil, grpcError(err)
	}
	result := &conclusionpb.ConclusionList{Conclusions: make([]*conclusionpb.Conclusion, 0, len(items))}
	for _, item := range items {
		result.Conclusions = append(result.Conclusions, conclusionResponse(item))
	}
	return result, nil
}

func (s *GRPCServer) Generate(ctx context.Context, req *conclusionpb.InspectionRequest) (*conclusionpb.Conclusion, error) {
	item, err := s.service.GenerateByID(ctx, req.GetInspectionId())
	if err != nil {
		return nil, grpcError(err)
	}
	return conclusionResponse(item), nil
}

func conclusionResponse(item models.Conclusion) *conclusionpb.Conclusion {
	return &conclusionpb.Conclusion{
		Id: item.ID, InspectionId: item.InspectionID, Passed: item.Passed,
		Comment: item.Comment, CreatedAt: item.CreatedAt.Format(time.RFC3339Nano),
	}
}

func grpcError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, models.ErrInvalidInspectionID), errors.Is(err, models.ErrInspectionNotCompleted),
		errors.Is(err, models.ErrIncompleteChecks):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrConclusionNotFound), errors.Is(err, models.ErrInspectionNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrInspectionUnavailable):
		return status.Error(codes.Unavailable, err.Error())
	case errors.Is(err, models.ErrInspectionTimeout):
		return status.Error(codes.DeadlineExceeded, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		log.Println(err)
		return status.Error(codes.Internal, "internal server error")
	}
}
