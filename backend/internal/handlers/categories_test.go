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
				// System-wide expense category.
				{"category-1", "Food", "expense", "2026-12-04", "system"},
				// User-owned income category.
				{"category-2", "Salary", "income", "2026-12-04", "personal"},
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

// TestUpdateCategory checks that a personal category can be renamed.
func TestUpdateCategory(t *testing.T) {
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
	router.PUT("/api/categories/:id", UpdateCategory(db))

	req := httptest.NewRequest(
		http.MethodPut,
		"/api/categories/category-123",
		strings.NewReader(`{"name":"Groceries"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	// Add the authenticated user's ID to the request context.
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = req
	ctx.Params = gin.Params{{Key: "id", Value: "category-123"}}
	ctx.Set("userID", "user-123")

	UpdateCategory(db)(ctx)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}
}

// TestUpdateCategoryUnauthorized checks that unauthenticated users cannot update categories.
func TestUpdateCategoryUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{}
	router := gin.New()
	router.PUT("/api/categories/:id", UpdateCategory(db))

	req := httptest.NewRequest(http.MethodPut, "/api/categories/category-123", strings.NewReader(`{"name":"Groceries"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

// TestUpdateCategoryNotFound checks the response when the category does not exist or is not owned by the user.
func TestUpdateCategoryNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		row: &categoryTestRow{err: pgx.ErrNoRows},
	}
	router := gin.New()
	router.PUT("/api/categories/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		UpdateCategory(db)(c)
	})

	req := httptest.NewRequest(http.MethodPut, "/api/categories/category-123", strings.NewReader(`{"name":"Groceries"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}

// TestUpdateCategoryDuplicate checks that duplicate category names return a conflict.
func TestUpdateCategoryDuplicate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		row: &categoryTestRow{err: &pgconn.PgError{Code: "23505"}},
	}
	router := gin.New()
	router.PUT("/api/categories/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		UpdateCategory(db)(c)
	})

	req := httptest.NewRequest(http.MethodPut, "/api/categories/category-123", strings.NewReader(`{"name":"Groceries"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", w.Code)
	}
}

// TestDeleteCategory checks successful category deletion.
func TestDeleteCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		row: &categoryTestRow{
			values: []string{"category-123"},
		},
	}

	router := gin.New()
	router.DELETE("/api/categories/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		DeleteCategory(db)(c)
	})

	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/categories/category-123",
		nil,
	)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d: %s", w.Code, w.Body.String())
	}
}

// TestDeleteCategoryUnauthorized checks that unauthenticated users cannot delete categories.
func TestDeleteCategoryUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{}
	router := gin.New()
	router.DELETE("/api/categories/:id", DeleteCategory(db))

	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/categories/category-123",
		nil,
	)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

// TestDeleteCategoryNotFound checks when a category is unavailable to the user.
func TestDeleteCategoryNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		row: &categoryTestRow{err: pgx.ErrNoRows},
	}
	router := gin.New()
	router.DELETE("/api/categories/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		DeleteCategory(db)(c)
	})

	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/categories/category-123",
		nil,
	)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}

// TestDeleteCategoryInUse checks that referenced categories cannot be deleted.
func TestDeleteCategoryInUse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &categoryTestDB{
		row: &categoryTestRow{
			err: &pgconn.PgError{Code: "23503"},
		},
	}
	router := gin.New()
	router.DELETE("/api/categories/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		DeleteCategory(db)(c)
	})

	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/categories/category-123",
		nil,
	)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", w.Code)
	}
}
