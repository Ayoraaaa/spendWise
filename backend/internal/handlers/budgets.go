package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// CreateBudgetRequest represents the budget details
// received from the frontend.
type CreateBudgetRequest struct {
	CategoryID  *string `json:"category_id"`
	Amount      string  `json:"amount" binding:"required"`
	PeriodStart string  `json:"period_start" binding:"required"`
	PeriodEnd   string  `json:"period_end" binding:"required"`
}

// UpdateBudgetRequest represents the fields used to update an existing budget.
type UpdateBudgetRequest struct {
	CategoryID  *string `json:"category_id"`
	Amount      string  `json:"amount" binding:"required"`
	PeriodStart string  `json:"period_start" binding:"required"`
	PeriodEnd   string  `json:"period_end" binding:"required"`
}

// BudgetDB defines the database operations required by budget handlers.
type BudgetDB interface {
	// Query retrieves multiple rows from the database.
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)

	// QueryRow retrieves a single row from the database.
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row

	// Exec executes commands such as DELETE.
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// validateBudgetAmount checks that a budget amount is positive
// and fits the PostgreSQL NUMERIC(12,2) column.
func validateBudgetAmount(amount string) error {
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

// validateBudgetPeriod checks that both dates are valid
// and that the ending date is not before the starting date.
func validateBudgetPeriod(start, end string) error {
	// Parse the starting date.
	startDate, err := time.Parse("2006-01-02", start)
	if err != nil {
		return fmt.Errorf("invalid start date")
	}

	// Parse the ending date.
	endDate, err := time.Parse("2006-01-02", end)
	if err != nil {
		return fmt.Errorf("invalid end date")
	}

	// Ensure the budget period is valid.
	if endDate.Before(startDate) {
		return fmt.Errorf("end date cannot be before start date")
	}

	return nil
}

// CreateBudget creates a new budget for the authenticated user.
func CreateBudget(db BudgetDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Retrieve the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Read the budget details sent by the frontend.
		var req CreateBudgetRequest

		// Validate the incoming JSON request.
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid budget details"})
			return
		}

		// Remove unnecessary spaces from the amount.
		req.Amount = strings.TrimSpace(req.Amount)
		req.PeriodStart = strings.TrimSpace(req.PeriodStart)
		req.PeriodEnd = strings.TrimSpace(req.PeriodEnd)

		// Validate the budget amount.
		if err := validateBudgetAmount(req.Amount); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid budget amount"})
			return
		}

		// Validate the budget period.
		if err := validateBudgetPeriod(req.PeriodStart, req.PeriodEnd); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Clean up the category ID when one is provided.
		if req.CategoryID != nil {
			categoryID := strings.TrimSpace(*req.CategoryID)

			// Treat an empty category ID as no selected category.
			if categoryID == "" {
				req.CategoryID = nil
			} else {
				req.CategoryID = &categoryID
			}
		}

		// Prepare the budget response.
		var budget struct {
			ID          string    `json:"id"`
			CategoryID  *string   `json:"category_id"`
			Amount      string    `json:"amount"`
			PeriodStart time.Time `json:"period_start"`
			PeriodEnd   time.Time `json:"period_end"`
			CreatedAt   time.Time `json:"created_at"`
		}
		var categoryID string

		// Insert the budget while associating it with the authenticated user.
		err := db.QueryRow(
			c.Request.Context(),
			`INSERT INTO budgets
				(user_id, category_id, amount, period_start, period_end)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING id::text, COALESCE(category_id::text, ''), amount::text,
			 period_start, period_end, created_at`,
			userID,
			req.CategoryID,
			req.Amount,
			req.PeriodStart,
			req.PeriodEnd,
		).Scan(
			&budget.ID,
			&categoryID,
			&budget.Amount,
			&budget.PeriodStart,
			&budget.PeriodEnd,
			&budget.CreatedAt,
		)

		// Handle database errors.
		if err != nil {

			var pgErr *pgconn.PgError

			if errors.As(err, &pgErr) {
				switch pgErr.Code {
				case "23502", "23503", "23514", "22P02":
					c.JSON(http.StatusBadRequest, gin.H{
						"error": "Invalid category or budget details",
					})
					return
				}
			}

			log.Printf("Create budget database error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not create budget",
			})
			return
		}

		if categoryID != "" {
			budget.CategoryID = &categoryID
		}

		// Return the newly created budget.
		c.JSON(http.StatusCreated, budget)
	}
}

