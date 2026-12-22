package service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"auto_PP/conclusion-service/internal/models"
)

type repositoryStub struct {
	created []models.Conclusion
	items   []models.Conclusion
	id      int64
	err     error
}

func (r *repositoryStub) Create(ctx context.Context, item models.Conclusion) (models.Conclusion, error) {
	r.created = append(r.created, item)
	item.ID = 5
	return item, r.err
}

func (r *repositoryStub) GetAll(context.Context) ([]models.Conclusion, error) { return r.items, r.err }
func (r *repositoryStub) GetByInspectionID(ctx context.Context, id int64) (models.Conclusion, error) {
	r.id = id
	if len(r.items) == 0 {
		return models.Conclusion{}, r.err
	}
	return r.items[0], r.err
}

type clientStub struct {
	id     int64
	calls  int
	result models.InspectionResult
	err    error
}

func (c *clientStub) GetInspection(ctx context.Context, id int64) (models.InspectionResult, error) {
	c.id = id
	c.calls++
	return c.result, c.err
}

func TestGenerateByID(t *testing.T) {
	result := validResult()
	result.LightsOK = boolPtr(false)
	client := &clientStub{result: result}
	repo := &repositoryStub{}
	svc := NewConclusionService(repo, client)
	item, err := svc.GenerateByID(context.Background(), result.InspectionID)
	if err != nil || item.ID != 5 || item.Passed || item.InspectionID != result.InspectionID || client.id != result.InspectionID || len(repo.created) != 1 {
		t.Fatalf("item=%+v, error=%v, client=%+v, repository=%+v", item, err, client, repo)
	}
	if repo.created[0].Comment != "Техосмотр не пройден. Не пройдены проверки: осветительные приборы." {
		t.Errorf("unexpected comment: %s", repo.created[0].Comment)
	}
}

func TestGenerateByIDErrors(t *testing.T) {
	for _, tc := range []struct {
		name      string
		id        int64
		clientErr error
		draft     bool
		wantErr   error
		calls     int
	}{
		{"invalid id", 0, nil, false, models.ErrInvalidInspectionID, 0},
		{"client unavailable", 1, models.ErrInspectionUnavailable, false, models.ErrInspectionUnavailable, 1},
		{"draft", 1, nil, true, models.ErrInspectionNotCompleted, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := validResult()
			if tc.draft {
				result.Status = "draft"
			}
			client := &clientStub{result: result, err: tc.clientErr}
			repo := &repositoryStub{}
			_, err := NewConclusionService(repo, client).GenerateByID(context.Background(), tc.id)
			if !errors.Is(err, tc.wantErr) || client.calls != tc.calls || len(repo.created) != 0 {
				t.Fatalf("error=%v, client=%+v, repository=%+v", err, client, repo)
			}
		})
	}
}

func TestGenerateRepositoryError(t *testing.T) {
	want := errors.New("database unavailable")
	repo := &repositoryStub{err: want}
	_, err := NewConclusionService(repo, nil).Generate(context.Background(), validResult())
	if !errors.Is(err, want) || len(repo.created) != 1 {
		t.Fatalf("error=%v, created=%d", err, len(repo.created))
	}
}

func TestConclusionServiceReads(t *testing.T) {
	ctx := context.Background()
	item := models.Conclusion{ID: 5, InspectionID: 11, Passed: true}
	repo := &repositoryStub{items: []models.Conclusion{item}}
	svc := NewConclusionService(repo, nil)
	list, err := svc.GetAll(ctx)
	if err != nil || !reflect.DeepEqual(list, repo.items) {
		t.Fatalf("list=%+v, error=%v", list, err)
	}
	got, err := svc.GetByInspectionID(ctx, 11)
	if err != nil || got != item || repo.id != 11 {
		t.Fatalf("item=%+v, error=%v, id=%d", got, err, repo.id)
	}
	repo.id = 0
	if _, err := svc.GetByInspectionID(ctx, 0); !errors.Is(err, models.ErrInvalidInspectionID) || repo.id != 0 {
		t.Fatalf("error=%v, repository id=%d", err, repo.id)
	}
	repo.err = models.ErrConclusionNotFound
	if _, err := svc.GetByInspectionID(ctx, 12); !errors.Is(err, repo.err) {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetAll(ctx); !errors.Is(err, repo.err) {
		t.Fatalf("unexpected error: %v", err)
	}
}
