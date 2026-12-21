package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/kstudilova/task-6/internal/db"
)

func TestGetNames(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Anna").
		AddRow("Ivan").
		AddRow("Anna")

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Anna", "Ivan", "Anna"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesEmpty(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"})

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesQueryError(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	expectedErr := errors.New("database unavailable")

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnError(expectedErr)

	service := db.New(database)

	names, err := service.GetNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesScanError(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow(nil)

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetNames()

	require.ErrorContains(t, err, "rows scanning")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesRowsError(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	expectedErr := errors.New("connection lost")

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Anna").
		AddRow("Ivan").
		RowError(1, expectedErr)

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNames(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Anna").
		AddRow("Ivan")

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Anna", "Ivan"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesEmpty(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"})

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Empty(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesQueryError(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	expectedErr := errors.New("database unavailable")

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnError(expectedErr)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesScanError(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow(nil)

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.ErrorContains(t, err, "rows scanning")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesRowsError(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer database.Close()

	expectedErr := errors.New("connection lost")

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Anna").
		AddRow("Ivan").
		RowError(1, expectedErr)

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}
