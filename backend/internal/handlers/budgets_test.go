package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// budgetFakeDB simulates database operations for budget tests.
type budgetFakeDB struct {
	rows       pgx.Rows
	queryErr   error
	queryRow   pgx.Row
	execNoRows bool
	execError  error
}

// Query returns simulated database rows.
func (db *budgetFakeDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return db.rows, db.queryErr
}

// QueryRow returns a simulated single database row.
func (db *budgetFakeDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return db.queryRow
}

// Exec simulates database commands such as DELETE.
func (db *budgetFakeDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if db.execError != nil {
		return pgconn.CommandTag{}, db.execError
	}

	if db.execNoRows {
		return pgconn.NewCommandTag("DELETE 0"), nil
	}

	return pgconn.NewCommandTag("DELETE 1"), nil
}

// budgetFakeRow simulates a single row returned by PostgreSQL.
type budgetFakeRow struct {
	data    []any
	scanErr error
}

// Scan copies simulated database values into handler variables.
func (r *budgetFakeRow) Scan(dest ...any) error {
	if r.scanErr != nil {
		return r.scanErr
	}

	if len(dest) != len(r.data) {
		return errors.New("incorrect number of scan destinations")
	}

	for i, value := range r.data {
		switch target := dest[i].(type) {
		case *string:
			targetValue, ok := value.(string)
			if !ok {
				return errors.New("expected string value")
			}
			*target = targetValue

		case **string:
			if value == nil {
				*target = nil
				continue
			}

			targetValue, ok := value.(string)
			if !ok {
				return errors.New("expected nullable string value")
			}

			*target = &targetValue

		case *time.Time:
			targetValue, ok := value.(time.Time)
			if !ok {
				return errors.New("expected time.Time value")
			}
			*target = targetValue

		default:
			return errors.New("unsupported scan destination")
		}
	}

	return nil
}

// budgetFakeRows simulates multiple rows returned by PostgreSQL.
type budgetFakeRows struct {
	pgx.Rows
	data    [][]any
	current int
	scanErr error
}

// Next moves to the next available row.
func (r *budgetFakeRows) Next() bool {
	r.current++
	return r.current < len(r.data)
}

// Scan copies the current row into the supplied variables.
func (r *budgetFakeRows) Scan(dest ...any) error {
	if r.scanErr != nil {
		return r.scanErr
	}

	if r.current < 0 || r.current >= len(r.data) {
		return pgx.ErrNoRows
	}

	return (&budgetFakeRow{
		data: r.data[r.current],
	}).Scan(dest...)
}

// Err reports whether reading rows produced an error.
func (r *budgetFakeRows) Err() error {
	return nil
}

// Close simulates closing database rows.
func (r *budgetFakeRows) Close() {}

// newBudgetContext creates a Gin test context for budget handlers.
func newBudgetContext(method, path, body string, authenticated bool) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)

	c.Request = httptest.NewRequest(method, path, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	if authenticated {
		c.Set("userID", "user-123")
	}

	return c, recorder
}

// validBudgetRequest contains valid budget details for testing.
const validBudgetRequest = `{
	"category_id": "category-123",
	"amount": "10000.00",
	"period_start": "2026-12-01",
	"period_end": "2026-12-31"
}`

// TestValidateBudgetAmount checks valid and invalid budget amounts.
func TestValidateBudgetAmount(t *testing.T) {
	tests := []struct {
		name    string
		amount  string
		wantErr bool
	}{
		{"valid whole amount", "5000", false},
		{"valid decimal amount", "5000.50", false},
		{"valid one decimal place", "5000.5", false},
		{"zero amount", "0", true},
		{"zero decimal amount", "0.00", true},
		{"negative amount", "-500", true},
		{"too many decimal places", "500.123", true},
		{"too many integer digits", "10000000000.00", true},
		{"alphabetic amount", "abc", true},
		{"empty amount", "", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateBudgetAmount(test.amount)

			if (err != nil) != test.wantErr {
				t.Errorf("validateBudgetAmount(%q) error = %v, wantErr %v",
					test.amount, err, test.wantErr)
			}
		})
	}
}

