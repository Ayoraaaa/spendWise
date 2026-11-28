package handlers

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// AccountDB defines the database operations required by account handlers.
type AccountDB interface {
	// Query executes a database query and returns multiple rows.
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)

	// QueryRow executes a query that returns a single row.
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row

	// Exec executes a query that does not return rows.
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// CreateAccountRequest represents the account details sent by the frontend.
type CreateAccountRequest struct {
	// Name identifies the account, such as Savings Account.
	Name string `json:"name" binding:"required"`

	// AccountType identifies the kind of account.
	AccountType string `json:"account_type" binding:"required"`

	// Currency represents the account currency, such as LKR.
	Currency string `json:"currency"`

	// InitialBalance stores the starting amount as a decimal string.
	// This avoids passing money through floating-point values.
	InitialBalance string `json:"initial_balance"`
}

// GetAccounts retrieves all accounts belonging to the authenticated user.
func GetAccounts(db AccountDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Retrieve the authenticated user's ID from the middleware.
		userID, exists := c.Get("userID")

		// Stop if the user ID is unavailable.
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		// Retrieve accounts belonging to the authenticated user.
		rows, err := db.Query(
			c.Request.Context(),
			`SELECT
				id::text,
				name,
				account_type,
				currency,
				initial_balance::text,
				created_at::text
			FROM accounts
			WHERE user_id = $1
			ORDER BY created_at DESC`,
			userID,
		)

		// Handle database query errors.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not retrieve accounts",
			})
			return
		}
		defer rows.Close()

		// Prepare a slice to store the account records.
		accounts := make([]gin.H, 0)

		// Read each account returned by PostgreSQL.
		for rows.Next() {
			var id string
			var name string
			var accountType string
			var currency string
			var initialBalance string
			var createdAt string

			// Copy database values into Go variables.
			err := rows.Scan(
				&id,
				&name,
				&accountType,
				&currency,
				&initialBalance,
				&createdAt,
			)

			// Stop if a database row cannot be read.
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Could not read account data",
				})
				return
			}

			// Add the account to the response.
			accounts = append(accounts, gin.H{
				"id":              id,
				"name":            name,
				"account_type":    accountType,
				"currency":        currency,
				"initial_balance": initialBalance,
				"created_at":      createdAt,
			})
		}

		// Check for errors that occurred while reading rows.
		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not retrieve accounts",
			})
			return
		}

		// Return the user's accounts.
		c.JSON(http.StatusOK, gin.H{
			"accounts": accounts,
		})
	}
}

// CreateAccount creates a new account for the authenticated user.
func CreateAccount(db AccountDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Retrieve the authenticated user's ID from the middleware.
		userID, exists := c.Get("userID")

		// Stop if the user ID is unavailable.
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		// Store the incoming account details.
		var request CreateAccountRequest

		// Convert the incoming JSON into our Go struct.
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid account details",
			})
			return
		}

		// Remove unnecessary spaces from the account name.
		request.Name = strings.TrimSpace(request.Name)

		// Normalize the account type.
		request.AccountType = strings.ToLower(
			strings.TrimSpace(request.AccountType),
		)

		// Normalize the currency.
		request.Currency = strings.ToUpper(
			strings.TrimSpace(request.Currency),
		)

		// Use LKR when no currency is provided.
		if request.Currency == "" {
			request.Currency = "LKR"
		}

		// Validate the account name.
		if len(request.Name) == 0 || len(request.Name) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Account name must contain between 1 and 100 characters",
			})
			return
		}

		// Allow only account types supported by the database.
		validTypes := map[string]bool{
			"cash":       true,
			"checking":   true,
			"savings":    true,
			"credit":     true,
			"investment": true,
			"other":      true,
		}

		// Reject unsupported account types.
		if !validTypes[request.AccountType] {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid account type",
			})
			return
		}

		// Ensure the currency contains exactly three uppercase letters.
		if len(request.Currency) != 3 ||
			request.Currency[0] < 'A' || request.Currency[0] > 'Z' ||
			request.Currency[1] < 'A' || request.Currency[1] > 'Z' ||
			request.Currency[2] < 'A' || request.Currency[2] > 'Z' {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Currency must contain three uppercase letters",
			})
			return
		}

		// Treat an omitted initial balance as zero.
		if strings.TrimSpace(request.InitialBalance) == "" {
			request.InitialBalance = "0"
		}

		// Remove surrounding spaces from the balance.
		request.InitialBalance = strings.TrimSpace(request.InitialBalance)

		// Check whether the balance is a valid number.
		balance, err := strconv.ParseFloat(request.InitialBalance, 64)

		// Reject invalid, NaN, and infinite balances.
		if err != nil || math.IsNaN(balance) || math.IsInf(balance, 0) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid initial balance",
			})
			return
		}

		// Split the balance into its whole-number and decimal parts.
		parts := strings.Split(request.InitialBalance, ".")

		// Reject balances with more than two decimal places.
		if len(parts) > 2 || (len(parts) == 2 && len(parts[1]) > 2) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Initial balance cannot have more than two decimal places",
			})
			return
		}

		// Reject balances that exceed NUMERIC(12,2).
		if math.Abs(balance) >= 10000000000 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Initial balance exceeds the allowed limit",
			})
			return
		}

		// Reject invalid, NaN, and infinite balances.
		if err != nil || math.IsNaN(balance) || math.IsInf(balance, 0) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid initial balance",
			})
			return
		}

		// Prepare variables to store the newly created account.
		var (
			id             string
			name           string
			accountType    string
			currency       string
			initialBalance string
			createdAt      string
		)

		// Insert the account and retrieve the created record.
		err = db.QueryRow(
			c.Request.Context(),
			`INSERT INTO accounts (
				user_id,
				name,
				account_type,
				currency,
				initial_balance
			)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING
				id::text,
				name,
				account_type,
				currency,
				initial_balance::text,
				created_at::text`,
			userID,
			request.Name,
			request.AccountType,
			request.Currency,
			request.InitialBalance,
		).Scan(
			&id,
			&name,
			&accountType,
			&currency,
			&initialBalance,
			&createdAt,
		)

		// Check whether the database insertion was successful.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not create account",
			})
			return
		}

		// Return the newly created account with HTTP 201 Created.
		c.JSON(http.StatusCreated, gin.H{
			"message": "Account created successfully",
			"account": gin.H{
				"id":              id,
				"name":            name,
				"account_type":    accountType,
				"currency":        currency,
				"initial_balance": initialBalance,
				"created_at":      createdAt,
			},
		})
	}
}

