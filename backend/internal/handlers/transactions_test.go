package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// transactionTestDB simulates database operations for transaction tests.
type transactionTestDB struct {
	row          pgx.Row
	rows         pgx.Rows
	queryErr     error
	execErr      error
	rowsAffected int64
}

// Query simulates retrieving multiple database records.
func (db *transactionTestDB) Query(
	ctx context.Context,
	sql string,
	args ...any,
) (pgx.Rows, error) {
	return db.rows, db.queryErr
}

// QueryRow simulates retrieving or creating one database record.
func (db *transactionTestDB) QueryRow(
	ctx context.Context,
	sql string,
	args ...any,
) pgx.Row {
	return db.row
}

// Exec simulates executing a database command.
func (db *transactionTestDB) Exec(
	ctx context.Context,
	sql string,
	args ...any,
) (pgconn.CommandTag, error) {
	if db.execErr != nil {
		return pgconn.CommandTag{}, db.execErr
	}
	// Return the configured number of affected rows.
	return pgconn.NewCommandTag(
		"DELETE " + strconv.FormatInt(db.rowsAffected, 10),
	), nil

}

// transactionTestRow simulates a row returned by PostgreSQL.
type transactionTestRow struct {
	values []any
	err    error
}

// Scan copies simulated database values into the handler variables.
func (r *transactionTestRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}

	if len(dest) != len(r.values) {
		return errors.New("incorrect number of scan destinations")
	}

	for i, value := range r.values {
		switch target := dest[i].(type) {
		case *string:
			*target = value.(string)
		case **string:
			if value != nil {
				description := value.(string)
				*target = &description
			}
		case *time.Time:
			*target = value.(time.Time)
		default:
			return errors.New("unsupported scan destination")
		}
	}

	return nil
} // TestCreateTransaction checks whether a transaction is created successfully.
func TestCreateTransaction(t *testing.T) {
	// Use Gin's test mode to avoid unnecessary debug output.
	gin.SetMode(gin.TestMode)

	// Prepare a sample transaction date.
	transactionDate := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	// Prepare a fake database response.
	db := &transactionTestDB{
		row: &transactionTestRow{
			values: []any{
				"transaction-123",
				"account-123",
				"category-123",
				"expense",
				"1500.00",
				"Monthly groceries",
				transactionDate,
			},
		},
	}

	// Prepare the transaction details sent by the frontend.
	requestBody := `{
		"account_id": "account-123",
		"category_id": "category-123",
		"type": "expense",
		"amount": "1500.00",
		"description": "Monthly groceries",
		"transaction_date": "2026-11-30"
	}`

	// Create a test HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the handler response.
	recorder := httptest.NewRecorder()

	// Create a Gin test context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the transaction creation handler.
	CreateTransaction(db)(c)

	// Check for HTTP 201 Created.
	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusCreated,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Check whether the response contains the transaction description.
	if !strings.Contains(recorder.Body.String(), "Monthly groceries") {
		t.Errorf(
			"Expected response to contain transaction description, got: %s",
			recorder.Body.String(),
		)
	}
}

