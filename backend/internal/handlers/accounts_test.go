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

// fakeDB simulates the database for our handler tests.
type fakeDB struct {
	rows       pgx.Rows
	queryErr   error   // Simulate a query error if needed.
	queryRow   pgx.Row // Simulate a single row query if needed.
	execNoRows bool    // Simulate a DELETE that affects no rows.
	execError  error   // Simulate an Exec error if needed.
}

// Query simulates a database query and returns our fake rows.
func (db *fakeDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return db.rows, db.queryErr
}

// QueryRow simulates a database query that returns one row.
func (db *fakeDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	// Return a placeholder row; existing GET tests do not call this method.
	return db.queryRow
}

// Exec simulates executing a database command in unit tests.
func (f *fakeDB) Exec(
	ctx context.Context,
	sql string,
	args ...any,
) (pgconn.CommandTag, error) {
	// Simulate a database error if configured.
	if f.execError != nil {
		return pgconn.CommandTag{}, f.execError
	}

	// Simulate an account that does not exist
	if f.execNoRows {
		return pgconn.NewCommandTag("DELETE 0"), nil
	}

	return pgconn.NewCommandTag("DELETE 1"), nil
}

// / fakeRow simulates a single row returned by PostgreSQL.
type fakeRow struct {
	// Store the account details returned by the simulated database.
	data    []string
	scanErr error // Simulate a scan error if needed.
}

// Scan copies the simulated account details into the handler variables.
func (r *fakeRow) Scan(dest ...any) error {
	// Check that the number of values matches the destinations.
	if len(dest) != len(r.data) {
		return pgx.ErrNoRows
	}

	// Copy each account value into its corresponding variable.
	for i, value := range r.data {
		target, ok := dest[i].(*string)

		// Ensure the destination is a string variable.
		if !ok {
			return pgx.ErrNoRows
		}

		*target = value
	}

	return nil
}

// fakeRows simulates the rows returned by PostgreSQL.
type fakeRows struct {
	// Embed pgx.Rows to satisfy the remaining interface methods.
	pgx.Rows

	// Store the sample account records.
	data [][]string

	// Track the current row being processed.
	current int
}

// Next moves to the next available account record.
func (r *fakeRows) Next() bool {
	r.current++
	return r.current < len(r.data)
}

// Scan copies the current account values into the provided variables.
func (r *fakeRows) Scan(dest ...any) error {
	// Ensure the number of destination variables matches the row.
	if len(dest) != len(r.data[r.current]) {
		return pgx.ErrNoRows
	}

	// Copy each value into its corresponding string variable.
	for i, value := range r.data[r.current] {
		target, ok := dest[i].(*string)
		if !ok {
			return pgx.ErrNoRows
		}

		*target = value
	}

	return nil
}

// Err reports whether reading the rows produced an error.
func (r *fakeRows) Err() error {
	return nil
}

// Close simulates closing the database rows.
func (r *fakeRows) Close() {}

// TestGetAccounts verifies successful account retrieval.
func TestGetAccounts(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a simulated authenticated user ID.
	userID := "123e4567-e89b-12d3-a456-426614174000"

	// Create a fake database with one sample account.
	mockDB := &fakeDB{
		rows: &fakeRows{
			data: [][]string{
				{
					"account-123",
					"Test Savings",
					"savings",
					"LKR",
					"5000.00",
					"2026-11-15 10:00:00+00",
				},
			},
			current: -1,
		},
	}

	// Create a test router.
	router := gin.New()

	// Register the handler with a simulated authenticated user.
	router.GET("/accounts", func(c *gin.Context) {
		// Simulate the user ID normally provided by authentication middleware.
		c.Set("userID", userID)

		// Execute the actual accounts handler.
		GetAccounts(mockDB)(c)
	})

	// Create a simulated GET request.
	request := httptest.NewRequest(http.MethodGet, "/accounts", nil)

	// Record the HTTP response.
	response := httptest.NewRecorder()

	// Execute the request.
	router.ServeHTTP(response, request)

	// Verify that the API returns HTTP 200.
	if response.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", response.Code)
	}

	// Verify that the response contains the sample account.
	if !strings.Contains(response.Body.String(), "Test Savings") {
		t.Errorf("Expected Test Savings in response, got %s", response.Body.String())
	}
}

