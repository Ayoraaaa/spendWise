package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// CreateTransactionRequest represents the transaction details
// received from the frontend.
type CreateTransactionRequest struct {
	AccountID       string `json:"account_id" binding:"required"`
	CategoryID      string `json:"category_id" binding:"required"`
	Type            string `json:"type" binding:"required"`
	Amount          string `json:"amount" binding:"required"`
	Description     string `json:"description"`
	TransactionDate string `json:"transaction_date" binding:"required"`
}

// TransactionDB defines the database operations required by transaction handlers.
type TransactionDB interface {
	// Query executes a database query and returns multiple rows.
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)

	// QueryRow executes a database query and returns a single row.
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row

	// Exec executes a database command such as INSERT, UPDATE, or DELETE.
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// CreateTransaction creates a new transaction for the authenticated user.
func CreateTransaction(db TransactionDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Get the authenticated user's ID from the authentication middleware.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Read the transaction details sent by the frontend.
		var req CreateTransactionRequest

		// Validate the incoming JSON request.
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction details"})
			return
		}

		// Remove unnecessary spaces from text fields.
		req.Type = strings.TrimSpace(req.Type)
		req.Amount = strings.TrimSpace(req.Amount)
		req.Description = strings.TrimSpace(req.Description)

		// Allow only income and expense transactions.
		if req.Type != "income" && req.Type != "expense" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction type"})
			return
		}

		// Validate the transaction amount.
		if err := validateTransactionAmount(req.Amount); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction amount"})
			return
		}

		// Validate the transaction date.
		if _, err := time.Parse("2006-01-02", req.TransactionDate); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction date"})
			return
		}

		// Store the transaction in the database.
		var transaction struct {
			ID              string    `json:"id"`
			AccountID       string    `json:"account_id"`
			CategoryID      string    `json:"category_id"`
			Type            string    `json:"type"`
			Amount          string    `json:"amount"`
			Description     *string   `json:"description"`
			TransactionDate time.Time `json:"transaction_date"`
		}

		err := db.QueryRow(
			c.Request.Context(),
			`INSERT INTO transactions
				(user_id, account_id, category_id, type, amount, description, transaction_date)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING id, account_id, category_id, type, amount::text,
			 description, transaction_date`,
			userID,
			req.AccountID,
			req.CategoryID,
			req.Type,
			req.Amount,
			req.Description,
			req.TransactionDate,
		).Scan(
			&transaction.ID,
			&transaction.AccountID,
			&transaction.CategoryID,
			&transaction.Type,
			&transaction.Amount,
			&transaction.Description,
			&transaction.TransactionDate,
		)

		// Handle database errors.
		if err != nil {
			var pgErr *pgconn.PgError
			if ok := errors.As(err, &pgErr); ok {
				switch pgErr.Code {
				case "23503": // foreign key violation
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account or category ID"})
					return
				case "23514": // check constraint violation
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction amount"})
					return
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
					return
				}
			}
			// For any other errors, return a generic internal server error.
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return

		}

		// Return the newly created transaction.
		c.JSON(http.StatusCreated, transaction)
	}
}

// validateTransactionAmount checks that an amount is positive
// and fits the PostgreSQL NUMERIC(12,2) column.
func validateTransactionAmount(amount string) error {
	// Allow up to 10 digits before the decimal point
	// and up to 2 digits after it.
	if !regexp.MustCompile(`^[0-9]{1,10}(\.[0-9]{1,2})?$`).MatchString(amount) {
		return fmt.Errorf("invalid amount format")
	}

	// Remove the decimal point to check whether the amount is zero.
	digits := strings.ReplaceAll(amount, ".", "")
	if strings.Trim(digits, "0") == "" {
		return fmt.Errorf("amount must be greater than zero")
	}

	return nil
}

// GetTransactions retrieves all transactions belonging to the authenticated user.
func GetTransactions(db TransactionDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Retrieve the authenticated user's ID from the middleware.
		userID, exists := c.Get("userID")

		// Stop if the user is not authenticated.
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		// Retrieve only transactions belonging to this user.
		rows, err := db.Query(
			c.Request.Context(),
			`SELECT
				id::text,
				account_id::text,
				category_id::text,
				type,
				amount::text,
				COALESCE(description, ''),
				transaction_date::text,
				created_at::text,
				updated_at::text
			FROM transactions
			WHERE user_id = $1
			ORDER BY transaction_date DESC, created_at DESC`,
			userID,
		)

		// Handle database query errors.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not retrieve transactions",
			})
			return
		}
		defer rows.Close()

		// Prepare a slice to store the transactions.
		transactions := make([]gin.H, 0)

		// Read each transaction returned by PostgreSQL.
		for rows.Next() {
			var id string
			var accountID string
			var categoryID string
			var transactionType string
			var amount string
			var description string
			var transactionDate string
			var createdAt string
			var updatedAt string

			// Copy database values into Go variables.
			err := rows.Scan(
				&id,
				&accountID,
				&categoryID,
				&transactionType,
				&amount,
				&description,
				&transactionDate,
				&createdAt,
				&updatedAt,
			)

			// Handle errors while reading a transaction.
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Could not read transaction data",
				})
				return
			}

			// Add the transaction to the response.
			transactions = append(transactions, gin.H{
				"id":               id,
				"account_id":       accountID,
				"category_id":      categoryID,
				"type":             transactionType,
				"amount":           amount,
				"description":      description,
				"transaction_date": transactionDate,
				"created_at":       createdAt,
				"updated_at":       updatedAt,
			})
		}

		// Check for errors that occurred while reading rows.
		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not retrieve transactions",
			})
			return
		}

		// Return the transactions.
		c.JSON(http.StatusOK, transactions)
	}
}