// TestCreateTransactionUnauthorized checks that unauthenticated users are rejected.
func TestCreateTransactionUnauthorized(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a fake database.
	db := &transactionTestDB{}

	// Create a test request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions",
		strings.NewReader(`{}`),
	)

	// Capture the response.
	recorder := httptest.NewRecorder()

	// Create a Gin test context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Execute the handler without setting an authenticated user.
	CreateTransaction(db)(c)

	// Check that the request is rejected.
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusUnauthorized,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestCreateTransactionInvalidType checks that invalid transaction types are rejected.
func TestCreateTransactionInvalidType(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a fake database.
	db := &transactionTestDB{}

	// Prepare a request with an invalid transaction type.
	requestBody := `{
		"account_id": "account-123",
		"category_id": "category-123",
		"type": "transfer",
		"amount": "1500.00",
		"description": "Test transaction",
		"transaction_date": "2026-11-30"
	}`

	// Create a test HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the response.
	recorder := httptest.NewRecorder()

	// Create a Gin test context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the handler.
	CreateTransaction(db)(c)

	// Check that the invalid type is rejected.
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusBadRequest,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestCreateTransactionInvalidAmount checks that invalid amounts are rejected.
func TestCreateTransactionInvalidAmount(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a fake database.
	db := &transactionTestDB{}

	// Prepare a request with an invalid negative amount.
	requestBody := `{
		"account_id": "account-123",
		"category_id": "category-123",
		"type": "expense",
		"amount": "-1500.00",
		"description": "Test transaction",
		"transaction_date": "2026-11-30"
	}`

	// Create a test HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the response.
	recorder := httptest.NewRecorder()

	// Create a Gin test context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the handler.
	CreateTransaction(db)(c)

	// Check that the invalid amount is rejected.
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusBadRequest,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestCreateTransactionInvalidDate checks that invalid dates are rejected.
func TestCreateTransactionInvalidDate(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a fake database.
	db := &transactionTestDB{}

	// Prepare a request with an invalid date.
	requestBody := `{
		"account_id": "account-123",
		"category_id": "category-123",
		"type": "expense",
		"amount": "1500.00",
		"description": "Test transaction",
		"transaction_date": "30-11-2026"
	}`

	// Create a test HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the response.
	recorder := httptest.NewRecorder()

	// Create a Gin test context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the handler.
	CreateTransaction(db)(c)

	// Check that the invalid date is rejected.
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusBadRequest,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestCreateTransactionDatabaseError checks how the handler handles database failures.
func TestCreateTransactionDatabaseError(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Simulate a database error when scanning the inserted transaction.
	db := &transactionTestDB{
		row: &transactionTestRow{
			err: errors.New("database connection failed"),
		},
	}

	// Prepare a valid transaction request.
	requestBody := `{
		"account_id": "account-123",
		"category_id": "category-123",
		"type": "expense",
		"amount": "1500.00",
		"description": "Monthly groceries",
		"transaction_date": "2026-11-30"
	}`

	// Create the HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the response.
	recorder := httptest.NewRecorder()

	// Create a Gin test context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the handler.
	CreateTransaction(db)(c)

	// Check that the database error produces HTTP 500.
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusInternalServerError,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestCreateTransactionForeignKeyError checks that invalid references are rejected.
func TestCreateTransactionForeignKeyError(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Simulate a PostgreSQL foreign-key constraint violation.
	db := &transactionTestDB{
		row: &transactionTestRow{
			err: &pgconn.PgError{
				Code:    "23503",
				Message: "foreign key violation",
			},
		},
	}

	// Prepare a valid-looking transaction request.
	requestBody := `{
		"account_id": "invalid-account",
		"category_id": "category-123",
		"type": "expense",
		"amount": "1500.00",
		"description": "Test transaction",
		"transaction_date": "2026-11-30"
	}`

	// Create the HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the response.
	recorder := httptest.NewRecorder()

	// Create a Gin test context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the handler.
	CreateTransaction(db)(c)

	// Check that the foreign-key error returns HTTP 400.
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusBadRequest,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// transactionTestRows simulates multiple rows returned by a database query.
type transactionTestRows struct {
	pgx.Rows
	data    [][]string
	current int
	err     error
}

// Next moves to the next available row.
func (r *transactionTestRows) Next() bool {
	if r.current >= len(r.data) {
		return false
	}

	r.current++
	return true
}

// Scan copies the current row's values into the handler's variables.
func (r *transactionTestRows) Scan(dest ...any) error {
	row := r.data[r.current-1]

	if len(dest) != len(row) {
		return errors.New("incorrect number of scan destinations")
	}

	for i, value := range row {
		target, ok := dest[i].(*string)
		if !ok {
			return errors.New("expected string destination")
		}

		*target = value
	}

	return nil
}

// Err returns any simulated database error.
func (r *transactionTestRows) Err() error {
	return r.err
}

// Close simulates closing the database rows.
func (r *transactionTestRows) Close() {}

// TestGetTransactions checks whether the handler successfully retrieves transactions.
func TestGetTransactions(t *testing.T) {
	// Create a mock database row containing one transaction.
	mockRows := &transactionTestRows{
		data: [][]string{
			{
				"transaction-123",
				"account-123",
				"category-123",
				"expense",
				"2500.00",
				"Monthly groceries",
				"2026-11-30",
				"2026-11-30 10:00:00+00",
				"2026-11-30 10:00:00+00",
			},
		},
	}

	// Connect the mock rows to the mock database.
	db := &transactionTestDB{
		rows: mockRows,
	}

	// Create a test HTTP request and response recorder.
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)

	// Simulate an authenticated user.
	c.Set("userID", "user-123")
	c.Request = httptest.NewRequest(http.MethodGet, "/api/transactions", nil)

	// Execute the handler.
	GetTransactions(db)(c)

	// Check that the request succeeds.
	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}

	// Check that the returned transaction contains the expected information.
	if !strings.Contains(recorder.Body.String(), "Monthly groceries") {
		t.Error("Expected transaction description in response")
	}

	if !strings.Contains(recorder.Body.String(), "transaction-123") {
		t.Error("Expected transaction ID in response")
	}
}

// TestGetTransactionsUnauthorized checks that unauthenticated users cannot retrieve transactions.
func TestGetTransactionsUnauthorized(t *testing.T) {
	// Create a mock database.
	db := &transactionTestDB{}

	// Create a test HTTP request and response recorder.
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)

	// Do not set userID, simulating an unauthenticated user.
	c.Request = httptest.NewRequest(http.MethodGet, "/api/transactions", nil)

	// Execute the handler.
	GetTransactions(db)(c)

	// Verify that access is rejected.
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestGetTransactionsDatabaseError checks how the handler responds when the database query fails.
func TestGetTransactionsDatabaseError(t *testing.T) {
	// Simulate a database query error.
	db := &transactionTestDB{
		queryErr: errors.New("database connection failed"),
	}

	// Create a test HTTP request and response recorder.
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)

	// Simulate an authenticated user.
	c.Set("userID", "user-123")
	c.Request = httptest.NewRequest(http.MethodGet, "/api/transactions", nil)

	// Execute the handler.
	GetTransactions(db)(c)

	// Verify that the handler returns an internal server error.
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status 500, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestGetTransactionsEmpty checks that an empty transaction list returns an empty JSON array.
func TestGetTransactionsEmpty(t *testing.T) {
	// Simulate a successful query with no transaction rows.
	db := &transactionTestDB{
		rows: &transactionTestRows{
			data: [][]string{},
		},
	}

	// Create a test HTTP request and response recorder.
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)

	// Simulate an authenticated user.
	c.Set("userID", "user-123")
	c.Request = httptest.NewRequest(http.MethodGet, "/api/transactions", nil)

	// Execute the handler.
	GetTransactions(db)(c)

	// Verify that the request succeeds.
	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", recorder.Code)
	}

	// Verify that the response is an empty JSON array.
	if strings.TrimSpace(recorder.Body.String()) != "[]" {
		t.Errorf("Expected empty array [], got %s", recorder.Body.String())
	}
}

// TestGetTransactionByID checks whether a user can retrieve their own transaction.
func TestGetTransactionByID(t *testing.T) {
	// Prepare a mock database row containing one transaction.
	db := &transactionTestDB{
		row: &transactionTestRow{
			values: []any{
				"transaction-123",
				"account-123",
				"category-123",
				"expense",
				"2500.00",
				"Monthly groceries",
				"2026-11-30",
				"2026-11-30 10:00:00+00",
				"2026-11-30 10:00:00+00",
			},
		},
	}

	// Create a test router with the transaction ID route.
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Simulate authentication before calling the handler.
	router.GET("/api/transactions/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		GetTransactionByID(db)(c)
	})

	// Send a request for the transaction.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/transactions/transaction-123",
		nil,
	)
	router.ServeHTTP(recorder, request)

	// Verify that the request succeeds.
	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}

	// Verify that the correct transaction was returned.
	if !strings.Contains(recorder.Body.String(), "Monthly groceries") {
		t.Error("Expected transaction description in response")
	}

	if !strings.Contains(recorder.Body.String(), "transaction-123") {
		t.Error("Expected transaction ID in response")
	}
}