// TestValidateBudgetPeriod checks valid and invalid budget periods.
func TestValidateBudgetPeriod(t *testing.T) {
	tests := []struct {
		name      string
		start     string
		end       string
		wantError bool
	}{
		{"valid period", "2026-12-01", "2026-12-31", false},
		{"same start and end date", "2026-12-01", "2026-12-01", false},
		{"end before start", "2026-12-31", "2026-12-01", true},
		{"invalid start date", "invalid", "2026-12-31", true},
		{"invalid end date", "2026-12-01", "invalid", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateBudgetPeriod(test.start, test.end)

			if (err != nil) != test.wantError {
				t.Errorf("validateBudgetPeriod() error = %v, wantError %v",
					err, test.wantError)
			}
		})
	}
}

// TestCreateBudget checks successful budget creation.
func TestCreateBudget(t *testing.T) {
	db := &budgetFakeDB{
		queryRow: &budgetFakeRow{
			data: []any{
				"budget-123",
				"category-123",
				"10000.00",
				time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
			},
		},
	}

	c, recorder := newBudgetContext(http.MethodPost, "/api/budgets", validBudgetRequest, true)

	CreateBudget(db)(c)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), "budget-123") {
		t.Errorf("Expected created budget ID in response, got: %s",
			recorder.Body.String())
	}
}

// TestCreateBudgetUnauthorized checks that unauthenticated users are rejected.
func TestCreateBudgetUnauthorized(t *testing.T) {
	db := &budgetFakeDB{}

	c, recorder := newBudgetContext(http.MethodPost, "/api/budgets", validBudgetRequest, false)

	CreateBudget(db)(c)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", recorder.Code)
	}
}

// TestCreateBudgetInvalidInput checks that invalid budget amounts are rejected.
func TestCreateBudgetInvalidInput(t *testing.T) {
	db := &budgetFakeDB{}

	body := `{
		"category_id": "category-123",
		"amount": "0",
		"period_start": "2026-12-01",
		"period_end": "2026-12-31"
	}`

	c, recorder := newBudgetContext(http.MethodPost, "/api/budgets", body, true)

	CreateBudget(db)(c)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestCreateBudgetInvalidPeriod checks that reversed dates are rejected.
func TestCreateBudgetInvalidPeriod(t *testing.T) {
	db := &budgetFakeDB{}

	body := `{
		"category_id": "category-123",
		"amount": "10000",
		"period_start": "2026-12-31",
		"period_end": "2026-12-01"
	}`

	c, recorder := newBudgetContext(http.MethodPost, "/api/budgets", body, true)

	CreateBudget(db)(c)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestCreateBudgetTrimsPeriodWhitespace checks that surrounding date whitespace is accepted.
func TestCreateBudgetTrimsPeriodWhitespace(t *testing.T) {
	db := &budgetFakeDB{
		queryRow: &budgetFakeRow{
			data: []any{
				"budget-123",
				nil,
				"10000.00",
				time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
			},
		},
	}

	body := `{
		"category_id": null,
		"amount": "10000.00",
		"period_start": " 2026-12-01 ",
		"period_end": " 2026-12-31 "
	}`

	c, recorder := newBudgetContext(http.MethodPost, "/api/budgets", body, true)

	CreateBudget(db)(c)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestCreateBudgetDatabaseError checks how creation handles database failures.
func TestCreateBudgetDatabaseError(t *testing.T) {
	db := &budgetFakeDB{
		queryRow: &budgetFakeRow{
			scanErr: errors.New("simulated database failure"),
		},
	}

	c, recorder := newBudgetContext(http.MethodPost, "/api/budgets", validBudgetRequest, true)

	CreateBudget(db)(c)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status 500, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestGetBudgets checks successful retrieval of budgets.
func TestGetBudgets(t *testing.T) {
	db := &budgetFakeDB{
		rows: &budgetFakeRows{
			data: [][]any{
				{
					"budget-123",
					"category-123",
					"Food",
					"10000.00",
					"2026-12-01",
					"2026-12-31",
					"2026-12-01 10:00:00+00",
					"2500.00",
				},
			},
			current: -1,
		},
	}

	c, recorder := newBudgetContext(http.MethodGet, "/api/budgets", "", true)

	GetBudgets(db)(c)

	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), "Food") {
		t.Errorf("Expected category name in response, got: %s",
			recorder.Body.String())
	}
}

// TestGetBudgetsUnauthorized checks that unauthenticated users are rejected.
func TestGetBudgetsUnauthorized(t *testing.T) {
	db := &budgetFakeDB{}

	c, recorder := newBudgetContext(http.MethodGet, "/api/budgets", "", false)

	GetBudgets(db)(c)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", recorder.Code)
	}
}

// TestGetBudgetsDatabaseError checks database query failures.
func TestGetBudgetsDatabaseError(t *testing.T) {
	db := &budgetFakeDB{
		queryErr: errors.New("simulated database failure"),
	}

	c, recorder := newBudgetContext(http.MethodGet, "/api/budgets", "", true)

	GetBudgets(db)(c)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status 500, got %d", recorder.Code)
	}
}

