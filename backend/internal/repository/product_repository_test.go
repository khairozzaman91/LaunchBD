package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"launchbd/internal/model"
)

func productTestColumns() []string {
	return []string{
		"id",
		"name",
		"slug",
		"website_url",
		"tagline",
		"description",
		"logo_url",
		"category_id",
		"creator_name",
		"social_link",
		"vote_count",
		"created_at",
		"updated_at",
	}
}

func productTestRows(now time.Time) *sqlmock.Rows {
	return sqlmock.NewRows(productTestColumns()).
		AddRow(
			int64(1),
			"TaskFlow",
			"taskflow",
			"https://example.com",
			"Task management",
			"Manage your tasks",
			"https://example.com/logo.png",
			int64(2),
			"Creator",
			"https://linkedin.com",
			int64(5),
			now,
			now,
		)
}

func TestProductRepository_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()

	product := &model.Product{
		Name:        "TaskFlow",
		Slug:        "taskflow",
		WebsiteURL:  "https://example.com",
		Tagline:     "Task management",
		Description: "Manage your tasks",
		LogoURL:     "https://example.com/logo.png",
		CategoryID:  2,
		CreatorName: "Creator",
		SocialLink:  "https://linkedin.com",
	}

	mock.ExpectQuery("INSERT INTO products").
		WithArgs(
			product.Name,
			product.Slug,
			product.WebsiteURL,
			product.Tagline,
			product.Description,
			product.LogoURL,
			product.CategoryID,
			product.CreatorName,
			product.SocialLink,
		).
		WillReturnRows(
			sqlmock.NewRows(
				[]string{"id", "vote_count", "created_at", "updated_at"},
			).AddRow(1, 0, now, now),
		)

	repo := NewProductRepository(db)

	err = repo.Create(context.Background(), product)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if product.ID != 1 {
		t.Errorf("expected ID 1, got %d", product.ID)
	}

	if product.VoteCount != 0 {
		t.Errorf("expected vote count 0, got %d", product.VoteCount)
	}

	if !product.CreatedAt.Equal(now) {
		t.Error("CreatedAt mismatch")
	}

	if !product.UpdatedAt.Equal(now) {
		t.Error("UpdatedAt mismatch")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_Create_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("insert failed")

	product := &model.Product{
		Name:       "TaskFlow",
		Slug:       "taskflow",
		WebsiteURL: "https://example.com",
		Tagline:    "Task management",
		LogoURL:    "https://example.com/logo.png",
		CategoryID: 2,
	}

	mock.ExpectQuery("INSERT INTO products").
		WithArgs(
			product.Name,
			product.Slug,
			product.WebsiteURL,
			product.Tagline,
			product.Description,
			product.LogoURL,
			product.CategoryID,
			product.CreatorName,
			product.SocialLink,
		).
		WillReturnError(expectedErr)

	repo := NewProductRepository(db)

	err = repo.Create(context.Background(), product)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected database error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_GetBySlug_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()

	mock.ExpectQuery("SELECT").
		WithArgs("taskflow").
		WillReturnRows(productTestRows(now))

	repo := NewProductRepository(db)

	result, err := repo.GetBySlug(context.Background(), "taskflow")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected product, got nil")
	}

	if result.ID != 1 {
		t.Errorf("expected ID 1, got %d", result.ID)
	}

	if result.Name != "TaskFlow" {
		t.Errorf("expected TaskFlow, got %s", result.Name)
	}

	if result.Slug != "taskflow" {
		t.Errorf("expected taskflow, got %s", result.Slug)
	}

	if result.CreatorName != "Creator" {
		t.Errorf("expected Creator, got %s", result.CreatorName)
	}

	if result.SocialLink != "https://linkedin.com" {
		t.Errorf("unexpected social link: %s", result.SocialLink)
	}

	if result.VoteCount != 5 {
		t.Errorf("expected vote count 5, got %d", result.VoteCount)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_GetBySlug_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT").
		WithArgs("unknown").
		WillReturnError(sql.ErrNoRows)

	repo := NewProductRepository(db)

	result, err := repo.GetBySlug(context.Background(), "unknown")

	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil product, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_GetBySlug_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("database unavailable")

	mock.ExpectQuery("SELECT").
		WithArgs("taskflow").
		WillReturnError(expectedErr)

	repo := NewProductRepository(db)

	result, err := repo.GetBySlug(context.Background(), "taskflow")

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected database error, got %v", err)
	}

	if result != nil {
		t.Errorf("expected nil product, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_GetBySlug_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows(productTestColumns()).
		AddRow(
			"invalid-id",
			"TaskFlow",
			"taskflow",
			"https://example.com",
			"Task management",
			"Description",
			"https://example.com/logo.png",
			2,
			"Creator",
			"",
			5,
			time.Now(),
			time.Now(),
		)

	mock.ExpectQuery("SELECT").
		WithArgs("taskflow").
		WillReturnRows(rows)

	repo := NewProductRepository(db)

	result, err := repo.GetBySlug(context.Background(), "taskflow")

	if err == nil {
		t.Fatal("expected scan error, got nil")
	}

	if result != nil {
		t.Errorf("expected nil product, got %v", result)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_List_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()

	mock.ExpectQuery("SELECT COUNT").
		WithArgs(int64(0)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(1),
		)

	mock.ExpectQuery("SELECT").
		WithArgs(int64(0), 10, 0).
		WillReturnRows(productTestRows(now))

	repo := NewProductRepository(db)

	result, total, err := repo.List(
		context.Background(),
		10,
		0,
		0,
		"popular",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 product, got %d", len(result))
	}

	if result[0].Name != "TaskFlow" {
		t.Errorf("expected TaskFlow, got %s", result[0].Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_List_LatestSort(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT COUNT").
		WithArgs(int64(2)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(0),
		)

	mock.ExpectQuery("ORDER BY created_at DESC").
		WithArgs(int64(2), 10, 10).
		WillReturnRows(
			sqlmock.NewRows(productTestColumns()),
		)

	repo := NewProductRepository(db)

	result, total, err := repo.List(
		context.Background(),
		10,
		10,
		2,
		"latest",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if total != 0 || len(result) != 0 {
		t.Errorf("expected empty result, got total=%d products=%d",
			total, len(result))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_List_CountQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("count query failed")

	mock.ExpectQuery("SELECT COUNT").
		WithArgs(int64(0)).
		WillReturnError(expectedErr)

	repo := NewProductRepository(db)

	result, total, err := repo.List(
		context.Background(), 10, 0, 0, "popular",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected count error, got %v", err)
	}

	if result != nil || total != 0 {
		t.Error("expected nil products and zero total")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_List_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("list query failed")

	mock.ExpectQuery("SELECT COUNT").
		WithArgs(int64(0)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(5),
		)

	mock.ExpectQuery("SELECT").
		WithArgs(int64(0), 10, 0).
		WillReturnError(expectedErr)

	repo := NewProductRepository(db)

	result, total, err := repo.List(
		context.Background(), 10, 0, 0, "popular",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected list query error, got %v", err)
	}

	if result != nil || total != 0 {
		t.Error("expected nil products and zero total")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_List_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT COUNT").
		WithArgs(int64(0)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(1),
		)

	rows := sqlmock.NewRows(productTestColumns()).
		AddRow(
			"invalid-id",
			"TaskFlow",
			"taskflow",
			"https://example.com",
			"Tagline",
			"Description",
			"https://example.com/logo.png",
			2,
			"",
			"",
			0,
			time.Now(),
			time.Now(),
		)

	mock.ExpectQuery("SELECT").
		WithArgs(int64(0), 10, 0).
		WillReturnRows(rows)

	repo := NewProductRepository(db)

	result, total, err := repo.List(
		context.Background(), 10, 0, 0, "popular",
	)

	if err == nil {
		t.Fatal("expected scan error, got nil")
	}

	if result != nil || total != 0 {
		t.Error("expected nil products and zero total")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_List_RowsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("rows iteration failed")

	mock.ExpectQuery("SELECT COUNT").
		WithArgs(int64(0)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(1),
		)

	rows := productTestRows(time.Now()).
		RowError(0, expectedErr)

	mock.ExpectQuery("SELECT").
		WithArgs(int64(0), 10, 0).
		WillReturnRows(rows)

	repo := NewProductRepository(db)

	result, total, err := repo.List(
		context.Background(), 10, 0, 0, "popular",
	)

	if err == nil {
		t.Fatal("expected rows error, got nil")
	}

	if result != nil || total != 0 {
		t.Error("expected nil products and zero total")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_Search_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now()

	mock.ExpectQuery("SELECT COUNT").
		WithArgs("%task%", int64(0)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(1),
		)

	mock.ExpectQuery("SELECT").
		WithArgs("%task%", int64(0), 10, 0).
		WillReturnRows(productTestRows(now))

	repo := NewProductRepository(db)

	result, total, err := repo.Search(
		context.Background(),
		"task",
		0,
		1,
		10,
		"popular",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 product, got %d", len(result))
	}

	if result[0].Name != "TaskFlow" {
		t.Errorf("expected TaskFlow, got %s", result[0].Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_Search_LatestSortAndPagination(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT COUNT").
		WithArgs("%go%", int64(2)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(0),
		)

	mock.ExpectQuery("ORDER BY created_at DESC").
		WithArgs("%go%", int64(2), 5, 10).
		WillReturnRows(
			sqlmock.NewRows(productTestColumns()),
		)

	repo := NewProductRepository(db)

	result, total, err := repo.Search(
		context.Background(),
		"go",
		2,
		3,
		5,
		"latest",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if total != 0 || len(result) != 0 {
		t.Errorf("expected empty result, got total=%d products=%d",
			total, len(result))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_Search_CountQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("search count failed")

	mock.ExpectQuery("SELECT COUNT").
		WithArgs("%task%", int64(0)).
		WillReturnError(expectedErr)

	repo := NewProductRepository(db)

	result, total, err := repo.Search(
		context.Background(), "task", 0, 1, 10, "popular",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected count error, got %v", err)
	}

	if result != nil || total != 0 {
		t.Error("expected nil products and zero total")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_Search_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("search query failed")

	mock.ExpectQuery("SELECT COUNT").
		WithArgs("%task%", int64(0)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(1),
		)

	mock.ExpectQuery("SELECT").
		WithArgs("%task%", int64(0), 10, 0).
		WillReturnError(expectedErr)

	repo := NewProductRepository(db)

	result, total, err := repo.Search(
		context.Background(), "task", 0, 1, 10, "popular",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected search error, got %v", err)
	}

	if result != nil || total != 0 {
		t.Error("expected nil products and zero total")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_Search_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT COUNT").
		WithArgs("%task%", int64(0)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(1),
		)

	rows := sqlmock.NewRows(productTestColumns()).
		AddRow(
			"invalid-id",
			"TaskFlow",
			"taskflow",
			"https://example.com",
			"Tagline",
			"Description",
			"https://example.com/logo.png",
			2,
			"",
			"",
			0,
			time.Now(),
			time.Now(),
		)

	mock.ExpectQuery("SELECT").
		WithArgs("%task%", int64(0), 10, 0).
		WillReturnRows(rows)

	repo := NewProductRepository(db)

	result, total, err := repo.Search(
		context.Background(), "task", 0, 1, 10, "popular",
	)

	if err == nil {
		t.Fatal("expected scan error, got nil")
	}

	if result != nil || total != 0 {
		t.Error("expected nil products and zero total")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_Search_RowsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expectedErr := errors.New("search rows failed")

	mock.ExpectQuery("SELECT COUNT").
		WithArgs("%task%", int64(0)).
		WillReturnRows(
			sqlmock.NewRows([]string{"count"}).AddRow(1),
		)

	rows := productTestRows(time.Now()).
		RowError(0, expectedErr)

	mock.ExpectQuery("SELECT").
		WithArgs("%task%", int64(0), 10, 0).
		WillReturnRows(rows)

	repo := NewProductRepository(db)

	result, total, err := repo.Search(
		context.Background(), "task", 0, 1, 10, "popular",
	)

	if err == nil {
		t.Fatal("expected rows error, got nil")
	}

	if result != nil || total != 0 {
		t.Error("expected nil products and zero total")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