// TestGetAccountsUnauthorized verifies that requests without an authenticated user are rejected.
func TestGetAccountsUnauthorized(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a fake database.
	mockDB := &fakeDB{}

	// Create a test router.
	router := gin.New()

	// Register the handler without setting a user ID.
	router.GET("/accounts", GetAccounts(mockDB))

	// Create a simulated GET request.
	request := httptest.NewRequest(http.MethodGet, "/accounts", nil)

	// Record the HTTP response.
	response := httptest.NewRecorder()

	// Execute the request.
	router.ServeHTTP(response, request)

	// Verify that the API returns HTTP 401 Unauthorized.
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", response.Code)
	}

	// Verify that the response contains the unauthorized message.
	if !strings.Contains(response.Body.String(), "Unauthorized") {
		t.Errorf("Expected Unauthorized message, got %s", response.Body.String())
	}
}

// TestGetAccountsDatabaseError verifies that database failures return HTTP 500.
func TestGetAccountsDatabaseError(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a fake database that returns an error.
	mockDB := &fakeDB{
		queryErr: errors.New("simulated database failure"),
	}

	// Create a test router.
	router := gin.New()

	// Simulate an authenticated user.
	router.GET("/accounts", func(c *gin.Context) {
		// Set the user ID normally provided by authentication middleware.
		c.Set("userID", "123e4567-e89b-12d3-a456-426614174000")

		// Execute the actual accounts handler.
		GetAccounts(mockDB)(c)
	})

	// Create a simulated GET request.
	request := httptest.NewRequest(http.MethodGet, "/accounts", nil)

	// Record the HTTP response.
	response := httptest.NewRecorder()

	// Execute the request.
	router.ServeHTTP(response, request)

	// Verify that the API returns HTTP 500.
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status 500, got %d", response.Code)
	}

	// Verify that the expected error message is returned.
	if !strings.Contains(response.Body.String(), "Could not retrieve accounts") {
		t.Errorf("Expected database error message, got %s", response.Body.String())
	}
}

// TestCreateAccount checks whether an account can be created successfully.
func TestCreateAccount(t *testing.T) {
	// Use Gin's test mode to avoid unnecessary debug output.
	gin.SetMode(gin.TestMode)

	// Prepare a fake database with a simulated account response.
	db := &fakeDB{
		queryRow: &fakeRow{
			data: []string{
				"account-123",
				"Savings Account",
				"savings",
				"LKR",
				"5000.00",
				"2026-11-17 10:00:00+00",
			},
		},
	}

	// Prepare the account details sent by the frontend.
	requestBody := `{
		"name": "Savings Account",
		"account_type": "savings",
		"currency": "LKR",
		"initial_balance": "5000.00"
	}`

	// Create a test HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/accounts",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Create a response recorder to capture the handler response.
	recorder := httptest.NewRecorder()

	// Create a Gin context for the test request.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the account creation handler.
	CreateAccount(db)(c)

	// Check whether the handler returned HTTP 201 Created.
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Expected status %d, got %d. Response: %s",
			http.StatusCreated,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Check whether the response contains the created account name.
	if !strings.Contains(recorder.Body.String(), "Savings Account") {
		t.Errorf("Expected response to contain account name, got: %s",
			recorder.Body.String(),
		)
	}
}

