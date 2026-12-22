package config

import (
	"database/sql"
	"errors"
	"net/url"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestOpenDBMissingCredentials(t *testing.T) {
	t.Setenv("POSTGRES_USER", "")
	t.Setenv("POSTGRES_PASSWORD", "")
	db, err := OpenDB("test_db")
	if db != nil || err == nil || err.Error() != "database credentials are missing" {
		t.Fatalf("db=%v, error=%v", db, err)
	}
}

func TestOpenDB(t *testing.T) {
	t.Setenv("POSTGRES_USER", "test_user")
	t.Setenv("POSTGRES_PASSWORD", "p@ss / word")
	failure := errors.New("connection failed")
	for _, tc := range []struct {
		name, host, port, wantHost string
		openErr, pingErr           error
	}{
		{"defaults", "", "", "127.0.0.1:5433", nil, nil},
		{"explicit address", "postgres", "5432", "postgres:5432", nil, nil},
		{"open error", "postgres", "5432", "postgres:5432", failure, nil},
		{"ping error", "postgres", "5432", "postgres:5432", nil, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("POSTGRES_HOST", tc.host)
			t.Setenv("POSTGRES_PORT", tc.port)
			var mock sqlmock.Sqlmock
			open := func(driver, dsn string) (*sql.DB, error) {
				u, err := url.Parse(dsn)
				if err != nil || driver != "pgx" || u.Scheme != "postgres" || u.Host != tc.wantHost || u.Path != "/test_db" || u.Query().Get("sslmode") != "disable" {
					t.Fatalf("driver=%s, dsn=%s, error=%v", driver, dsn, err)
				}
				password, ok := u.User.Password()
				if !ok || u.User.Username() != "test_user" || password != "p@ss / word" {
					t.Fatalf("credentials not encoded correctly: %s", dsn)
				}
				if tc.openErr != nil {
					return nil, tc.openErr
				}
				db, m, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
				if err != nil {
					t.Fatal(err)
				}
				mock = m
				p := mock.ExpectPing()
				if tc.pingErr != nil {
					p.WillReturnError(tc.pingErr)
				}
				mock.ExpectClose()
				return db, nil
			}
			db, err := openDB("test_db", open)
			want := tc.openErr
			if want == nil {
				want = tc.pingErr
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if want == nil {
				if db == nil {
					t.Fatal("missing connection")
				}
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
			} else if db != nil {
				t.Fatal("failed connection returned a database")
			}
			if mock != nil {
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
