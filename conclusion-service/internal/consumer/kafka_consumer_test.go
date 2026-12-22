package consumer

import (
	"context"
	"errors"
	"testing"

	"auto_PP/conclusion-service/internal/models"
)

type generatorStub struct {
	id    int64
	calls int
	err   error
}

func (s *generatorStub) GenerateByID(ctx context.Context, id int64) (models.Conclusion, error) {
	s.id = id
	s.calls++
	return models.Conclusion{ID: 8, InspectionID: id}, s.err
}

func TestProcessEvent(t *testing.T) {
	failure := errors.New("conclusion generation failed")
	for _, tc := range []struct {
		name, event string
		serviceErr  error
		wantCalls   int
		wantID      int64
		wantErr     error
	}{
		{"valid", `{"inspection_id":11}`, nil, 1, 11, nil},
		{"invalid JSON", `{`, nil, 0, 0, nil},
		{"missing ID", `{}`, nil, 0, 0, nil},
		{"negative ID", `{"inspection_id":-1}`, nil, 0, 0, nil},
		{"service failure is retried", `{"inspection_id":11}`, failure, 1, 11, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &generatorStub{err: tc.serviceErr}
			err := processEvent(context.Background(), []byte(tc.event), stub)
			if !errors.Is(err, tc.wantErr) || stub.calls != tc.wantCalls || stub.id != tc.wantID {
				t.Fatalf("error=%v, generator=%+v", err, stub)
			}
		})
	}
}