// TestCreateAccountUnauthorized checks whether unauthenticated users are rejected.
func TestCreateAccountUnauthorized(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a fake database.
	db := &fakeDB{}

	// Prepare a valid account creation request.
	requestBody := `{
		"name": "Savings Account",
		"account_type": "savings",
		"currency": "LKR",
		"initial_balance": "5000.00"
	}`

	// Create a test HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/accounts",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the handler response.
	recorder := httptest.NewRecorder()

	// Create a Gin context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Do not set userID, simulating an unauthenticated request.

	// Execute the account creation handler.
	CreateAccount(db)(c)

	// Verify that the handler rejects the request.
	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

// TestCreateAccountInvalidInput checks whether invalid account details are rejected.
func TestCreateAccountInvalidInput(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a fake database.
	db := &fakeDB{}

	// Prepare a request with an unsupported account type.
	requestBody := `{
		"name": "Savings Account",
		"account_type": "unsupported",
		"currency": "LKR",
		"initial_balance": "5000.00"
	}`

	// Create a test HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/accounts",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the handler response.
	recorder := httptest.NewRecorder()

	// Create a Gin context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the account creation handler.
	CreateAccount(db)(c)

	// Verify that invalid input is rejected.
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d. Response: %s",
			http.StatusBadRequest,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestCreateAccountDatabaseError checks how the handler handles database failures.
func TestCreateAccountDatabaseError(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Configure the fake database to return an error during insertion.
	db := &fakeDB{
		queryRow: &fakeRow{
			scanErr: errors.New("simulated database error"),
		},
	}

	// Prepare valid account details.
	requestBody := `{
		"name": "Savings Account",
		"account_type": "savings",
		"currency": "LKR",
"initial_balance": "5000.00"	}`

	// Create a test HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/accounts",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the handler response.
	recorder := httptest.NewRecorder()

	// Create a Gin context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the account creation handler.
	CreateAccount(db)(c)

	// Verify that the handler returns an internal server error.
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d. Response: %s",
			http.StatusInternalServerError,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestCreateAccountInvalidDecimal checks whether excessive decimal places are rejected.
func TestCreateAccountInvalidDecimal(t *testing.T) {
	// Use Gin's test mode.
	gin.SetMode(gin.TestMode)

	// Create a fake database.
	db := &fakeDB{}

	// Provide a balance with three decimal places.
	requestBody := `{
		"name": "Savings Account",
		"account_type": "savings",
		"currency": "LKR",
		"initial_balance": "5000.123"
	}`

	// Create a test HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/accounts",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Capture the handler response.
	recorder := httptest.NewRecorder()

	// Create a Gin context.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the account creation handler.
	CreateAccount(db)(c)

	// Verify that excessive decimal places are rejected.
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d. Response: %s",
			http.StatusBadRequest,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestCreateAccountBalanceExceedsLimit checks whether balances
// exceeding the database limit are rejected.
func TestCreateAccountBalanceExceedsLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a fake database because invalid input should be rejected
	// before any database operation takes place.
	db := &fakeDB{}

	// Send an amount that exceeds NUMERIC(12,2).
	requestBody := `{
        "name": "Savings Account",
        "account_type": "savings",
        "currency": "LKR",
        "initial_balance": "10000000000.00"
    }`

	// Create a simulated HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/accounts",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Create a recorder to capture the handler's response.
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Set("userID", "user-123")

	// Execute the account creation handler.
	CreateAccount(db)(c)

	// Confirm that the handler rejects the excessive balance.
	if recorder.Code != http.StatusBadRequest {
		t.Errorf(
			"Expected status %d, got %d. Response: %s",
			http.StatusBadRequest,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestCreateAccountDefaultBalance checks whether a missing initial balance defaults to zero.
func TestCreateAccountDefaultBalance(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Prepare a fake database with a successful insert response.
	db := &fakeDB{
		queryRow: &fakeRow{
			data: []string{
				"account-123",
				"Main Savings",
				"savings",
				"LKR",
				"0",
				"2026-11-17 10:00:00+00",
			},
		},
	}

	// Send an account request without an initial_balance field.
	requestBody := `{
		"name": "Main Savings",
		"account_type": "savings",
		"currency": "LKR"
	}`

	// Create a simulated HTTP request.
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/accounts",
		strings.NewReader(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	// Create a recorder to capture the response.
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Set("userID", "user-123")

	// Execute the account creation handler.
	CreateAccount(db)(c)

	// Confirm that the account was created successfully.
	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusCreated,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Confirm that the returned initial balance is zero.
	if !strings.Contains(recorder.Body.String(), `"initial_balance":"0"`) {
		t.Errorf("Expected initial balance to be 0, got: %s", recorder.Body.String())
	}
}

// TestGetAccountByID checks whether an authenticated user can retrieve their account.
func TestGetAccountByID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Prepare a fake database with a successful account response.
	db := &fakeDB{
		queryRow: &fakeRow{
			data: []string{
				"account-123",
				"My Savings",
				"savings",
				"LKR",
				"50000.00",
				"2026-11-28 10:00:00+00",
			},
		},
	}

	// Create a simulated GET request for a specific account.
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/accounts/account-123",
		nil,
	)

	// Create a recorder to capture the HTTP response.
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Set the account ID URL parameter.
	c.Params = gin.Params{
		{Key: "id", Value: "account-123"},
	}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the GetAccountByID handler.
	GetAccountByID(db)(c)

	// Verify that the handler returns HTTP 200.
	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusOK,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// Verify that the expected account name is returned.
	if !strings.Contains(recorder.Body.String(), "My Savings") {
		t.Errorf("Expected account name in response, got: %s", recorder.Body.String())
	}
}

// TestGetAccountByIDNotFound checks whether a missing account returns 404.
func TestGetAccountByIDNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Simulate a database response indicating that no account was found.
	db := &fakeDB{
		queryRow: &fakeRow{
			scanErr: pgx.ErrNoRows,
		},
	}

	// Create a simulated GET request.
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/accounts/account-999",
		nil,
	)

	// Capture the handler's HTTP response.
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req

	// Set the account ID from the URL.
	c.Params = gin.Params{
		{Key: "id", Value: "account-999"},
	}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the handler.
	GetAccountByID(db)(c)

	// Verify that a missing account returns HTTP 404.
	if recorder.Code != http.StatusNotFound {
		t.Errorf(
			"Expected status %d, got %d. Response: %s",
			http.StatusNotFound,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestGetAccountByIDUnauthorized checks that unauthenticated users cannot retrieve an account.
func TestGetAccountByIDUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a test database.
	db := &fakeDB{}

	// Create a request to retrieve an account.
	req := httptest.NewRequest(http.MethodGet, "/api/accounts/account-123", nil)
	recorder := httptest.NewRecorder()

	// Create a Gin test context without setting a user ID.
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Call the handler without an authenticated user.
	GetAccountByID(db)(c)

	// Confirm that the request is rejected.
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

// TestUpdateAccount checks whether an authenticated user can update their account.
func TestUpdateAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Simulate a successful database update.
	db := &fakeDB{
		queryRow: &fakeRow{
			data: []string{"account-123"},
		},
	}

	// Prepare the updated account details.
	body := `{
		"name": "Updated Savings",
		"account_type": "savings",
		"currency": "LKR",
		"initial_balance": "75000.00"
	}`

	// Create a PUT request for the account.
	req := httptest.NewRequest(
		http.MethodPut,
		"/api/accounts/account-123",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Call the update handler.
	UpdateAccount(db)(c)

	// Confirm that the account was updated successfully.
	if recorder.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d. Response: %s",
			http.StatusOK, recorder.Code, recorder.Body.String())
	}

	// Confirm that the success message is returned.
	if !strings.Contains(recorder.Body.String(), "Account updated successfully") {
		t.Errorf("Expected success message, got: %s", recorder.Body.String())
	}
}

// TestUpdateAccountNotFound checks whether a missing account returns 404.
func TestUpdateAccountNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Simulate a database response indicating that no account was found.
	db := &fakeDB{
		queryRow: &fakeRow{
			scanErr: pgx.ErrNoRows,
		},
	}

	// Prepare valid account details.
	body := `{
		"name": "Updated Savings",
		"account_type": "savings",
		"currency": "LKR",
		"initial_balance": "75000.00"
	}`

	// Create a request for an account that does not exist.
	req := httptest.NewRequest(
		http.MethodPut,
		"/api/accounts/account-999",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-999"}}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Call the update handler.
	UpdateAccount(db)(c)

	// Confirm that the handler returns 404 Not Found.
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("Expected status %d, got %d. Response: %s",
			http.StatusNotFound, recorder.Code, recorder.Body.String())
	}
}

// TestUpdateAccountUnauthorized checks that unauthenticated users cannot update accounts.
func TestUpdateAccountUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a test database.
	db := &fakeDB{}

	// Prepare valid account details.
	body := `{
		"name": "Updated Savings",
		"account_type": "savings",
		"currency": "LKR",
		"initial_balance": "75000.00"
	}`

	// Create a PUT request without an authenticated user.
	req := httptest.NewRequest(
		http.MethodPut,
		"/api/accounts/account-123",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Do not set userID, simulating an unauthenticated request.
	UpdateAccount(db)(c)

	// Confirm that the request is rejected.
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status %d, got %d. Response: %s",
			http.StatusUnauthorized, recorder.Code, recorder.Body.String())
	}
}

// TestUpdateAccountInvalidInput checks whether invalid account details are rejected.
func TestUpdateAccountInvalidInput(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a test database.
	db := &fakeDB{}

	// Prepare account details with an invalid account type.
	body := `{
		"name": "Updated Savings",
		"account_type": "invalid_type",
		"currency": "LKR",
		"initial_balance": "75000.00"
	}`

	// Create a PUT request with invalid account details.
	req := httptest.NewRequest(
		http.MethodPut,
		"/api/accounts/account-123",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Call the update handler.
	UpdateAccount(db)(c)

	// Confirm that invalid details are rejected.
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d. Response: %s",
			http.StatusBadRequest, recorder.Code, recorder.Body.String())
	}
}

