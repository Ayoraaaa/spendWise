package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// categoryTestDB simulates database operations for category tests.
type categoryTestDB struct {
	rows     pgx.Rows
	queryErr error
	row      pgx.Row
}

// Query returns mock rows or a configured database error.
func (db *categoryTestDB) Query(
	ctx context.Context,
	sql string,
	args ...any,
) (pgx.Rows, error) {
	return db.rows, db.queryErr
}

// QueryRow returns the mock database row.
func (db *categoryTestDB) QueryRow(
	ctx context.Context,
	sql string,
	args ...any,
) pgx.Row {
	return db.row
}

// categoryTestRows simulates rows returned by the database.
type categoryTestRows struct {
	pgx.Rows
	data    [][]string
	current int
	err     error
}

// Next moves to the next mock row.
func (r *categoryTestRows) Next() bool {
	if r.current >= len(r.data) {
		return false
	}

	r.current++
	return true
}

// Scan copies mock row values into the handler's variables.
func (r *categoryTestRows) Scan(dest ...any) error {
	row := r.data[r.current-1]

	if len(dest) != len(row) {
		return errors.New("unexpected number of scan destinations")
	}

	for i, value := range row {
		target, ok := dest[i].(*string)
		if !ok {
			return errors.New("unexpected scan destination")
		}

		*target = value
	}

	return nil
}

// Err returns any configured row-reading error.
func (r *categoryTestRows) Err() error {
	return r.err
}

// Close closes the mock rows.
func (r *categoryTestRows) Close() {}

// categoryTestRow simulates a single database row returned by QueryRow.
type categoryTestRow struct {
	values []string
	err    error
}

// Scan copies mock values into the supplied destinations.
func (r *categoryTestRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}

	if len(dest) != len(r.values) {
		return errors.New("incorrect number of scan destinations")
	}

	for i, value := range r.values {
		target, ok := dest[i].(*string)
		if !ok {
			return errors.New("unsupported scan destination")
		}

		*target = value
	}

	return nil
}

// TestGetCategories verifies successful category retrieval.
func TestGetCategories(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		rows: &categoryTestRows{
			data: [][]string{
				{"category-1", "Food", "expense", "2026-12-04"},
				{"category-2", "Salary", "income", "2026-12-04"},
			},
		},
	}

	router := gin.New()
	router.GET("/api/categories", func(c *gin.Context) {
		c.Set("userID", "user-123")
		GetCategories(db)(c)
	})

	request := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", response.Code)
	}

	if !strings.Contains(response.Body.String(), "Food") ||
		!strings.Contains(response.Body.String(), "Salary") {
		t.Fatalf("Expected categories in response, got %s", response.Body.String())
	}
}

// TestGetCategoriesUnauthorized verifies missing authentication.
func TestGetCategoriesUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{}

	router := gin.New()
	router.GET("/api/categories", GetCategories(db))

	request := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", response.Code)
	}
}

// TestGetCategoriesDatabaseError verifies database query failures.
func TestGetCategoriesDatabaseError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		queryErr: errors.New("database unavailable"),
	}

	router := gin.New()
	router.GET("/api/categories", func(c *gin.Context) {
		c.Set("userID", "user-123")
		GetCategories(db)(c)
	})

	request := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status 500, got %d", response.Code)
	}
}

// TestGetCategoriesEmpty verifies an empty result returns an empty array.
func TestGetCategoriesEmpty(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		rows: &categoryTestRows{
			data: [][]string{},
		},
	}

	router := gin.New()
	router.GET("/api/categories", func(c *gin.Context) {
		c.Set("userID", "user-123")
		GetCategories(db)(c)
	})

	request := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", response.Code)
	}

	if !strings.Contains(response.Body.String(), `"categories":[]`) {
		t.Fatalf("Expected an empty categories array, got %s", response.Body.String())
	}
}

// TestCreateCategory verifies successful category creation.
func TestCreateCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		row: &categoryTestRow{
			values: []string{
				"category-123",
				"Groceries",
				"expense",
				"2026-12-04",
			},
		},
	}

	router := gin.New()
	router.POST("/api/categories", func(c *gin.Context) {
		c.Set("userID", "user-123")
		CreateCategory(db)(c)
	})

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/categories",
		strings.NewReader(`{"name":"Groceries","type":"expense"}`),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d: %s", response.Code, response.Body.String())
	}

	if !strings.Contains(response.Body.String(), "Groceries") {
		t.Fatalf("Expected created category in response, got %s", response.Body.String())
	}
}

// TestCreateCategoryUnauthorized verifies missing authentication.
func TestCreateCategoryUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{}
	router := gin.New()
	router.POST("/api/categories", CreateCategory(db))

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/categories",
		strings.NewReader(`{"name":"Groceries","type":"expense"}`),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", response.Code)
	}
}

// TestCreateCategoryInvalidInput verifies invalid category details.
func TestCreateCategoryInvalidInput(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name string
		body string
	}{
		{"missing name", `{"type":"expense"}`},
		{"invalid type", `{"name":"Groceries","type":"other"}`},
		{"empty name", `{"name":"   ","type":"expense"}`},
		{"missing type", `{"name":"Groceries"}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			db := &categoryTestDB{}
			router := gin.New()

			router.POST("/api/categories", func(c *gin.Context) {
				c.Set("userID", "user-123")
				CreateCategory(db)(c)
			})

			request := httptest.NewRequest(
				http.MethodPost,
				"/api/categories",
				strings.NewReader(testCase.body),
			)
			request.Header.Set("Content-Type", "application/json")

			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("Expected status 400, got %d: %s", response.Code, response.Body.String())
			}
		})
	}
}

// TestCreateCategoryDuplicate verifies duplicate category handling.
func TestCreateCategoryDuplicate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		row: &categoryTestRow{
			err: &pgconn.PgError{Code: "23505"},
		},
	}

	router := gin.New()
	router.POST("/api/categories", func(c *gin.Context) {
		c.Set("userID", "user-123")
		CreateCategory(db)(c)
	})

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/categories",
		strings.NewReader(`{"name":"Groceries","type":"expense"}`),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("Expected status 409, got %d: %s", response.Code, response.Body.String())
	}
}

// TestCreateCategoryDatabaseError verifies unexpected database errors.
func TestCreateCategoryDatabaseError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		row: &categoryTestRow{
			err: errors.New("database unavailable"),
		},
	}

	router := gin.New()
	router.POST("/api/categories", func(c *gin.Context) {
		c.Set("userID", "user-123")
		CreateCategory(db)(c)
	})

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/categories",
		strings.NewReader(`{"name":"Groceries","type":"expense"}`),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status 500, got %d: %s", response.Code, response.Body.String())
	}
}
