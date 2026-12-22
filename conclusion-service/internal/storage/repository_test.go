package storage

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	"auto_PP/conclusion-service/internal/models"
	"github.com/DATA-DOG/go-sqlmock"
)

func mockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		_ = db.Close()
	})
	return db, mock
}

var conclusionColumns = []string{"id", "inspection_id", "passed", "comment", "created_at"}
var savedConclusion = models.Conclusion{ID: 5, InspectionID: 11, Passed: false, Comment: "Техосмотр не пройден.", CreatedAt: time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)}

func conclusionRows() *sqlmock.Rows {
	v := savedConclusion
	return sqlmock.NewRows(conclusionColumns).AddRow(v.ID, v.InspectionID, v.Passed, v.Comment, v.CreatedAt)
}

func TestConclusionRepositoryCreate(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name    string
		wantErr error
	}{
		{"new", nil}, {"already exists", nil}, {"database error", dbErr}, {"missing on lookup", models.ErrConclusionNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			item := savedConclusion
			item.ID = 0
			item.CreatedAt = time.Time{}
			q := mock.ExpectQuery(`INSERT INTO conclusions .* ON CONFLICT \(inspection_id\) DO NOTHING RETURNING id, created_at`).WithArgs(item.InspectionID, item.Passed, item.Comment)
			switch tc.name {
			case "new":
				q.WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(savedConclusion.ID, savedConclusion.CreatedAt))
			case "database error":
				q.WillReturnError(dbErr)
			default:
				q.WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}))
				lookup := mock.ExpectQuery(`SELECT .* FROM conclusions WHERE inspection_id = \$1`).WithArgs(item.InspectionID)
				if tc.name == "already exists" {
					lookup.WillReturnRows(conclusionRows())
				} else {
					lookup.WillReturnRows(sqlmock.NewRows(conclusionColumns))
				}
			}
			result, err := NewConclusionRepository(db).Create(context.Background(), item)
			if !errors.Is(err, tc.wantErr) || (err == nil && result != savedConclusion) {
				t.Fatalf("item=%+v error=%v want error=%v", result, err, tc.wantErr)
			}
		})
	}
}

func TestConclusionRepositoryGet(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name              string
		rows              *sqlmock.Rows
		queryErr, wantErr error
	}{
		{"found", conclusionRows(), nil, nil},
		{"missing", sqlmock.NewRows(conclusionColumns), nil, models.ErrConclusionNotFound},
		{"database error", nil, dbErr, dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			q := mock.ExpectQuery(`SELECT .* FROM conclusions WHERE inspection_id = \$1`).WithArgs(savedConclusion.InspectionID)
			if tc.queryErr != nil {
				q.WillReturnError(tc.queryErr)
			} else {
				q.WillReturnRows(tc.rows)
			}
			item, err := NewConclusionRepository(db).GetByInspectionID(context.Background(), savedConclusion.InspectionID)
			if !errors.Is(err, tc.wantErr) || (err == nil && item != savedConclusion) {
				t.Fatalf("item=%+v error=%v want error=%v", item, err, tc.wantErr)
			}
		})
	}
}

func TestConclusionRepositoryGetAll(t *testing.T) {
	dbErr := errors.New("row or query failure")
	for _, tc := range []struct {
		name              string
		rows              *sqlmock.Rows
		queryErr, wantErr bool
		want              []models.Conclusion
	}{
		{"one", conclusionRows(), false, false, []models.Conclusion{savedConclusion}},
		{"empty", sqlmock.NewRows(conclusionColumns), false, false, []models.Conclusion{}},
		{"query failure", nil, true, true, nil},
		{"scan failure", sqlmock.NewRows(conclusionColumns).AddRow("bad ID", 11, false, "comment", savedConclusion.CreatedAt), false, true, nil},
		{"rows failure", conclusionRows().RowError(0, dbErr), false, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			q := mock.ExpectQuery(`SELECT .* FROM conclusions ORDER BY id`)
			if tc.queryErr {
				q.WillReturnError(dbErr)
			} else {
				q.WillReturnRows(tc.rows).RowsWillBeClosed()
			}
			items, err := NewConclusionRepository(db).GetAll(context.Background())
			if (err != nil) != tc.wantErr || !reflect.DeepEqual(items, tc.want) {
				t.Fatalf("items=%+v error=%v want %+v", items, err, tc.want)
			}
		})
	}
}