// GetTransactionByID retrieves one transaction belonging to the authenticated user.
func GetTransactionByID(db TransactionDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Get the transaction ID from the URL.
		transactionID := c.Param("id")

		// Retrieve the transaction only if it belongs to this user.
		var transaction struct {
			ID              string `json:"id"`
			AccountID       string `json:"account_id"`
			CategoryID      string `json:"category_id"`
			Type            string `json:"type"`
			Amount          string `json:"amount"`
			Description     string `json:"description"`
			TransactionDate string `json:"transaction_date"`
			CreatedAt       string `json:"created_at"`
			UpdatedAt       string `json:"updated_at"`
		}

		// Query the database for the requested transaction.
		err := db.QueryRow(
			c.Request.Context(),
			`SELECT
                id::text,
                account_id::text,
                category_id::text,
                type,
                amount::text,
                COALESCE(description, ''),
                transaction_date::text,
                created_at::text,
                updated_at::text
            FROM transactions
            WHERE id::text = $1 AND user_id = $2`,
			transactionID,
			userID,
		).Scan(
			&transaction.ID,
			&transaction.AccountID,
			&transaction.CategoryID,
			&transaction.Type,
			&transaction.Amount,
			&transaction.Description,
			&transaction.TransactionDate,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
		)

		// Return 404 if the transaction doesn't exist or isn't owned by this user.
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
			return
		}

		// Handle unexpected database errors.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve transaction"})
			return
		}

		// Return the retrieved transaction.
		c.JSON(http.StatusOK, transaction)
	}
}

// UpdateTransactionRequest represents the fields used to update a transaction.
type UpdateTransactionRequest struct {
	AccountID       string `json:"account_id" binding:"required"`
	CategoryID      string `json:"category_id" binding:"required"`
	Type            string `json:"type" binding:"required"`
	Amount          string `json:"amount" binding:"required"`
	Description     string `json:"description"`
	TransactionDate string `json:"transaction_date" binding:"required"`
}

// UpdateTransaction updates an existing transaction belonging to the authenticated user.
func UpdateTransaction(db TransactionDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Get the transaction ID from the URL.
		transactionID := c.Param("id")

		// Read the updated transaction details.
		var req UpdateTransactionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		// Clean up user-provided text.
		req.Type = strings.TrimSpace(req.Type)
		req.Amount = strings.TrimSpace(req.Amount)
		req.Description = strings.TrimSpace(req.Description)

		// Allow only income or expense transactions.
		if req.Type != "income" && req.Type != "expense" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction type"})
			return
		}

		// Validate the transaction amount.
		if err := validateTransactionAmount(req.Amount); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid amount"})
			return
		}

		// Validate the transaction date.
		if _, err := time.Parse("2006-01-02", req.TransactionDate); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction date"})
			return
		}

		// Update only the transaction belonging to this user.
		var transaction struct {
			ID              string    `json:"id"`
			AccountID       string    `json:"account_id"`
			CategoryID      string    `json:"category_id"`
			Type            string    `json:"type"`
			Amount          string    `json:"amount"`
			Description     *string   `json:"description"`
			TransactionDate time.Time `json:"transaction_date"`
		}

		err := db.QueryRow(
			c.Request.Context(),
			`UPDATE transactions
            SET account_id = $1,
                category_id = $2,
                type = $3,
                amount = $4,
                description = NULLIF($5, ''),
                transaction_date = $6,
                updated_at = CURRENT_TIMESTAMP
            WHERE id::text = $7 AND user_id = $8
            RETURNING
                id::text,
                account_id::text,
                category_id::text,
                type,
                amount::text,
                description,
                transaction_date`,
			req.AccountID,
			req.CategoryID,
			req.Type,
			req.Amount,
			req.Description,
			req.TransactionDate,
			transactionID,
			userID,
		).Scan(
			&transaction.ID,
			&transaction.AccountID,
			&transaction.CategoryID,
			&transaction.Type,
			&transaction.Amount,
			&transaction.Description,
			&transaction.TransactionDate,
		)

		// Check whether the transaction exists and belongs to this user.
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
			return
		}

		// Handle invalid database references and constraint violations.
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				switch pgErr.Code {
				case "23503", "23514", "23502", "22P02":
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction details"})
					return
				}
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update transaction"})
			return
		}

		// Return the updated transaction.
		c.JSON(http.StatusOK, transaction)
	}
}

// DeleteTransaction deletes a transaction belonging to the authenticated user.
func DeleteTransaction(db TransactionDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Get the transaction ID from the URL.
		transactionID := c.Param("id")

		// Delete only the transaction belonging to this user.
		tag, err := db.Exec(
			c.Request.Context(),
			`DELETE FROM transactions
            WHERE id::text = $1 AND user_id = $2`,
			transactionID,
			userID,
		)

		// Handle unexpected database errors.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to delete transaction",
			})
			return
		}

		// Check whether a transaction was actually deleted.
		if tag.RowsAffected() == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Transaction not found",
			})
			return
		}

		// Return 204 when deletion succeeds.
		c.Status(http.StatusNoContent)
	}
}
