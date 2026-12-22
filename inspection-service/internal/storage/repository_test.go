package storage

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"auto_PP/inspection-service/internal/models"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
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

var vehicleColumns = []string{"id", "vin", "plate_number", "brand", "model"}
var testVehicle = models.Vehicle{ID: 7, VIN: "XTA219010N0123456", PlateNumber: "А123ВС59", Brand: "Lada", Model: "Granta"}

func vehicleRows() *sqlmock.Rows {
	v := testVehicle
	return sqlmock.NewRows(vehicleColumns).AddRow(v.ID, v.VIN, v.PlateNumber, v.Brand, v.Model)
}

func TestVehicleRepositoryCreate(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name           string
		dbErr, wantErr error
	}{
		{"success", nil, nil},
		{"duplicate VIN", &pgconn.PgError{Code: "23505"}, models.ErrDuplicateVIN},
		{"database error", dbErr, dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			item := testVehicle
			item.ID = 0
			q := mock.ExpectQuery(`INSERT INTO vehicles .*RETURNING id`).WithArgs(item.VIN, item.PlateNumber, item.Brand, item.Model)
			if tc.dbErr != nil {
				q.WillReturnError(tc.dbErr)
			} else {
				q.WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(testVehicle.ID))
			}
			err := NewVehicleRepository(db).Create(context.Background(), &item)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
			if err == nil && item != testVehicle {
				t.Errorf("unexpected vehicle: %+v", item)
			}
		})
	}
}

func TestVehicleRepositoryGetByID(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name           string
		rows           *sqlmock.Rows
		dbErr, wantErr error
	}{
		{"found", vehicleRows(), nil, nil},
		{"missing", sqlmock.NewRows(vehicleColumns), nil, models.ErrVehicleNotFound},
		{"database error", nil, dbErr, dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			q := mock.ExpectQuery(`SELECT .* FROM vehicles WHERE id = \$1`).WithArgs(testVehicle.ID)
			if tc.dbErr != nil {
				q.WillReturnError(tc.dbErr)
			} else {
				q.WillReturnRows(tc.rows)
			}
			item, err := NewVehicleRepository(db).GetByID(context.Background(), testVehicle.ID)
			if !errors.Is(err, tc.wantErr) || (err == nil && item != testVehicle) {
				t.Fatalf("vehicle=%+v error=%v, expected error=%v", item, err, tc.wantErr)
			}
		})
	}
}

func TestVehicleRepositoryGetAll(t *testing.T) {
	dbErr := errors.New("query or row failure")
	for _, tc := range []struct {
		name     string
		rows     *sqlmock.Rows
		queryErr bool
		wantErr  bool
		want     []models.Vehicle
	}{
		{"one vehicle", vehicleRows(), false, false, []models.Vehicle{testVehicle}},
		{"empty", sqlmock.NewRows(vehicleColumns), false, false, []models.Vehicle{}},
		{"query failure", nil, true, true, nil},
		{"scan failure", sqlmock.NewRows(vehicleColumns).AddRow("bad ID", "VIN", "plate", "brand", "model"), false, true, nil},
		{"rows failure", vehicleRows().RowError(0, dbErr), false, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockDB(t)
			q := mock.ExpectQuery(`SELECT .* FROM vehicles ORDER BY id`)
			if tc.queryErr {
				q.WillReturnError(dbErr)
			} else {
				q.WillReturnRows(tc.rows).RowsWillBeClosed()
			}
			items, err := NewVehicleRepository(db).GetAll(context.Background())
			if (err != nil) != tc.wantErr || !reflect.DeepEqual(items, tc.want) {
				t.Fatalf("vehicles=%+v error=%v, want %+v", items, err, tc.want)
			}
		})
	}
}
