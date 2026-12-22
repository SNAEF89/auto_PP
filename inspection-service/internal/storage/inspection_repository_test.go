package storage

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"auto_PP/inspection-service/internal/models"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
)

var inspectionColumns = []string{"id", "vehicle_id", "brakes_ok", "steering_ok", "lights_ok", "tires_ok", "wipers_ok", "status", "created_at", "completed_at"}
var inspectionTime = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func draftRows() *sqlmock.Rows {
	return sqlmock.NewRows(inspectionColumns).AddRow(11, 7, nil, nil, nil, nil, nil, "draft", inspectionTime, nil)
}

func checkedRows(completed bool) *sqlmock.Rows {
	state := "draft"
	var finished any
	if completed {
		state = "completed"
		finished = inspectionTime
	}
	return sqlmock.NewRows(inspectionColumns).AddRow(11, 7, true, true, false, true, true, state, inspectionTime, finished)
}

func TestInspectionRepositoryCreate(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name           string
		dbErr, wantErr error
	}{
		{"success", nil, nil},
		{"unknown vehicle", &pgconn.PgError{Code: "23503"}, models.ErrVehicleNotFound},
		{"database error", dbErr, dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			q := mock.ExpectQuery(`INSERT INTO inspections .*RETURNING`).WithArgs(int64(7))
			if tc.dbErr != nil {
				q.WillReturnError(tc.dbErr)
			} else {
				q.WillReturnRows(draftRows())
			}
			item, err := NewInspectionRepository(db).Create(context.Background(), 7)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
			if err == nil && (item.ID != 11 || item.VehicleID != 7 || item.Status != "draft" || item.BrakesOK != nil || item.CompletedAt != nil) {
				t.Fatalf("unexpected draft: %+v", item)
			}
		})
	}
}

func TestInspectionRepositoryGetByID(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name           string
		rows           *sqlmock.Rows
		dbErr, wantErr error
	}{
		{"found", checkedRows(true), nil, nil},
		{"missing", sqlmock.NewRows(inspectionColumns), nil, models.ErrInspectionNotFound},
		{"database error", nil, dbErr, dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			q := mock.ExpectQuery(`SELECT .* FROM inspections WHERE id = \$1`).WithArgs(int64(11))
			if tc.dbErr != nil {
				q.WillReturnError(tc.dbErr)
			} else {
				q.WillReturnRows(tc.rows)
			}
			item, err := NewInspectionRepository(db).GetByID(context.Background(), 11)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
			if err == nil && (item.ID != 11 || item.Status != "completed" || item.LightsOK == nil || *item.LightsOK || item.CompletedAt == nil || !item.CompletedAt.Equal(inspectionTime)) {
				t.Fatalf("unexpected completed inspection: %+v", item)
			}
		})
	}
}

func TestInspectionRepositoryList(t *testing.T) {
	dbErr := errors.New("row or query failure")
	for _, tc := range []struct {
		name              string
		rows              *sqlmock.Rows
		queryErr, wantErr bool
		count             int
	}{
		{"success", draftRows(), false, false, 1},
		{"empty", sqlmock.NewRows(inspectionColumns), false, false, 0},
		{"query error", nil, true, true, 0},
		{"scan error", sqlmock.NewRows(inspectionColumns).AddRow("bad", 7, nil, nil, nil, nil, nil, "draft", inspectionTime, nil), false, true, 0},
		{"row error", draftRows().RowError(0, dbErr), false, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			q := mock.ExpectQuery(`SELECT .* FROM inspections ORDER BY id`)
			if tc.queryErr {
				q.WillReturnError(dbErr)
			} else {
				q.WillReturnRows(tc.rows).RowsWillBeClosed()
			}
			items, err := NewInspectionRepository(db).GetAll(context.Background())
			if (err != nil) != tc.wantErr || len(items) != tc.count {
				t.Fatalf("items=%+v, error=%v", items, err)
			}
			if tc.count == 1 && (items[0].ID != 11 || items[0].VehicleID != 7) {
				t.Fatalf("unexpected item: %+v", items[0])
			}
		})
	}
}

