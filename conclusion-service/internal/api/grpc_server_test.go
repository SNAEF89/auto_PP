package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"auto_PP/conclusion-service/internal/models"
	"auto_PP/conclusion-service/internal/pb/conclusionpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestConclusionResponse(t *testing.T) {
	item := models.Conclusion{ID: 6, InspectionID: 10, Passed: false, Comment: "Техосмотр не пройден.", CreatedAt: time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)}
	result := conclusionResponse(item)
	if result.Id != 6 || result.InspectionId != 10 || result.Passed || result.Comment != item.Comment || result.CreatedAt != "2026-12-21T12:00:00Z" {
		t.Fatalf("incorrect conclusion: %v", result)
	}
}

func TestGRPCErrorCodes(t *testing.T) {
	cases := []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.OK},
		{models.ErrInvalidInspectionID, codes.InvalidArgument},
		{models.ErrInspectionNotCompleted, codes.InvalidArgument},
		{models.ErrIncompleteChecks, codes.InvalidArgument},
		{models.ErrConclusionNotFound, codes.NotFound},
		{models.ErrInspectionNotFound, codes.NotFound},
		{models.ErrInspectionUnavailable, codes.Unavailable},
		{models.ErrInspectionTimeout, codes.DeadlineExceeded},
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

type conclusionServiceStub struct {
	conclusionService
	id   int64
	item models.Conclusion
	err  error
}

func (s *conclusionServiceStub) GenerateByID(ctx context.Context, id int64) (models.Conclusion, error) {
	s.id = id
	return s.item, s.err
}

func TestGenerateUsesInspectionID(t *testing.T) {
	stub := &conclusionServiceStub{item: models.Conclusion{ID: 1, InspectionID: 9, Passed: true}}
	server := NewGRPCServer(stub)
	request := &conclusionpb.InspectionRequest{InspectionId: 9}
	result, err := server.Generate(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if stub.id != 9 || result.InspectionId != 9 || !result.Passed {
		t.Fatalf("wrong response: %v", result)
	}
	stub.err = models.ErrInspectionNotCompleted
	if _, err = server.Generate(context.Background(), request); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("wanted InvalidArgument, got %v", err)
	}
}