// TestGetTransactionByIDUnauthorized checks that unauthenticated users cannot retrieve transactions.
func TestGetTransactionByIDUnauthorized(t *testing.T) {
	// Create a mock database.
	db := &transactionTestDB{}

	// Create a test router.
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Register the route without setting an authenticated user.
	router.GET("/api/transactions/:id", GetTransactionByID(db))

	// Send a request without authentication.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/transactions/transaction-123",
		nil,
	)
	router.ServeHTTP(recorder, request)

	// Verify that access is rejected.
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestGetTransactionByIDNotFound checks that unavailable transactions return 404.
func TestGetTransactionByIDNotFound(t *testing.T) {
	// Simulate a database query that finds no matching transaction.
	db := &transactionTestDB{
		row: &transactionTestRow{
			err: pgx.ErrNoRows,
		},
	}

	// Create a test router.
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Simulate an authenticated user.
	router.GET("/api/transactions/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		GetTransactionByID(db)(c)
	})

	// Request a transaction that doesn't exist or isn't owned by this user.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/transactions/transaction-999",
		nil,
	)
	router.ServeHTTP(recorder, request)

	// Verify that the handler returns 404.
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("Expected status 404, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestGetTransactionByIDDatabaseError checks how unexpected database errors are handled.
func TestGetTransactionByIDDatabaseError(t *testing.T) {
	// Simulate an unexpected database error.
	db := &transactionTestDB{
		row: &transactionTestRow{
			err: errors.New("database connection failed"),
		},
	}

	// Create a test router.
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Simulate an authenticated user.
	router.GET("/api/transactions/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		GetTransactionByID(db)(c)
	})

	// Send the request.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/transactions/transaction-123",
		nil,
	)
	router.ServeHTTP(recorder, request)

	// Verify that the handler returns an internal server error.
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status 500, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestUpdateTransaction checks whether a user can update their own transaction.
func TestUpdateTransaction(t *testing.T) {
	// Prepare the updated transaction returned by the mock database.
	db := &transactionTestDB{
		row: &transactionTestRow{
			values: []any{
				"transaction-123",
				"account-123",
				"category-123",
				"expense",
				"3000.00",
				"Updated groceries",
				time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	// Create a test router.
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Simulate an authenticated user.
	router.PUT("/api/transactions/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		UpdateTransaction(db)(c)
	})

	// Prepare the updated transaction details.
	requestBody := `{
        "account_id": "account-123",
        "category_id": "category-123",
        "type": "expense",
        "amount": "3000.00",
        "description": "Updated groceries",
        "transaction_date": "2026-11-30"
    }`

	// Send the update request.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/transactions/transaction-123",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	// Verify that the update succeeds.
	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}

	// Verify that the updated details are returned.
	if !strings.Contains(recorder.Body.String(), "3000.00") {
		t.Error("Expected updated amount in response")
	}

	if !strings.Contains(recorder.Body.String(), "Updated groceries") {
		t.Error("Expected updated description in response")
	}
}

// TestUpdateTransactionUnauthorized checks that unauthenticated users cannot update transactions.
func TestUpdateTransactionUnauthorized(t *testing.T) {
	// Create a mock database.
	db := &transactionTestDB{}

	// Create a test router without authentication.
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.PUT("/api/transactions/:id", UpdateTransaction(db))

	// Send an update request without authentication.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/transactions/transaction-123",
		strings.NewReader(`{}`),
	)
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	// Verify that the request is rejected.
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestDeleteTransaction checks whether a user can delete their own transaction.
func TestDeleteTransaction(t *testing.T) {
	// Create a mock database.
	db := &transactionTestDB{
		rowsAffected: 1,
	}

	// Create a test router.
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Simulate an authenticated user.
	router.DELETE("/api/transactions/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		DeleteTransaction(db)(c)
	})

	// Send the delete request.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodDelete,
		"/api/transactions/transaction-123",
		nil,
	)

	router.ServeHTTP(recorder, request)

	// Verify that deletion succeeds.
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("Expected status 204, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestDeleteTransactionUnauthorized checks that unauthenticated users cannot delete transactions.
func TestDeleteTransactionUnauthorized(t *testing.T) {
	// Create a mock database.
	db := &transactionTestDB{}

	// Create a test router without authentication.
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.DELETE("/api/transactions/:id", DeleteTransaction(db))

	// Send the delete request.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodDelete,
		"/api/transactions/transaction-123",
		nil,
	)

	router.ServeHTTP(recorder, request)

	// Verify that access is rejected.
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestDeleteTransactionNotFound checks that missing transactions return 404.
func TestDeleteTransactionNotFound(t *testing.T) {
	// Simulate a successful query that deletes zero rows.
	db := &transactionTestDB{
		rowsAffected: 0,
	}

	// Create a test router.
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Simulate an authenticated user.
	router.DELETE("/api/transactions/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		DeleteTransaction(db)(c)
	})

	// Send the delete request.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodDelete,
		"/api/transactions/transaction-999",
		nil,
	)

	router.ServeHTTP(recorder, request)

	// Verify that the handler returns 404.
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("Expected status 404, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}

// TestDeleteTransactionDatabaseError checks how database failures are handled.
func TestDeleteTransactionDatabaseError(t *testing.T) {
	// Simulate a database error.
	db := &transactionTestDB{
		execErr: errors.New("database connection failed"),
	}

	// Create a test router.
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Simulate an authenticated user.
	router.DELETE("/api/transactions/:id", func(c *gin.Context) {
		c.Set("userID", "user-123")
		DeleteTransaction(db)(c)
	})

	// Send the delete request.
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodDelete,
		"/api/transactions/transaction-123",
		nil,
	)

	router.ServeHTTP(recorder, request)

	// Verify that the handler returns an internal server error.
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status 500, got %d. Response: %s",
			recorder.Code, recorder.Body.String())
	}
}