// TestGetBudgetByID checks successful retrieval of one budget.
func TestGetBudgetByID(t *testing.T) {
	db := &budgetFakeDB{
		queryRow: &budgetFakeRow{
			data: []any{
				"budget-123",
				"category-123",
				"Food",
				"10000.00",
				"2026-12-01",
				"2026-12-31",
				"2026-12-01 10:00:00+00",
				"2500.00",
			},
		},
	}

	c, recorder := newBudgetContext(http.MethodGet, "/api/budgets/budget-123", "", true)
	c.Params = gin.Params{{Key: "id", Value: "budget-123"}}

	GetBudgetByID(db)(c)

	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), "budget-123") {
		t.Errorf("Expected budget ID in response, got: %s",
			recorder.Body.String())
	}
}

// TestGetBudgetByIDNotFound checks that missing budgets return 404.
func TestGetBudgetByIDNotFound(t *testing.T) {
	db := &budgetFakeDB{
		queryRow: &budgetFakeRow{
			scanErr: pgx.ErrNoRows,
		},
	}

	c, recorder := newBudgetContext(http.MethodGet, "/api/budgets/missing", "", true)
	c.Params = gin.Params{{Key: "id", Value: "missing"}}

	GetBudgetByID(db)(c)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("Expected status 404, got %d", recorder.Code)
	}
}

// TestGetBudgetByIDUnauthorized checks authentication requirements.
func TestGetBudgetByIDUnauthorized(t *testing.T) {
	db := &budgetFakeDB{}

	c, recorder := newBudgetContext(http.MethodGet, "/api/budgets/budget-123", "", false)
	c.Params = gin.Params{{Key: "id", Value: "budget-123"}}

	GetBudgetByID(db)(c)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", recorder.Code)
	}
}

// TestGetBudgetByIDInvalidID checks malformed UUID database errors.
func TestGetBudgetByIDInvalidID(t *testing.T) {
	db := &budgetFakeDB{
		queryRow: &budgetFakeRow{
			scanErr: &pgconn.PgError{Code: "22P02"},
		},
	}

	c, recorder := newBudgetContext(http.MethodGet, "/api/budgets/not-a-uuid", "", true)
	c.Params = gin.Params{{Key: "id", Value: "not-a-uuid"}}

	GetBudgetByID(db)(c)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d", recorder.Code)
	}
}

// TestUpdateBudget checks successful budget updates.
func TestUpdateBudget(t *testing.T) {
	db := &budgetFakeDB{
		queryRow: &budgetFakeRow{
			data: []any{
				"budget-123",
				"category-123",
				"12000.00",
				time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	body := `{
		"category_id": "category-123",
		"amount": "12000.00",
		"period_start": "2026-12-01",
		"period_end": "2026-12-31"
	}`

	c, recorder := newBudgetContext(http.MethodPut, "/api/budgets/budget-123", body, true)
	c.Params = gin.Params{{Key: "id", Value: "budget-123"}}

	UpdateBudget(db)(c)

	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), "12000.00") {
		t.Errorf("Expected updated amount in response, got: %s",
			recorder.Body.String())
	}
}

// TestUpdateBudgetNotFound checks that missing budgets return 404.
func TestUpdateBudgetNotFound(t *testing.T) {
	db := &budgetFakeDB{
		queryRow: &budgetFakeRow{
			scanErr: pgx.ErrNoRows,
		},
	}

	c, recorder := newBudgetContext(http.MethodPut, "/api/budgets/missing", validBudgetRequest, true)
	c.Params = gin.Params{{Key: "id", Value: "missing"}}

	UpdateBudget(db)(c)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("Expected status 404, got %d", recorder.Code)
	}
}

