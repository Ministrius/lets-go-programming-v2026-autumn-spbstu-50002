package db

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newDBService(t *testing.T) (DBService, sqlmock.Sqlmock) {
	t.Helper()

	database, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("creating sqlmock database: %v", err)
	}

	t.Cleanup(func() {
		sqlMock.ExpectClose()

		if err := database.Close(); err != nil {
			t.Errorf("closing database: %v", err)
		}

		if err := sqlMock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet SQL expectations: %v", err)
		}
	})

	return New(database), sqlMock
}

func TestGetNames(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnRows(
				sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob"),
			)

		names, err := service.GetNames()
		if err != nil {
			t.Fatalf("GetNames() error = %v", err)
		}

		want := []string{"Alice", "Bob"}
		if !reflect.DeepEqual(names, want) {
			t.Errorf("GetNames() = %v, want %v", names, want)
		}
	})

	t.Run("empty result", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnRows(sqlmock.NewRows([]string{"name"}))

		names, err := service.GetNames()
		if err != nil {
			t.Fatalf("GetNames() error = %v", err)
		}

		if len(names) != 0 {
			t.Errorf("GetNames() = %v, want empty result", names)
		}
	})

	t.Run("query error", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		wantErr := errors.New("query failed")

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnError(wantErr)

		names, err := service.GetNames()
		if !errors.Is(err, wantErr) {
			t.Errorf("GetNames() error = %v, want %v", err, wantErr)
		}

		if names != nil {
			t.Errorf("GetNames() = %v, want nil", names)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnRows(
				sqlmock.NewRows([]string{"name", "extra"}).
					AddRow("Alice", "value"),
			)

		names, err := service.GetNames()
		if err == nil || !strings.Contains(err.Error(), "rows scanning:") {
			t.Errorf("GetNames() error = %v, want rows scanning error", err)
		}

		if names != nil {
			t.Errorf("GetNames() = %v, want nil", names)
		}
	})

	t.Run("rows error", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		wantErr := errors.New("iteration failed")

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob").
			RowError(1, wantErr)

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnRows(rows)

		names, err := service.GetNames()
		if !errors.Is(err, wantErr) {
			t.Errorf("GetNames() error = %v, want %v", err, wantErr)
		}

		if names != nil {
			t.Errorf("GetNames() = %v, want nil", names)
		}
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnRows(
				sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob"),
			)

		names, err := service.GetUniqueNames()
		if err != nil {
			t.Fatalf("GetUniqueNames() error = %v", err)
		}

		want := []string{"Alice", "Bob"}
		if !reflect.DeepEqual(names, want) {
			t.Errorf("GetUniqueNames() = %v, want %v", names, want)
		}
	})

	t.Run("empty result", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnRows(sqlmock.NewRows([]string{"name"}))

		names, err := service.GetUniqueNames()
		if err != nil {
			t.Fatalf("GetUniqueNames() error = %v", err)
		}

		if len(names) != 0 {
			t.Errorf("GetUniqueNames() = %v, want empty result", names)
		}
	})

	t.Run("query error", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		wantErr := errors.New("query failed")

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnError(wantErr)

		names, err := service.GetUniqueNames()
		if !errors.Is(err, wantErr) {
			t.Errorf("GetUniqueNames() error = %v, want %v", err, wantErr)
		}

		if names != nil {
			t.Errorf("GetUniqueNames() = %v, want nil", names)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnRows(
				sqlmock.NewRows([]string{"name", "extra"}).
					AddRow("Alice", "value"),
			)

		names, err := service.GetUniqueNames()
		if err == nil || !strings.Contains(err.Error(), "rows scanning:") {
			t.Errorf("GetUniqueNames() error = %v, want rows scanning error", err)
		}

		if names != nil {
			t.Errorf("GetUniqueNames() = %v, want nil", names)
		}
	})

	t.Run("rows error", func(t *testing.T) {
		service, sqlMock := newDBService(t)

		wantErr := errors.New("iteration failed")

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob").
			RowError(1, wantErr)

		sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnRows(rows)

		names, err := service.GetUniqueNames()
		if !errors.Is(err, wantErr) {
			t.Errorf("GetUniqueNames() error = %v, want %v", err, wantErr)
		}

		if names != nil {
			t.Errorf("GetUniqueNames() = %v, want nil", names)
		}
	})
}