func TestInspectionRepositoryUpdateChecks(t *testing.T) {
	good, bad := true, false
	checks := models.InspectionChecks{BrakesOK: &good, SteeringOK: &good, LightsOK: &bad, TiresOK: &good, WipersOK: &good}
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name           string
		rows           *sqlmock.Rows
		dbErr, wantErr error
	}{
		{"success", checkedRows(false), nil, nil},
		{"conflict", sqlmock.NewRows(inspectionColumns), nil, models.ErrInspectionConflict},
		{"database error", nil, dbErr, dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			q := mock.ExpectQuery(`UPDATE inspections SET brakes_ok = .* WHERE id = \$6 AND status = 'draft' RETURNING`).WithArgs(true, true, false, true, true, int64(11))
			if tc.dbErr != nil {
				q.WillReturnError(tc.dbErr)
			} else {
				q.WillReturnRows(tc.rows)
			}
			item, err := NewInspectionRepository(db).UpdateChecks(context.Background(), 11, checks)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
			if err == nil && (item.ID != 11 || item.LightsOK == nil || *item.LightsOK || item.Status != "draft") {
				t.Fatalf("unexpected inspection: %+v", item)
			}
		})
	}
}

func TestInspectionRepositoryCompleteTransaction(t *testing.T) {
	dbErr := errors.New("transaction failure")
	query := `UPDATE inspections SET status = 'completed'.*RETURNING`
	for _, name := range []string{"success", "begin error", "conflict", "update error", "outbox error", "commit error"} {
		t.Run(name, func(t *testing.T) {
			db, mock := mockDB(t)
			var wantErr error
			if name == "begin error" {
				mock.ExpectBegin().WillReturnError(dbErr)
				wantErr = dbErr
			} else {
				mock.ExpectBegin()
				q := mock.ExpectQuery(query).WithArgs(int64(11))
				switch name {
				case "conflict":
					q.WillReturnRows(sqlmock.NewRows(inspectionColumns))
					mock.ExpectRollback()
					wantErr = models.ErrInspectionConflict
				case "update error":
					q.WillReturnError(dbErr)
					mock.ExpectRollback()
					wantErr = dbErr
				default:
					q.WillReturnRows(checkedRows(true))
					e := mock.ExpectExec(`INSERT INTO inspection_outbox \(inspection_id\) VALUES \(\$1\)`).WithArgs(int64(11))
					if name == "outbox error" {
						e.WillReturnError(dbErr)
						mock.ExpectRollback()
						wantErr = dbErr
					} else {
						e.WillReturnResult(sqlmock.NewResult(0, 1))
						c := mock.ExpectCommit()
						if name == "commit error" {
							c.WillReturnError(dbErr)
							wantErr = dbErr
						}
					}
				}
			}
			item, err := NewInspectionRepository(db).Complete(context.Background(), 11)
			if !errors.Is(err, wantErr) {
				t.Fatalf("got %v, want %v", err, wantErr)
			}
			if err == nil && (item.ID != 11 || item.Status != "completed" || item.CompletedAt == nil) {
				t.Fatalf("unexpected item: %+v", item)
			}
		})
	}
}

func TestOutboxRepository(t *testing.T) {
	db, mock := mockDB(t)
	repo := NewInspectionRepository(db)
	ctx := context.Background()
	query := `SELECT inspection_id FROM inspection_outbox WHERE published_at IS NULL ORDER BY created_at, inspection_id LIMIT 1`
	mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"inspection_id"}).AddRow(11))
	id, err := repo.NextPending(ctx)
	if err != nil || id != 11 {
		t.Fatalf("id=%d error=%v", id, err)
	}
	mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"inspection_id"}))
	if _, err := repo.NextPending(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("got %v, want no rows", err)
	}
	update := `UPDATE inspection_outbox SET published_at = NOW\(\) WHERE inspection_id = \$1 AND published_at IS NULL`
	mock.ExpectExec(update).WithArgs(int64(11)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.MarkPublished(ctx, 11); err != nil {
		t.Fatal(err)
	}
	dbErr := errors.New("database failure")
	mock.ExpectExec(update).WithArgs(int64(11)).WillReturnError(dbErr)
	if err := repo.MarkPublished(ctx, 11); !errors.Is(err, dbErr) {
		t.Fatalf("got %v, want %v", err, dbErr)
	}
}
