package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestVoteRepository_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()

	mock.ExpectBegin()

	mock.ExpectQuery("SELECT id FROM products").
		WithArgs(int64(10)).
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).AddRow(10),
		)

	mock.ExpectQuery("INSERT INTO votes").
		WithArgs(int64(10), "voter-001").
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "created_at"}).
				AddRow(1, now),
		)

	mock.ExpectExec("UPDATE products").
		WithArgs(int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit()

	repo := NewVoteRepository(db)

	result, err := repo.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected vote, got nil")
	}

	if result.ID != 1 {
		t.Errorf("expected vote ID 1, got %d", result.ID)
	}

	if result.ProductID != 10 {
		t.Errorf("expected product ID 10, got %d", result.ProductID)
	}

	if result.VoterID != "voter-001" {
		t.Errorf("expected voter ID voter-001, got %s", result.VoterID)
	}

	if !result.CreatedAt.Equal(now) {
		t.Error("CreatedAt mismatch")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestVoteRepository_Create_BeginTransactionError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("begin transaction failed")

	mock.ExpectBegin().
		WillReturnError(expectedErr)

	repo := NewVoteRepository(db)

	result, err := repo.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected begin error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestVoteRepository_Create_ProductNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectBegin()

	mock.ExpectQuery("SELECT id FROM products").
		WithArgs(int64(999)).
		WillReturnError(sql.ErrNoRows)

	mock.ExpectRollback()

	repo := NewVoteRepository(db)

	result, err := repo.Create(
		context.Background(),
		999,
		"voter-001",
	)

	if !errors.Is(err, ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestVoteRepository_Create_ProductQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("product query failed")

	mock.ExpectBegin()

	mock.ExpectQuery("SELECT id FROM products").
		WithArgs(int64(10)).
		WillReturnError(expectedErr)

	mock.ExpectRollback()

	repo := NewVoteRepository(db)

	result, err := repo.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected product query error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestVoteRepository_Create_AlreadyVoted(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectBegin()

	mock.ExpectQuery("SELECT id FROM products").
		WithArgs(int64(10)).
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).AddRow(10),
		)

	mock.ExpectQuery("INSERT INTO votes").
		WithArgs(int64(10), "voter-001").
		WillReturnError(sql.ErrNoRows)

	mock.ExpectRollback()

	repo := NewVoteRepository(db)

	result, err := repo.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if !errors.Is(err, ErrAlreadyVoted) {
		t.Errorf("expected ErrAlreadyVoted, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestVoteRepository_Create_InsertError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("vote insert failed")

	mock.ExpectBegin()

	mock.ExpectQuery("SELECT id FROM products").
		WithArgs(int64(10)).
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).AddRow(10),
		)

	mock.ExpectQuery("INSERT INTO votes").
		WithArgs(int64(10), "voter-001").
		WillReturnError(expectedErr)

	mock.ExpectRollback()

	repo := NewVoteRepository(db)

	result, err := repo.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected insert error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestVoteRepository_Create_UpdateError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("vote count update failed")

	mock.ExpectBegin()

	mock.ExpectQuery("SELECT id FROM products").
		WithArgs(int64(10)).
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).AddRow(10),
		)

	mock.ExpectQuery("INSERT INTO votes").
		WithArgs(int64(10), "voter-001").
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "created_at"}).
				AddRow(1, time.Now()),
		)

	mock.ExpectExec("UPDATE products").
		WithArgs(int64(10)).
		WillReturnError(expectedErr)

	mock.ExpectRollback()

	repo := NewVoteRepository(db)

	result, err := repo.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected update error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestVoteRepository_Create_CommitError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("commit failed")

	mock.ExpectBegin()

	mock.ExpectQuery("SELECT id FROM products").
		WithArgs(int64(10)).
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).AddRow(10),
		)

	mock.ExpectQuery("INSERT INTO votes").
		WithArgs(int64(10), "voter-001").
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "created_at"}).
				AddRow(1, time.Now()),
		)

	mock.ExpectExec("UPDATE products").
		WithArgs(int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit().
		WillReturnError(expectedErr)

	repo := NewVoteRepository(db)

	result, err := repo.Create(
		context.Background(),
		10,
		"voter-001",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected commit error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil vote, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
