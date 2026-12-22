package api

import (
	"context"
	"errors"
	"testing"

	"auto_PP/conclusion-service/internal/models"
	pb "auto_PP/conclusion-service/internal/pb/conclusionpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type conclusionReadStub struct {
	item models.Conclusion
	id   int64
	err  error
}

func (s *conclusionReadStub) GenerateByID(context.Context, int64) (models.Conclusion, error) {
	return s.item, s.err
}
func (s *conclusionReadStub) GetAll(context.Context) ([]models.Conclusion, error) {
	return []models.Conclusion{s.item}, s.err
}
func (s *conclusionReadStub) GetByInspectionID(ctx context.Context, id int64) (models.Conclusion, error) {
	s.id = id
	return s.item, s.err
}

func TestConclusionReadOperations(t *testing.T) {
	ctx := context.Background()
	stub := &conclusionReadStub{item: models.Conclusion{ID: 5, InspectionID: 11, Passed: false, Comment: "Техосмотр не пройден."}}
	s := NewGRPCServer(stub)
	if h, err := s.Health(ctx, &pb.Empty{}); err != nil || h.Status != "ok" || h.Service != "conclusion" {
		t.Fatalf("health=%v error=%v", h, err)
	}
	item, err := s.GetConclusion(ctx, &pb.InspectionRequest{InspectionId: 11})
	if err != nil || item.Id != 5 || item.InspectionId != 11 || item.Passed || stub.id != 11 {
		t.Fatalf("item=%v error=%v id=%d", item, err, stub.id)
	}
	list, err := s.ListConclusions(ctx, &pb.Empty{})
	if err != nil || len(list.Conclusions) != 1 || list.Conclusions[0].Id != 5 {
		t.Fatalf("list=%v error=%v", list, err)
	}
	stub.err = models.ErrConclusionNotFound
	if _, err := s.GetConclusion(ctx, &pb.InspectionRequest{InspectionId: 99}); status.Code(err) != codes.NotFound {
		t.Fatalf("unexpected error: %v", err)
	}
	stub.err = errors.New("database failure")
	if _, err := s.ListConclusions(ctx, &pb.Empty{}); status.Code(err) != codes.Internal {
		t.Fatalf("unexpected error: %v", err)
	}
}