// TestUpdateBudgetUnauthorized checks authentication requirements.
func TestUpdateBudgetUnauthorized(t *testing.T) {
	db := &budgetFakeDB{}

	c, recorder := newBudgetContext(http.MethodPut, "/api/budgets/budget-123", validBudgetRequest, false)
	c.Params = gin.Params{{Key: "id", Value: "budget-123"}}

	UpdateBudget(db)(c)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", recorder.Code)
	}
}

// TestUpdateBudgetInvalidInput checks that invalid amounts are rejected.
func TestUpdateBudgetInvalidInput(t *testing.T) {
	db := &budgetFakeDB{}

	body := `{
		"category_id": "category-123",
		"amount": "-100",
		"period_start": "2026-12-01",
		"period_end": "2026-12-31"
	}`

	c, recorder := newBudgetContext(http.MethodPut, "/api/budgets/budget-123", body, true)
	c.Params = gin.Params{{Key: "id", Value: "budget-123"}}

	UpdateBudget(db)(c)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d", recorder.Code)
	}
}

// TestDeleteBudget checks successful budget deletion.
func TestDeleteBudget(t *testing.T) {
	db := &budgetFakeDB{}

	c, recorder := newBudgetContext(http.MethodDelete, "/api/budgets/budget-123", "", true)
	c.Params = gin.Params{{Key: "id", Value: "budget-123"}}

	DeleteBudget(db)(c)
	c.Writer.WriteHeaderNow()

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("Expected status 204, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestDeleteBudgetNotFound checks that missing budgets return 404.
func TestDeleteBudgetNotFound(t *testing.T) {
	db := &budgetFakeDB{
		execNoRows: true,
	}

	c, recorder := newBudgetContext(http.MethodDelete, "/api/budgets/missing", "", true)
	c.Params = gin.Params{{Key: "id", Value: "missing"}}

	DeleteBudget(db)(c)
	c.Writer.WriteHeaderNow()

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("Expected status 404, got %d", recorder.Code)
	}
}

// TestDeleteBudgetUnauthorized checks authentication requirements.
func TestDeleteBudgetUnauthorized(t *testing.T) {
	db := &budgetFakeDB{}

	c, recorder := newBudgetContext(http.MethodDelete, "/api/budgets/budget-123", "", false)
	c.Params = gin.Params{{Key: "id", Value: "budget-123"}}

	DeleteBudget(db)(c)
	c.Writer.WriteHeaderNow()

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", recorder.Code)
	}
}

// TestDeleteBudgetDatabaseError checks unexpected database failures.
func TestDeleteBudgetDatabaseError(t *testing.T) {
	db := &budgetFakeDB{
		execError: errors.New("simulated database failure"),
	}

	c, recorder := newBudgetContext(http.MethodDelete, "/api/budgets/budget-123", "", true)
	c.Params = gin.Params{{Key: "id", Value: "budget-123"}}

	DeleteBudget(db)(c)
	c.Writer.WriteHeaderNow()

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status 500, got %d", recorder.Code)
	}
}

// TestDeleteBudgetInvalidID checks malformed UUID database errors.
func TestDeleteBudgetInvalidID(t *testing.T) {
	db := &budgetFakeDB{
		execError: &pgconn.PgError{Code: "22P02"},
	}

	c, recorder := newBudgetContext(http.MethodDelete, "/api/budgets/not-a-uuid", "", true)
	c.Params = gin.Params{{Key: "id", Value: "not-a-uuid"}}

	DeleteBudget(db)(c)
	c.Writer.WriteHeaderNow()

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d", recorder.Code)
	}
}