// GetBudgets retrieves all budgets belonging to the authenticated user.
func GetBudgets(db BudgetDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Retrieve the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Retrieve the user's budgets and calculate their spending.
		rows, err := db.Query(
			c.Request.Context(),
			`SELECT
				b.id::text,
				COALESCE(b.category_id::text, ''),
				COALESCE(cat.name, 'All Expenses'),
				b.amount::text,
				b.period_start::text,
				b.period_end::text,
				b.created_at::text,
				COALESCE(SUM(t.amount), 0)::text
			FROM budgets b
			LEFT JOIN categories cat ON cat.id = b.category_id
			LEFT JOIN transactions t
				ON t.user_id = b.user_id
				AND (b.category_id IS NULL OR t.category_id = b.category_id)
				AND t.type = 'expense'
				AND t.transaction_date BETWEEN b.period_start AND b.period_end
			WHERE b.user_id = $1
			GROUP BY b.id, cat.name
			ORDER BY b.period_start DESC, b.created_at DESC`,
			userID,
		)

		// Handle database query errors.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not retrieve budgets",
			})
			return
		}
		defer rows.Close()

		// Prepare a list to store the retrieved budgets.
		budgets := make([]gin.H, 0)

		// Read each budget returned by PostgreSQL.
		for rows.Next() {
			var id string
			var categoryID string
			var categoryName string
			var amount string
			var periodStart string
			var periodEnd string
			var createdAt string
			var spent string

			// Copy database values into Go variables.
			if err := rows.Scan(
				&id,
				&categoryID,
				&categoryName,
				&amount,
				&periodStart,
				&periodEnd,
				&createdAt,
				&spent,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Could not read budget data",
				})
				return
			}

			var categoryIDValue *string
			if categoryID != "" {
				categoryIDValue = &categoryID
			}

			// Add the budget and its spending information to the response.
			budgets = append(budgets, gin.H{
				"id":            id,
				"category_id":   categoryIDValue,
				"category_name": categoryName,
				"amount":        amount,
				"period_start":  periodStart,
				"period_end":    periodEnd,
				"created_at":    createdAt,
				"spent":         spent,
			})
		}

		// Check for errors while reading database rows.
		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not retrieve budgets",
			})
			return
		}

		// Return the user's budgets.
		c.JSON(http.StatusOK, budgets)
	}
}

// GetBudgetByID retrieves one budget belonging to the authenticated user.
func GetBudgetByID(db BudgetDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Retrieve the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Retrieve the budget ID from the URL.
		budgetID := c.Param("id")

		// Prepare the budget response.
		var budget struct {
			ID           string  `json:"id"`
			CategoryID   *string `json:"category_id"`
			CategoryName string  `json:"category_name"`
			Amount       string  `json:"amount"`
			PeriodStart  string  `json:"period_start"`
			PeriodEnd    string  `json:"period_end"`
			CreatedAt    string  `json:"created_at"`
			Spent        string  `json:"spent"`
		}
		var categoryID string

		// Retrieve the budget and calculate its spending.
		err := db.QueryRow(
			c.Request.Context(),
			`SELECT
				b.id::text,
				COALESCE(b.category_id::text, ''),
				COALESCE(cat.name, 'All Expenses'),
				b.amount::text,
				b.period_start::text,
				b.period_end::text,
				b.created_at::text,
				COALESCE(SUM(t.amount), 0)::text
			FROM budgets b
			LEFT JOIN categories cat ON cat.id = b.category_id
			LEFT JOIN transactions t
				ON t.user_id = b.user_id
				AND (b.category_id IS NULL OR t.category_id = b.category_id)
				AND t.type = 'expense'
				AND t.transaction_date BETWEEN b.period_start AND b.period_end
			WHERE b.id::text = $1 AND b.user_id = $2
			GROUP BY b.id, cat.name`,
			budgetID,
			userID,
		).Scan(
			&budget.ID,
			&categoryID,
			&budget.CategoryName,
			&budget.Amount,
			&budget.PeriodStart,
			&budget.PeriodEnd,
			&budget.CreatedAt,
			&budget.Spent,
		)

		// Return 404 if the budget doesn't exist or isn't owned by this user.
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Budget not found"})
			return
		}

		if categoryID != "" {
			budget.CategoryID = &categoryID
		}

		// Handle unexpected database errors.
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid budget ID"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not retrieve budget",
			})
			return
		}

		// Return the requested budget.
		c.JSON(http.StatusOK, budget)
	}
}

