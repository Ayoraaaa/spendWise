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
)

// categoryTestDB simulates database operations for category tests.
type categoryTestDB struct {
	rows     pgx.Rows
	queryErr error
}

// Query returns the mock rows or a configured database error.
func (db *categoryTestDB) Query(
	ctx context.Context,
	sql string,
	args ...any,
) (pgx.Rows, error) {
	return db.rows, db.queryErr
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

// TestGetCategories verifies successful category retrieval.
func TestGetCategories(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Provide system and user-owned categories.
	db := &categoryTestDB{
		rows: &categoryTestRows{
			data: [][]string{
				{"category-1", "Food", "expense", "2026-12-04"},
				{"category-2", "Salary", "income", "2026-12-04"},
			},
		},
	}

	// Create a test request and attach an authenticated user.
	router := gin.New()
	router.GET("/api/categories", func(c *gin.Context) {
		c.Set("userID", "user-123")
		GetCategories(db)(c)
	})

	request := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	// Verify the successful response.
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", response.Code)
	}

	// Verify the returned categories.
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