// TestUpdateAccountInvalidDecimal checks that balances with more than two decimal places are rejected.
func TestUpdateAccountInvalidDecimal(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a test database.
	db := &fakeDB{}

	// Prepare account details with three decimal places.
	body := `{
		"name": "Updated Savings",
		"account_type": "savings",
		"currency": "LKR",
		"initial_balance": "75000.123"
	}`

	// Create a PUT request.
	req := httptest.NewRequest(
		http.MethodPut,
		"/api/accounts/account-123",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Call the update handler.
	UpdateAccount(db)(c)

	// Confirm that the invalid decimal is rejected.
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d. Response: %s",
			http.StatusBadRequest, recorder.Code, recorder.Body.String())
	}
}

// TestUpdateAccountBalanceExceedsLimit checks that excessively large balances are rejected.
func TestUpdateAccountBalanceExceedsLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a test database.
	db := &fakeDB{}

	// Prepare account details with a balance exceeding NUMERIC(12,2).
	body := `{
		"name": "Updated Savings",
		"account_type": "savings",
		"currency": "LKR",
		"initial_balance": "10000000000.00"
	}`

	// Create a PUT request.
	req := httptest.NewRequest(
		http.MethodPut,
		"/api/accounts/account-123",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Call the update handler.
	UpdateAccount(db)(c)

	// Confirm that the excessive balance is rejected.
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d. Response: %s",
			http.StatusBadRequest, recorder.Code, recorder.Body.String())
	}
}