// UpdateBudget updates an existing budget belonging to the authenticated user.
func UpdateBudget(db BudgetDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Retrieve the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Retrieve the budget ID from the URL.
		budgetID := c.Param("id")

		// Read the updated budget details.
		var req UpdateBudgetRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid budget details"})
			return
		}

		// Remove unnecessary spaces from the amount.
		req.Amount = strings.TrimSpace(req.Amount)
		req.PeriodStart = strings.TrimSpace(req.PeriodStart)
		req.PeriodEnd = strings.TrimSpace(req.PeriodEnd)

		// Validate the updated amount.
		if err := validateBudgetAmount(req.Amount); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid budget amount"})
			return
		}

		// Validate the updated date period.
		if err := validateBudgetPeriod(req.PeriodStart, req.PeriodEnd); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Clean up the category ID when one is provided.
		if req.CategoryID != nil {
			categoryID := strings.TrimSpace(*req.CategoryID)

			// Treat an empty category ID as no selected category.
			if categoryID == "" {
				req.CategoryID = nil
			} else {
				req.CategoryID = &categoryID
			}
		}

		// Prepare the updated budget response.
		var budget struct {
			ID          string    `json:"id"`
			CategoryID  *string   `json:"category_id"`
			Amount      string    `json:"amount"`
			PeriodStart time.Time `json:"period_start"`
			PeriodEnd   time.Time `json:"period_end"`
		}
		var categoryID string

		// Update only the budget belonging to the authenticated user.
		err := db.QueryRow(
			c.Request.Context(),
			`UPDATE budgets
			 SET category_id = $1,
			     amount = $2,
			     period_start = $3,
			     period_end = $4
			 WHERE id::text = $5 AND user_id = $6
			 RETURNING id::text, COALESCE(category_id::text, ''), amount::text,
			 period_start, period_end`,
			req.CategoryID,
			req.Amount,
			req.PeriodStart,
			req.PeriodEnd,
			budgetID,
			userID,
		).Scan(
			&budget.ID,
			&categoryID,
			&budget.Amount,
			&budget.PeriodStart,
			&budget.PeriodEnd,
		)

		// Check whether the budget exists and belongs to this user.
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Budget not found"})
			return
		}

		if categoryID != "" {
			budget.CategoryID = &categoryID
		}

		// Handle invalid database references and constraint violations.
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				switch pgErr.Code {
				case "23503", "23514", "23502", "22P02":
					c.JSON(http.StatusBadRequest, gin.H{
						"error": "Invalid budget details",
					})
					return
				}
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not update budget",
			})
			return
		}

		// Return the updated budget.
		c.JSON(http.StatusOK, budget)
	}
}

// DeleteBudget deletes a budget belonging to the authenticated user.
func DeleteBudget(db BudgetDB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Retrieve the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Retrieve the budget ID from the URL.
		budgetID := c.Param("id")

		// Delete only the budget belonging to this user.
		tag, err := db.Exec(
			c.Request.Context(),
			`DELETE FROM budgets
			 WHERE id::text = $1 AND user_id = $2`,
			budgetID,
			userID,
		)

		// Handle unexpected database errors.
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid budget ID"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not delete budget",
			})
			return
		}

		// Check whether a budget was actually deleted.
		if tag.RowsAffected() == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Budget not found",
			})
			return
		}

		// Return 204 when deletion succeeds.
		c.Status(http.StatusNoContent)
	}
}