// GetAccountByID retrieves one account belonging to the authenticated user.
func GetAccountByID(db AccountDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the authenticated user's ID from the middleware.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Get the account ID from the URL parameter.
		accountID := c.Param("id")

		// Store the account details returned by the database.
		var (
			id             string
			name           string
			accountType    string
			currency       string
			initialBalance string
			createdAt      string
		)

		// Retrieve the account only if it belongs to the authenticated user.
		err := db.QueryRow(
			c.Request.Context(),
			`SELECT id::text, name, account_type, currency,
				initial_balance::text, created_at::text
			 FROM accounts
			 WHERE id = $1 AND user_id = $2`,
			accountID,
			userID,
		).Scan(
			&id,
			&name,
			&accountType,
			&currency,
			&initialBalance,
			&createdAt,
		)

		// Return 404 if the account does not exist or belongs to another user.
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
			return
		}

		// Return an error if the database query fails unexpectedly.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not retrieve account"})
			return
		}

		// Return the retrieved account.
		c.JSON(http.StatusOK, gin.H{"account": gin.H{
			"id":              id,
			"name":            name,
			"account_type":    accountType,
			"currency":        currency,
			"initial_balance": initialBalance,
			"created_at":      createdAt,
		}})
	}
}

// UpdateAccountRequest represents the details sent when updating an account.
type UpdateAccountRequest struct {
	// The updated account name.
	Name string `json:"name"`

	// The updated account type.
	AccountType string `json:"account_type"`

	// The updated currency code.
	Currency string `json:"currency"`

	// The updated initial balance.
	InitialBalance string `json:"initial_balance"`
}

// UpdateAccount updates an account belonging to the authenticated user.
func UpdateAccount(db AccountDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Get the logged-in user's ID from the authentication middleware.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Get the account ID from the URL.
		accountID := c.Param("id")

		// Store the updated account details from the request.
		var req UpdateAccountRequest

		// Read and validate the JSON request body.
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account details"})
			return
		}

		// Trim spaces from the account name.
		req.Name = strings.TrimSpace(req.Name)

		// Validate the account name.
		if len(req.Name) == 0 || len(req.Name) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account name"})
			return
		}

		// Validate the account type.
		validTypes := map[string]bool{
			"cash": true, "checking": true, "savings": true,
			"credit": true, "investment": true, "other": true,
		}
		if !validTypes[req.AccountType] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account type"})
			return
		}

		// Convert the currency code to uppercase.
		req.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))

		// Validate the currency code.
		if len(req.Currency) != 3 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid currency"})
			return
		}

		// Validate the initial balance.
		balance, err := strconv.ParseFloat(req.InitialBalance, 64)
		if err != nil || math.IsNaN(balance) || math.IsInf(balance, 0) ||
			math.Abs(balance) >= 10000000000 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid initial balance"})
			return
		}

		// Allow no more than two decimal places.
		parts := strings.Split(req.InitialBalance, ".")
		if len(parts) > 2 || (len(parts) == 2 && len(parts[1]) > 2) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Initial balance can have at most two decimal places"})
			return
		}

		// Update the account only if it belongs to the logged-in user.
		var updatedID string
		err = db.QueryRow(
			c.Request.Context(),
			`UPDATE accounts
			 SET name = $1,
			     account_type = $2,
			     currency = $3,
			     initial_balance = $4
			 WHERE id = $5 AND user_id = $6
			 RETURNING id::text`,
			req.Name,
			req.AccountType,
			req.Currency,
			req.InitialBalance,
			accountID,
			userID,
		).Scan(&updatedID)

		// Return 404 if the account does not exist or belongs to another user.
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
			return
		}

		// Return an error if the database update fails.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update account"})
			return
		}

		// Confirm that the account was updated.
		c.JSON(http.StatusOK, gin.H{"message": "Account updated successfully"})
	}
}

// DeleteAccount deletes an account belonging to the authenticated user.
func DeleteAccount(db AccountDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		accountID := c.Param("id")
		commandTag, err := db.Exec(
			c.Request.Context(),
			`DELETE FROM accounts
			 WHERE id = $1 AND user_id = $2`,
			accountID,
			userID,
		)

		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				c.JSON(http.StatusConflict, gin.H{
					"error": "Cannot delete account because it has linked transactions",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not delete account",
			})
			return
		}

		if commandTag.RowsAffected() == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
			return
		}

		c.Status(http.StatusNoContent)
	}
}