// TestDeleteAccount checks whether an authenticated user can delete their account.
func TestDeleteAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Simulate a successful database deletion.
	db := &fakeDB{}

	// Create a DELETE request for the account.
	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/accounts/account-123",
		nil,
	)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Call the delete handler.
	DeleteAccount(db)(c)

	// Flush the response status so the test recorder can read it.
	c.Writer.WriteHeaderNow()

	// Confirm that the account was deleted successfully.
	if recorder.Code != http.StatusNoContent {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusNoContent,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestDeleteAccountNotFound checks whether deleting a missing account returns 404.
func TestDeleteAccountNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Configure the fake database to simulate no account being deleted.
	db := &fakeDB{
		execNoRows: true,
	}

	// Create a DELETE request for a missing account.
	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/accounts/account-123",
		nil,
	)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the delete handler.
	DeleteAccount(db)(c)

	// Flush the response so the recorder captures the status.
	c.Writer.WriteHeaderNow()

	// Confirm that the API returns 404.
	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusNotFound,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestDeleteAccountUnauthorized checks that unauthenticated users cannot delete accounts.
func TestDeleteAccountUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create the fake database.
	db := &fakeDB{}

	// Create a DELETE request.
	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/accounts/account-123",
		nil,
	)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Do not set userID, simulating an unauthenticated request.

	// Execute the delete handler.
	DeleteAccount(db)(c)

	// Flush the response.
	c.Writer.WriteHeaderNow()

	// Confirm that the API returns 401.
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusUnauthorized,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestDeleteAccountDatabaseError checks whether unexpected database errors return 500.
func TestDeleteAccountDatabaseError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Configure the fake database to return an unexpected error.
	db := &fakeDB{
		execError: errors.New("database connection failed"),
	}

	// Create a DELETE request.
	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/accounts/account-123",
		nil,
	)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the delete handler.
	DeleteAccount(db)(c)

	// Flush the response.
	c.Writer.WriteHeaderNow()

	// Confirm that the API returns 500.
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusInternalServerError,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}

// TestDeleteAccountForeignKeyConflict checks that accounts with transactions cannot be deleted.
func TestDeleteAccountForeignKeyConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Simulate a PostgreSQL foreign-key violation.
	db := &fakeDB{
		execError: &pgconn.PgError{
			Code: "23503",
		},
	}

	// Create a DELETE request.
	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/accounts/account-123",
		nil,
	)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "account-123"}}

	// Simulate an authenticated user.
	c.Set("userID", "user-123")

	// Execute the delete handler.
	DeleteAccount(db)(c)

	// Flush the response.
	c.Writer.WriteHeaderNow()

	// Confirm that the API returns 409 Conflict.
	if recorder.Code != http.StatusConflict {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusConflict,
			recorder.Code,
			recorder.Body.String(),
		)
	}
}
